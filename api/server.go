/*
Copyright 2025 Vigil Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package api

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/casuallc/vigil/audit"
	"github.com/casuallc/vigil/config"
	"github.com/casuallc/vigil/docker"
	"github.com/casuallc/vigil/dockerregistry"
	"github.com/casuallc/vigil/exporter"
	"github.com/casuallc/vigil/filetransfer"
	"github.com/casuallc/vigil/models"
	"github.com/casuallc/vigil/poll"
	"github.com/casuallc/vigil/proc"
	"github.com/casuallc/vigil/proxy"
	dbsql "github.com/casuallc/vigil/sql"
	"github.com/casuallc/vigil/vm"
	"github.com/gorilla/websocket"
	_ "modernc.org/sqlite"
)

// Server represents the HTTP API server
type Server struct {
	config           *config.Config
	configPath       string
	manager          *proc.Manager
	monitor          *proc.Monitor
	exporter         *exporter.NodeExporter
	vmManager        *vm.Manager
	userDatabase     *models.SQLiteUserDatabase
	loginLogDatabase *models.LoginLogDatabase
	auditLogger      *audit.Logger
	// SSH connection tracking
	sshConnections   map[string]*SSHConnectionInfo
	sshConnectionsMu sync.RWMutex
	// Command template and history databases
	commandTemplateDB *sql.DB
	commandHistoryDB  *sql.DB
	// Schedule databases
	scheduleDB          *sql.DB
	scheduleExecutionDB *sql.DB
	// Scheduler for automatic task execution
	scheduler *Scheduler
	// File-transfer agent sub-feature (nil when disabled)
	filetransfer *filetransfer.Manager
	// Docker management sub-feature (nil when disabled/unavailable)
	dockerManager *docker.Manager
	// Compose management sub-feature (nil when docker is unavailable)
	composeManager *docker.ComposeManager
	// In-memory task store for asynchronous docker image loads.
	loadImageTasks *loadImageTaskStore
	// Docker Registry HTTP API V2 sub-feature (nil when disabled)
	dockerRegistryManager *dockerregistry.Manager
	// Internal token authenticating loopback calls made by the poll agent.
	internalToken string
	// Reverse proxy manager (nil when disabled)
	proxyManager *proxy.Manager
	// Poll-mode agent (nil when disabled)
	pollAgent *poll.Agent
}

// SSHConnectionInfo represents an active SSH connection
type SSHConnectionInfo struct {
	ID          string    `json:"id"`
	VMName      string    `json:"vm_name"`
	ClientIP    string    `json:"client_ip"`
	Username    string    `json:"username"` // authenticated user when auth is enabled, anonymous when disabled
	ConnectedAt time.Time `json:"connected_at"`
	Duration    string    `json:"duration"` // formatted as human-readable string
}

// NewServerWithManager creates a new API server with an existing proc manager
func NewServerWithManager(config *config.Config, manager *proc.Manager, configPath string) *Server {
	monitor := proc.NewMonitor(manager)

	// Initialize node_exporter-style metrics collector
	exp, err := exporter.NewNodeExporter()
	if err != nil {
		log.Printf("Warning: failed to initialize node exporter: %v", err)
	}

	// Use single SQLite database file for both VMs and users
	dbPath := config.Database.Path
	if dbPath == "" {
		dbPath = "data/vigil.db"
	}

	// Initialize VM manager with the same database
	vmManager := vm.NewManagerWithConfig(dbPath, config.Security.EncryptionKey)
	log.Printf("VM database initialized at %s", dbPath)

	// Auto-add localhost VM with passwordless SSH if not present
	if err := vmManager.EnsureLocalhostVM(); err != nil {
		log.Printf("Warning: failed to auto-add localhost VM: %v", err)
	}

	// Create SQLite user database with the same file
	userDatabase, err := models.NewSQLiteUserDatabase(dbPath)
	if err != nil {
		log.Printf("Warning: failed to initialize SQLite user database: %v", err)
	} else {
		log.Printf("SQLite user database initialized at %s", dbPath)
	}

	// Create audit log directory
	auditLogDir := filepath.Join("logs", "audit")

	// Initialize audit logger
	auditLogger, err := audit.NewLogger(auditLogDir)
	if err != nil {
		log.Printf("Warning: failed to initialize audit logger: %v", err)
		// Continue running even if audit logger initialization fails
	}

	// Initialize login log database with a separate file
	loginLogPath := "data/login_logs.db"
	loginLogDatabase, err := models.NewLoginLogDatabase(loginLogPath)
	if err != nil {
		log.Printf("Warning: failed to initialize login log database: %v", err)
	} else {
		log.Printf("Login log database initialized at %s", loginLogPath)
	}

	// Initialize command template and history databases
	commandTemplateDB, err := initCommandTemplateDB(dbPath)
	if err != nil {
		log.Printf("Warning: failed to initialize command template database: %v", err)
	} else {
		log.Printf("Command template database initialized")
	}

	commandHistoryDB, err := initCommandHistoryDB(dbPath)
	if err != nil {
		log.Printf("Warning: failed to initialize command history database: %v", err)
	} else {
		log.Printf("Command history database initialized")
	}

	// Initialize schedule databases
	scheduleDB, err := initScheduleDB(dbPath)
	if err != nil {
		log.Printf("Warning: failed to initialize schedule database: %v", err)
	} else {
		log.Printf("Schedule database initialized")
	}

	scheduleExecutionDB, err := initScheduleExecutionDB(dbPath)
	if err != nil {
		log.Printf("Warning: failed to initialize schedule execution database: %v", err)
	} else {
		log.Printf("Schedule execution database initialized")
	}

	server := &Server{
		config:           config,
		configPath:       configPath,
		manager:          manager,
		monitor:          monitor,
		exporter:         exp,
		vmManager:        vmManager,
		userDatabase:     userDatabase,
		loginLogDatabase: loginLogDatabase,
		auditLogger:      auditLogger,
		// Initialize SSH connection tracking
		sshConnections: make(map[string]*SSHConnectionInfo),
		// Initialize command databases
		commandTemplateDB: commandTemplateDB,
		commandHistoryDB:  commandHistoryDB,
		// Initialize schedule databases
		scheduleDB:          scheduleDB,
		scheduleExecutionDB: scheduleExecutionDB,
		// Initialize scheduler
		scheduler: NewScheduler(scheduleDB, scheduleExecutionDB, vmManager),
	}

	// Start the scheduler
	server.scheduler.Start()

	// Initialize the file-transfer agent sub-feature when enabled.
	if config.Filetransfer.Enabled {
		server.filetransfer = filetransfer.NewManager(filetransfer.Options{
			DataDir:          config.Filetransfer.DataDir,
			EncryptionKey:    config.Filetransfer.EncryptionKey,
			DefaultChunkSize: config.Filetransfer.DefaultChunkSize,
			Roots:            config.Filetransfer.Roots,
		})
		if err := server.filetransfer.Recover(); err != nil {
			log.Printf("Warning: filetransfer task recovery failed: %v", err)
		} else {
			log.Printf("File-transfer agent initialized")
		}
	}

	// Initialize Docker manager when enabled (default true when unset).
	if config.Docker.Enabled == nil || *config.Docker.Enabled {
		dockerMgr, err := docker.NewManager(config.Docker.Host)
		if err != nil {
			log.Printf("Warning: failed to initialize Docker manager: %v", err)
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if _, pingErr := dockerMgr.Ping(ctx); pingErr != nil {
				log.Printf("Warning: Docker daemon not reachable: %v", pingErr)
				_ = dockerMgr.Close()
			} else {
				server.dockerManager = dockerMgr
				server.composeManager = docker.NewComposeManager(dockerMgr)
				taskStore, err := newLoadImageTaskStore("")
				if err != nil {
					log.Printf("Warning: failed to initialize docker load task store: %v", err)
				} else {
					server.loadImageTasks = taskStore
				}
				log.Printf("Docker manager initialized")
			}
			cancel()
		}
	}

	// Initialize Docker Registry HTTP API V2 server when enabled (default true when unset).
	if config.DockerRegistry.Enabled == nil || *config.DockerRegistry.Enabled {
		registryRoot := config.DockerRegistry.StoragePath
		if registryRoot == "" {
			registryRoot = "./data/docker/registry"
		}
		registryMgr, err := dockerregistry.NewManager(registryRoot)
		if err != nil {
			log.Printf("Warning: failed to initialize Docker registry manager: %v", err)
		} else {
			server.dockerRegistryManager = registryMgr
			log.Printf("Docker registry manager initialized at %s", registryRoot)
		}
	}

	// Generate the internal token used by the poll agent's loopback calls.
	server.internalToken = generateInternalToken()

	// Initialize the reverse proxy manager when enabled. This must happen
	// before the poll agent so the agent can be handed the tunnel core.
	if config.Proxy.Enabled {
		pm, err := proxy.NewManager(&config.Proxy, dbPath, server.proxyAccessHook())
		if err != nil {
			log.Printf("Warning: failed to initialize proxy manager: %v", err)
		} else {
			// Forward-mode instances authenticate clients (Proxy-Authorization)
			// against the super admin account from config.yaml only.
			pm.SetAuthFunc(func(u, p string) bool {
				return config.BasicAuth.Enabled &&
					u == config.BasicAuth.Username && p == config.BasicAuth.Password
			})
			if err := pm.Recover(context.Background()); err != nil {
				log.Printf("Warning: proxy instance recovery failed: %v", err)
			}
			server.proxyManager = pm
			log.Printf("Proxy manager initialized")
		}
	}

	// Start the poll-mode agent when enabled. It runs in the background,
	// pulling tasks from upstream services like the scheduler does.
	if config.Poll.Enabled {
		agent, err := poll.NewAgent(&config.Poll, poll.Options{
			InternalToken: server.internalToken,
			LoopbackAddr:  server.loopbackAddr(),
			LoopbackTLS:   server.loopbackTLS(),
			ProxyRunner:   server.proxyRunner(),
		})
		if err != nil {
			log.Printf("Warning: failed to initialize poll agent: %v", err)
		} else if agent != nil {
			server.pollAgent = agent
			agent.Start(context.Background())
			log.Printf("Poll-mode agent started")
		}
	}

	return server
}

// generateInternalToken creates a random token for loopback authentication.
func generateInternalToken() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}

// proxyAccessHook fans proxy access records out to the per-instance access
// log file and (for whitelist rejections only) the audit log. Forwarded
// request details deliberately stay out of the audit log to keep its
// volume bounded; they land in logs/proxy/<instance>_YYYY-MM-DD.log.
func (s *Server) proxyAccessHook() proxy.AccessHook {
	fileHook := proxy.FileAccessHook(filepath.Join("logs", "proxy"))
	return func(rec proxy.AccessRecord) {
		fileHook(rec)
		if rec.Denied && s.auditLogger != nil {
			entry := audit.NewLogEntry(
				"proxy", rec.ClientIP, audit.ActionProxyDenied, rec.Instance,
				audit.StatusFailed, "target rejected by whitelist policy",
				map[string]interface{}{"method": rec.Method, "path": rec.Path, "via": rec.Via},
			)
			s.auditLogger.Log(entry)
		}
	}
}

// proxyRunner returns the poll.ProxyRunner for proxy_session tunnel tasks,
// wrapped so each finished session writes one summary audit entry.
// Nil when the proxy feature or the tunnel policy is disabled.
func (s *Server) proxyRunner() poll.ProxyRunner {
	if s.proxyManager == nil || !s.config.Proxy.Tunnel.Enabled {
		return nil
	}
	return &auditingProxyRunner{core: s.proxyManager.Tunnel(), server: s}
}

// auditingProxyRunner adapts proxy.TunnelCore to poll.ProxyRunner and
// audits session summaries.
type auditingProxyRunner struct {
	core   *proxy.TunnelCore
	server *Server
}

func (a *auditingProxyRunner) RunProxySession(ctx context.Context, conn *websocket.Conn, target string, limits poll.SessionLimits) (poll.SessionStats, error) {
	stats, err := a.core.RunProxySession(ctx, conn, target, limits)
	if a.server.auditLogger != nil {
		status := audit.StatusSuccess
		if err != nil {
			status = audit.StatusFailed
		}
		entry := audit.NewLogEntry(
			"proxy", conn.RemoteAddr().String(), audit.ActionProxyTunnelSession, target,
			status, fmt.Sprintf("tunnel session ended: %s", stats.EndReason), stats,
		)
		a.server.auditLogger.Log(entry)
	}
	return stats, err
}

// loopbackAddr derives the local API address (host:port) from config.Addr.
func (s *Server) loopbackAddr() string {
	addr := s.config.Addr
	if addr == "" {
		addr = ":57575"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return "127.0.0.1:57575"
	}
	return "127.0.0.1:" + port
}

// loopbackTLS reports whether the local API server will speak HTTPS
// (mirrors the certificate checks in Start).
func (s *Server) loopbackTLS() bool {
	if !s.config.HTTPS.Enabled {
		return false
	}
	if _, err := os.Stat(s.config.HTTPS.CertPath); err != nil {
		return false
	}
	if _, err := os.Stat(s.config.HTTPS.KeyPath); err != nil {
		return false
	}
	return true
}

// 添加日志中间件函数
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
	body       []byte
}

func newLoggingResponseWriter(w http.ResponseWriter) *loggingResponseWriter {
	return &loggingResponseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	lrw.body = append(lrw.body, b...)
	return lrw.ResponseWriter.Write(b)
}

// Hijack 实现http.Hijacker接口，以支持WebSocket
func (lrw *loggingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := lrw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("response writer does not implement http.Hijacker")
}

// Flush 实现http.Flusher接口，以支持SSE流式响应
func (lrw *loggingResponseWriter) Flush() {
	if flusher, ok := lrw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// LoggingMiddleware 是一个HTTP中间件，用于记录请求和响应
func (s *Server) LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 创建一个可记录响应的ResponseWriter
		lrw := newLoggingResponseWriter(w)

		// 记录请求开始时间
		startTime := time.Now()

		// 读取并记录请求体（Registry V2 大二进制路由不读取，避免 OOM）
		var requestBody []byte
		if r.Body != nil && !isDockerRegistryRoute(r.URL.Path) {
			requestBody, _ = io.ReadAll(r.Body)
			// 重新设置请求体，以便后续处理可以读取
			r.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 处理请求
		next.ServeHTTP(lrw, r)

		// 计算请求处理时间
		duration := time.Since(startTime)

		// 获取客户端IP
		clientIP := r.RemoteAddr
		if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
			clientIP = forwardedFor
		}

		// 获取用户信息
		user := "anonymous"
		if auth := r.Header.Get("Authorization"); auth != "" {
			user = "authenticated"
		}

		// 解析请求路径，确定操作类型
		path := r.URL.Path
		action := audit.ActionType("unknown")
		resource := ""

		// 根据路径确定操作类型和资源
		switch {
		case strings.HasPrefix(path, "/api/vms"):
			switch r.Method {
			case http.MethodPost:
				action = audit.ActionVMAdd
			case http.MethodGet:
				if strings.Count(path, "/") == 3 {
					action = audit.ActionVMGet
					resource = strings.TrimPrefix(path, "/api/vms/")
				} else {
					action = audit.ActionVMList
				}
			case http.MethodPut:
				action = audit.ActionVMUpdate
				resource = strings.TrimPrefix(path, "/api/vms/")
			case http.MethodDelete:
				action = audit.ActionVMDelete
				resource = strings.TrimPrefix(path, "/api/vms/")
			}
		case strings.HasPrefix(path, "/api/vms/groups"):
			switch r.Method {
			case http.MethodPost:
				action = audit.ActionGroupAdd
			case http.MethodGet:
				if strings.Count(path, "/") == 3 {
					action = audit.ActionGroupGet
					resource = strings.TrimPrefix(path, "/api/vms/groups/")
				} else {
					action = audit.ActionGroupList
				}
			case http.MethodPut:
				action = audit.ActionGroupUpdate
				resource = strings.TrimPrefix(path, "/api/vms/groups/")
			case http.MethodDelete:
				action = audit.ActionGroupDelete
				resource = strings.TrimPrefix(path, "/api/vms/groups/")
			}
		case strings.HasPrefix(path, "/api/vms/ssh"):
			action = audit.ActionVMSSH
			resource = r.URL.Query().Get("vm")
		case strings.HasPrefix(path, "/api/vms/files"):
			switch {
			case strings.Contains(path, "/upload"):
				action = audit.ActionFileUpload
			case strings.Contains(path, "/download"):
				action = audit.ActionFileDownload
			case strings.Contains(path, "/list"):
				action = audit.ActionFileList
			case strings.Contains(path, "/delete"):
				action = audit.ActionFileDelete
			case strings.Contains(path, "/mkdir"):
				action = audit.ActionFileMkdir
			case strings.Contains(path, "/touch"):
				action = audit.ActionFileTouch
			case strings.Contains(path, "/rmdir"):
				action = audit.ActionFileRmdir
			}
			resource = r.URL.Query().Get("vm_name")
		case strings.HasPrefix(path, "/api/vms/permissions"):
			switch r.Method {
			case http.MethodPost:
				action = audit.ActionPermissionAdd
			case http.MethodGet:
				if strings.Count(path, "/") == 4 {
					action = audit.ActionPermissionList
					resource = strings.TrimPrefix(strings.TrimPrefix(path, "/api/vms/"), "/permissions")
				}
			case http.MethodDelete:
				action = audit.ActionPermissionRemove
				resource = strings.TrimPrefix(path, "/api/vms/permissions/")
			}
		case strings.HasPrefix(path, "/api/processes"):
			action = audit.ActionProcessManage
		case strings.HasPrefix(path, "/api/resources"):
			action = audit.ActionResourceMonitor
		case strings.HasPrefix(path, "/api/config"):
			action = audit.ActionConfigManage
		case strings.HasPrefix(path, "/api/exec"):
			action = audit.ActionCommandExecute
		case strings.HasPrefix(path, "/api/network/probe"):
			action = audit.ActionNetworkProbe
		case strings.HasPrefix(path, "/api/proxy/instances"):
			resource = strings.TrimPrefix(path, "/api/proxy/instances")
			resource = strings.TrimPrefix(resource, "/")
			// Strip action suffixes so "web/start" maps to proxy_start on "web".
			switch {
			case strings.HasSuffix(resource, "/start"):
				action = audit.ActionProxyStart
				resource = strings.TrimSuffix(resource, "/start")
			case strings.HasSuffix(resource, "/stop"):
				action = audit.ActionProxyStop
				resource = strings.TrimSuffix(resource, "/stop")
			case strings.HasSuffix(resource, "/status"):
				action = audit.ActionProxyGet
				resource = strings.TrimSuffix(resource, "/status")
			default:
				switch r.Method {
				case http.MethodPost:
					action = audit.ActionProxyCreate
				case http.MethodPut:
					action = audit.ActionProxyUpdate
				case http.MethodDelete:
					action = audit.ActionProxyDelete
				case http.MethodGet:
					if resource == "" {
						action = audit.ActionProxyList
					} else {
						action = audit.ActionProxyGet
					}
				}
			}
		case strings.HasPrefix(path, "/api/docker"):
			switch {
			case path == "/api/docker/ping":
				action = audit.ActionDockerContainerPing
			case strings.HasPrefix(path, "/api/docker/images"):
				switch {
				case path == "/api/docker/images/load":
					switch r.Method {
					case http.MethodPost:
						action = audit.ActionDockerImageLoad
					case http.MethodGet:
						action = audit.ActionDockerImageLoadList
					}
				case strings.HasPrefix(path, "/api/docker/images/load/"):
					resource = strings.TrimPrefix(path, "/api/docker/images/load/")
					switch r.Method {
					case http.MethodGet:
						action = audit.ActionDockerImageLoadStatus
					case http.MethodDelete:
						action = audit.ActionDockerImageLoadDelete
					}
				case path == "/api/docker/images":
					if r.Method == http.MethodGet {
						action = audit.ActionDockerImageList
					}
				case strings.HasSuffix(path, "/pull"):
					action = audit.ActionDockerImagePull
				case strings.HasSuffix(path, "/tag"):
					action = audit.ActionDockerImageTag
				case strings.HasSuffix(path, "/history"):
					action = audit.ActionDockerImageHistory
					resource = dockerImageResource(path)
				default:
					resource = dockerImageResource(path)
					switch r.Method {
					case http.MethodGet:
						action = audit.ActionDockerImageInspect
					case http.MethodDelete:
						action = audit.ActionDockerImageRemove
					}
				}
			case path == "/api/docker/composes" || path == "/api/docker/composes/dir":
				if r.Method == http.MethodPost {
					action = audit.ActionDockerComposeDeploy
				}
			case strings.HasPrefix(path, "/api/docker/composes/"):
				rest := strings.TrimPrefix(path, "/api/docker/composes/")
				resource = rest
				switch {
				case strings.HasSuffix(rest, "/up"):
					action = audit.ActionDockerComposeUp
					resource = strings.TrimSuffix(rest, "/up")
				case strings.HasSuffix(rest, "/down"):
					action = audit.ActionDockerComposeDown
					resource = strings.TrimSuffix(rest, "/down")
				case strings.HasSuffix(rest, "/start"):
					action = audit.ActionDockerComposeStart
					resource = strings.TrimSuffix(rest, "/start")
				case strings.HasSuffix(rest, "/stop"):
					action = audit.ActionDockerComposeStop
					resource = strings.TrimSuffix(rest, "/stop")
				case strings.HasSuffix(rest, "/restart"):
					action = audit.ActionDockerComposeRestart
					resource = strings.TrimSuffix(rest, "/restart")
				default:
					switch r.Method {
					case http.MethodGet:
						action = audit.ActionDockerComposeGet
					case http.MethodDelete:
						action = audit.ActionDockerComposeRemove
					}
				}
			case path == "/api/docker/compose-version":
				action = audit.ActionDockerComposeGet
			case strings.Contains(path, "/containers"):
				resource = dockerContainerResource(path)
				switch r.Method {
				case http.MethodGet:
					if strings.Contains(path, "/logs") {
						action = audit.ActionDockerContainerLogs
					} else if strings.Contains(path, "/stats") {
						action = audit.ActionDockerContainerStats
					} else if strings.Contains(path, "/exec") {
						action = audit.ActionDockerContainerExec
					} else if strings.Count(path, "/") == 4 {
						action = audit.ActionDockerContainerInspect
					} else {
						action = audit.ActionDockerContainerList
					}
				case http.MethodPost:
					if strings.Contains(path, "/start") {
						action = audit.ActionDockerContainerStart
					} else if strings.Contains(path, "/stop") {
						action = audit.ActionDockerContainerStop
					} else if strings.Contains(path, "/restart") {
						action = audit.ActionDockerContainerRestart
					} else if strings.Contains(path, "/unpause") {
						action = audit.ActionDockerContainerUnpause
					} else if strings.Contains(path, "/pause") {
						action = audit.ActionDockerContainerPause
					} else if strings.Contains(path, "/exec") {
						action = audit.ActionDockerContainerExec
					} else if strings.Count(path, "/") == 3 {
						action = audit.ActionDockerContainerCreate
					}
				case http.MethodDelete:
					action = audit.ActionDockerContainerRemove
				}
			}
		case strings.HasPrefix(path, "/v2/"):
			action, resource = registryActionAndResource(path, r.Method)
		}

		// 确定操作状态
		status := audit.StatusSuccess
		if lrw.statusCode >= 400 {
			status = audit.StatusFailed
		}

		// 创建审计日志条目
		message := fmt.Sprintf("%s %s %d %v", r.Method, r.URL.Path, lrw.statusCode, duration)
		details := map[string]interface{}{
			"method":      r.Method,
			"path":        r.URL.Path,
			"query":       redactQueryCredentials(r.URL.RawQuery),
			"status_code": lrw.statusCode,
			"elapsed_ms":  duration.Milliseconds(),
		}

		// 记录审计日志
		if s.auditLogger != nil {
			logEntry := audit.NewLogEntry(user, clientIP, action, resource, status, message, details)
			if err := s.auditLogger.Log(logEntry); err != nil {
				log.Printf("Error logging audit entry: %v", err)
			}
		}
	})
}

// BasicAuthMiddleware enforces HTTP Basic Auth with dual authentication.
// First checks super admin credentials from config, then checks user database.
// Loopback requests carrying the server's internal token (the poll agent's
// api / ws_bridge task calls) are allowed through.
func (s *Server) BasicAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.internalToken != "" && r.Header.Get(poll.InternalTokenHeader) == s.internalToken && isLoopbackRequest(r) {
			next.ServeHTTP(w, r)
			return
		}

		u, p, _ := r.BasicAuth()
		if s.authenticate(u, p) {
			next.ServeHTTP(w, r)
			return
		}

		// Browsers cannot attach an Authorization header to a WebSocket
		// handshake, so the web console passes the credentials as query
		// parameters on the upgrade URL (see wsQueryCredentials). Without this
		// fallback the handshake is answered with a 401 challenge, and the
		// browser falls back to its cached Basic credentials — prompting the
		// user for a password whenever that cached copy no longer matches the
		// server (e.g. right after the password was changed).
		if websocket.IsWebSocketUpgrade(r) {
			qu, qp := wsQueryCredentials(r)
			if s.authenticate(qu, qp) {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Neither super admin nor registered user matched
		w.Header().Set("WWW-Authenticate", `Basic realm="vigil"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}

// authenticate reports whether the credentials match the super admin defined in
// the config file or a registered user in the user database.
func (s *Server) authenticate(username, password string) bool {
	if username == "" || password == "" {
		return false
	}

	// First, check if it's the super admin user from config
	if s.config != nil && s.config.BasicAuth.Enabled &&
		username == s.config.BasicAuth.Username && password == s.config.BasicAuth.Password {
		// Super admin has full access
		return true
	}

	// Second, check against registered users in the user database
	if s.userDatabase != nil {
		isValid, err := s.userDatabase.ValidatePassword(username, password)
		if err != nil {
			log.Printf("Error validating user password: %v", err)
			return false
		}
		return isValid
	}

	return false
}

// wsQueryCredentials extracts the credentials a WebSocket client carries in the
// upgrade URL (`?username=...&password=...`). Browsers are unable to set an
// Authorization header on a WebSocket handshake, so this is the only way for a
// web console to authenticate the connection with fresh credentials.
func wsQueryCredentials(r *http.Request) (username, password string) {
	q := r.URL.Query()
	return q.Get("username"), q.Get("password")
}

// redactQueryCredentials masks password values in a raw query string so the
// credentials carried by WebSocket upgrade URLs never reach the audit log.
func redactQueryCredentials(rawQuery string) string {
	if rawQuery == "" {
		return rawQuery
	}

	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		key := part
		if idx := strings.Index(part, "="); idx >= 0 {
			key = part[:idx]
		}
		switch strings.ToLower(key) {
		case "password", "passwd", "pass", "pwd":
			parts[i] = key + "=***"
		}
	}
	return strings.Join(parts, "&")
}

// isLoopbackRequest reports whether the request originates from loopback.
func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// API response helpers
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

// getNamespace returns the namespace from path vars, defaulting to "default".
func getNamespace(vars map[string]string) string {
	namespace := vars["namespace"]

	// 兼容旧版API，没有指定namespace时使用"default"
	if namespace == "" {
		namespace = "default"
	}
	return namespace
}

// dockerContainerResource extracts the container id from /api/docker/containers/{id}/...
// for audit resource tagging.
func dockerContainerResource(path string) string {
	prefix := "/api/docker/containers/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	if idx := strings.Index(rest, "/"); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

// dockerImageResource extracts the image id from /api/docker/images/{id}/...
// for audit resource tagging.
func dockerImageResource(path string) string {
	prefix := "/api/docker/images/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	if idx := strings.Index(rest, "/"); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

// isDockerRegistryRoute reports whether path belongs to the Docker Registry V2 API.
func isDockerRegistryRoute(path string) bool {
	return strings.HasPrefix(path, "/v2/")
}

// registryActionAndResource maps a Registry V2 path/method to an audit action and resource.
func registryActionAndResource(path, method string) (audit.ActionType, string) {
	resource := ""
	if idx := strings.Index(path, "/manifests/"); idx >= 0 {
		resource = path[idx+len("/manifests/"):]
		path = path[:idx+len("/manifests/")]
	} else if idx := strings.Index(path, "/blobs/uploads/"); idx >= 0 {
		resource = path[idx+len("/blobs/uploads/"):]
		path = path[:idx+len("/blobs/uploads/")]
	} else if idx := strings.Index(path, "/blobs/"); idx >= 0 {
		resource = path[idx+len("/blobs/"):]
		path = path[:idx+len("/blobs/")]
	}

	switch {
	case path == "/v2/_catalog":
		return audit.ActionDockerRegistryCatalogList, resource
	case strings.HasSuffix(path, "/tags/list"):
		return audit.ActionDockerRegistryTagsList, resource
	case strings.HasSuffix(path, "/manifests/"):
		switch method {
		case http.MethodHead:
			return audit.ActionDockerRegistryManifestGet, resource
		case http.MethodGet:
			return audit.ActionDockerRegistryManifestGet, resource
		case http.MethodPut:
			return audit.ActionDockerRegistryManifestPut, resource
		case http.MethodDelete:
			return audit.ActionDockerRegistryManifestDelete, resource
		}
	case strings.HasSuffix(path, "/blobs/uploads/"):
		switch method {
		case http.MethodPost:
			return audit.ActionDockerRegistryUploadInit, resource
		case http.MethodPatch:
			return audit.ActionDockerRegistryUploadChunk, resource
		case http.MethodPut:
			return audit.ActionDockerRegistryUploadComplete, resource
		case http.MethodDelete:
			return audit.ActionDockerRegistryUploadComplete, resource
		}
	case strings.HasSuffix(path, "/blobs/"):
		switch method {
		case http.MethodHead:
			return audit.ActionDockerRegistryBlobGet, resource
		case http.MethodGet:
			return audit.ActionDockerRegistryBlobGet, resource
		case http.MethodDelete:
			return audit.ActionDockerRegistryBlobDelete, resource
		}
	}
	return audit.ActionType("docker_registry_unknown"), resource
}

// getConnectionUser extracts the authenticated user from the request context
func (s *Server) getConnectionUser(r *http.Request) string {
	// Check if authentication is enabled and get user from headers
	if s.config.BasicAuth.Enabled {
		if auth := r.Header.Get("Authorization"); auth != "" {
			// Extract user from Basic Auth header if possible
			return "authenticated" // Simplified - in real implementation, decode Basic Auth to extract user
		}
	}
	return "anonymous" // Use anonymous user when auth is disabled or no valid auth provided
}

// RegisterSSHConnection registers a new SSH connection
func (s *Server) RegisterSSHConnection(id string, vmName string, clientIP string, username string) {
	s.sshConnectionsMu.Lock()
	defer s.sshConnectionsMu.Unlock()

	s.sshConnections[id] = &SSHConnectionInfo{
		ID:          id,
		VMName:      vmName,
		ClientIP:    clientIP,
		Username:    username,
		ConnectedAt: time.Now(),
		Duration:    "0s",
	}
}

// UnregisterSSHConnection removes an SSH connection
func (s *Server) UnregisterSSHConnection(id string) {
	s.sshConnectionsMu.Lock()
	defer s.sshConnectionsMu.Unlock()

	delete(s.sshConnections, id)
}

// GetSSHConnections returns all active SSH connections
func (s *Server) GetSSHConnections() []*SSHConnectionInfo {
	s.sshConnectionsMu.RLock()
	defer s.sshConnectionsMu.RUnlock()

	connections := make([]*SSHConnectionInfo, 0, len(s.sshConnections))
	for _, conn := range s.sshConnections {
		// Calculate duration since connection started
		duration := time.Since(conn.ConnectedAt)
		conn.Duration = duration.Truncate(time.Second).String()
		connections = append(connections, conn)
	}
	return connections
}

// CloseSSHConnection closes a specific SSH connection
func (s *Server) CloseSSHConnection(id string) bool {
	s.sshConnectionsMu.Lock()
	defer s.sshConnectionsMu.Unlock()

	if _, exists := s.sshConnections[id]; exists {
		delete(s.sshConnections, id)
		return true
	}
	return false
}

// CloseAllSSHConnections closes all SSH connections
func (s *Server) CloseAllSSHConnections() int {
	s.sshConnectionsMu.Lock()
	defer s.sshConnectionsMu.Unlock()

	count := len(s.sshConnections)
	s.sshConnections = make(map[string]*SSHConnectionInfo)
	return count
}

// Start starts the HTTP server
func (s *Server) Start() error {
	addr := s.config.Addr
	// Use default address if not configured
	if addr == "" {
		addr = ":57575"
		log.Printf("Warning: no address configured, using default %s", addr)
	}
	// 获取路由
	r := s.Router()

	// 应用日志中间件到所有路由
	loggedRouter := s.LoggingMiddleware(r)

	var handler http.Handler = loggedRouter
	if s.config.BasicAuth.Enabled {
		handler = s.BasicAuthMiddleware(handler)
		log.Printf("Basic Auth enabled for API")
	} else {
		log.Printf("Basic Auth not configured; API runs without authentication")
	}

	// 检查是否配置了 HTTPS 证书和密钥
	if s.config.HTTPS.Enabled {
		// 检查证书和密钥文件是否存在
		if _, err := os.Stat(s.config.HTTPS.CertPath); os.IsNotExist(err) {
			log.Printf("Warning: HTTPS certificate file not found: %s", s.config.HTTPS.CertPath)
			log.Printf("Starting API server on %s (HTTP)", addr)
			return http.ListenAndServe(addr, handler)
		}
		if _, err := os.Stat(s.config.HTTPS.KeyPath); os.IsNotExist(err) {
			log.Printf("Warning: HTTPS private key file not found: %s", s.config.HTTPS.KeyPath)
			log.Printf("Starting API server on %s (HTTP)", addr)
			return http.ListenAndServe(addr, handler)
		}

		// 尝试加载证书和密钥，验证它们是否匹配
		_, err := tls.LoadX509KeyPair(s.config.HTTPS.CertPath, s.config.HTTPS.KeyPath)
		if err != nil {
			log.Printf("Error: Failed to load HTTPS certificate and key: %v", err)
			log.Printf("This usually happens when the certificate and private key do not match.")
			log.Printf("Please generate a new certificate and key pair, or check your configuration.")
			log.Printf("Starting API server on %s (HTTP)", addr)
			return http.ListenAndServe(addr, handler)
		}

		log.Printf("Starting API server on %s (HTTPS)", addr)
		return http.ListenAndServeTLS(addr, s.config.HTTPS.CertPath, s.config.HTTPS.KeyPath, handler)
	} else {
		log.Printf("Starting API server on %s (HTTP)", addr)
		return http.ListenAndServe(addr, handler)
	}
}

// Stop stops the HTTP server and cleans up resources
func (s *Server) Stop() {
	// Close VM database connection
	if s.vmManager != nil {
		s.vmManager.Close()
	}

	// Close login log database connection
	if s.loginLogDatabase != nil {
		s.loginLogDatabase.Close()
	}

	// Close command template database connection
	if s.commandTemplateDB != nil {
		s.commandTemplateDB.Close()
	}

	// Close command history database connection
	if s.commandHistoryDB != nil {
		s.commandHistoryDB.Close()
	}

	// Close schedule database connections
	if s.scheduleDB != nil {
		s.scheduleDB.Close()
	}
	if s.scheduleExecutionDB != nil {
		s.scheduleExecutionDB.Close()
	}

	// Stop the scheduler
	if s.scheduler != nil {
		s.scheduler.Stop()
	}

	// Cancel any in-flight file-transfer goroutines (state is preserved so
	// RUNNING tasks resume on next startup).
	if s.filetransfer != nil {
		s.filetransfer.Shutdown()
	}

	// Close Docker manager connection.
	if s.dockerManager != nil {
		s.dockerManager.Close()
	}

	// Close Docker registry manager.
	if s.dockerRegistryManager != nil {
		s.dockerRegistryManager.Close()
	}

	// Stop the poll-mode agent (drains in-flight tasks and NACKs the rest).
	// This runs before the proxy shutdown because poll proxy_session
	// tunnels borrow the proxy tunnel core.
	if s.pollAgent != nil {
		s.pollAgent.Stop()
	}

	// Stop reverse proxy listeners and close the instance store.
	if s.proxyManager != nil {
		s.proxyManager.Shutdown(context.Background())
	}
}

// initCommandTemplateDB 初始化命令模板数据库
func initCommandTemplateDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema, err := dbsql.LoadCommandTemplatesSchema()
	if err != nil {
		db.Close()
		return nil, err
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// initCommandHistoryDB 初始化命令历史数据库
func initCommandHistoryDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema, err := dbsql.LoadCommandHistorySchema()
	if err != nil {
		db.Close()
		return nil, err
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// initScheduleDB 初始化定时任务数据库
func initScheduleDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema, err := dbsql.LoadSchedulesSchema()
	if err != nil {
		db.Close()
		return nil, err
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// initScheduleExecutionDB 初始化定时任务执行历史数据库
func initScheduleExecutionDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema, err := dbsql.LoadScheduleExecutionsSchema()
	if err != nil {
		db.Close()
		return nil, err
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
