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

package vm

import (
  "bytes"
  "fmt"
  "github.com/pkg/sftp"
  "io"
  "log"
  "net"
  "os"
  "path"
  "strconv"
  "strings"
  "time"

  "golang.org/x/crypto/ssh"
)

// SSHClient 表示真正的SSH客户端
type SSHClient struct {
  username   string
  client     *ssh.Client
  config     *ssh.ClientConfig
  authorized bool
  session    *ssh.Session
}

// CommandLog 表示命令执行日志
type CommandLog struct {
  Command   string    `json:"command"`
  Username  string    `json:"username"`
  Timestamp time.Time `json:"timestamp"`
  ExitCode  int       `json:"exit_code"`
  Output    string    `json:"output"`
  IsAllowed bool      `json:"is_allowed"`
}

// 命令限制列表
var restrictedCommands = map[string]bool{
  "reboot": true, "shutdown": true, "init": true, "poweroff": true,
}

// NewSSHClient 创建一个新的SSH客户端
func NewSSHClient(config *SSHConfig) (*SSHClient, error) {
  // 这里可以添加用户认证逻辑
  if config.Username == "" {
    return nil, fmt.Errorf("username must be provided")
  }

  // 创建SSH客户端配置
  sshConfig := &ssh.ClientConfig{
    User: config.Username,
    HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
      // 忽略主机密钥验证（生产环境中应该验证）
      return nil
    },
  }

  // 添加认证方式
  if config.Password != "" {
    sshConfig.Auth = append(sshConfig.Auth, ssh.Password(config.Password))
  }

  if config.KeyPath != "" {
    // 支持私钥认证
    // 读取私钥文件内容
    privateKeyBytes, err := os.ReadFile(config.KeyPath)
    if err != nil {
      return nil, fmt.Errorf("failed to read private key file: %v", err)
    }

    // 解析私钥
    privateKey, err := ssh.ParsePrivateKey(privateKeyBytes)
    if err != nil {
      return nil, fmt.Errorf("failed to parse private key: %v", err)
    }
    sshConfig.Auth = append(sshConfig.Auth, ssh.PublicKeys(privateKey))
  }

  return &SSHClient{
    username:   config.Username,
    config:     sshConfig,
    authorized: true,
  }, nil
}

// NewSSHClientWithKeyboardInteractive 创建仅使用 keyboard-interactive 认证的SSH客户端。
// 用于服务器要求改密（SSH_MSG_USERAUTH_PASSWD_CHANGEREQ）的场景：此时若同时注册
// ssh.Password 认证方式，服务器会在密码回调阶段直接终止认证，无法进入改密交互。
func NewSSHClientWithKeyboardInteractive(config *SSHConfig, challenge ssh.KeyboardInteractiveChallenge) (*SSHClient, error) {
  if config.Username == "" {
    return nil, fmt.Errorf("username must be provided")
  }

  sshConfig := &ssh.ClientConfig{
    User: config.Username,
    HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
      return nil
    },
    Auth: []ssh.AuthMethod{ssh.KeyboardInteractive(challenge)},
  }

  return &SSHClient{
    username:   config.Username,
    config:     sshConfig,
    authorized: true,
  }, nil
}

// Connect 建立SSH连接
func (c *SSHClient) Connect(host string, port int) error {
  if !c.authorized {
    return fmt.Errorf("unauthorized user")
  }

  // 建立SSH连接
  addr := net.JoinHostPort(host, strconv.Itoa(port))
  client, err := ssh.Dial("tcp", addr, c.config)
  if err != nil {
    return wrapConnectError(addr, err)
  }

  c.client = client
  log.Printf("SSH connected to %s as user: %s", addr, c.username)
  return nil
}

// wrapConnectError 统一包装 SSH 连接错误，并识别服务器要求修改密码的场景，
// 使调用方可通过 errors.Is(err, ErrPasswordChangeRequired) 判断。
func wrapConnectError(addr string, err error) error {
  if strings.Contains(strings.ToLower(err.Error()), "password change required") {
    return fmt.Errorf("%w: %v", ErrPasswordChangeRequired, err)
  }
  return fmt.Errorf("failed to connect to %s: %w", addr, err)
}

// ExecuteCommand 执行命令（通过SSH连接）
func (c *SSHClient) ExecuteCommand(cmd string) (string, error) {
  if !c.authorized || c.client == nil {
    return "", fmt.Errorf("not connected to SSH server")
  }

  // 检查命令是否被限制
  cmdName := strings.Fields(cmd)[0]
  if restrictedCommands[cmdName] {
    log.Printf("Command execution denied: %s (restricted command)", cmd)
    return "", fmt.Errorf("command not allowed: %s", cmdName)
  }

  // 记录命令执行
  log.Printf("Executing command: %s (user: %s)", cmd, c.username)

  // 创建SSH会话
  session, err := c.client.NewSession()
  if err != nil {
    return "", fmt.Errorf("failed to create SSH session: %v", err)
  }
  defer session.Close()

  // 执行命令
  var stdout, stderr bytes.Buffer
  session.Stdout = &stdout
  session.Stderr = &stderr

  err = session.Run(cmd)
  exitCode := 0
  if err != nil {
    if exitErr, ok := err.(*ssh.ExitError); ok {
      exitCode = exitErr.ExitStatus()
    } else {
      return "", fmt.Errorf("failed to execute command: %v", err)
    }
  }

  output := stdout.String()
  if stderr.Len() > 0 {
    output += stderr.String()
  }

  // 记录命令执行结果
  commandLog := &CommandLog{
    Command:   cmd,
    Username:  c.username,
    Timestamp: time.Now(),
    ExitCode:  exitCode,
    Output:    output,
    IsAllowed: true,
  }

  // 打印命令日志
  log.Printf("Command executed: %+v", commandLog)

  return output, nil
}

// CreateSession 创建一个新的SSH会话
func (c *SSHClient) CreateSession() (*ssh.Session, error) {
  if !c.authorized || c.client == nil {
    return nil, fmt.Errorf("not connected to SSH server")
  }

  // 创建SSH会话
  session, err := c.client.NewSession()
  if err != nil {
    return nil, fmt.Errorf("failed to create SSH session: %v", err)
  }

  c.session = session
  return session, nil
}

// WindowChangeCallback 返回一个窗口大小变化的回调函数
func (c *SSHClient) WindowChangeCallback() func(int, int) {
  return func(w, h int) {
    if c.session != nil {
      c.session.WindowChange(h, w)
    }
  }
}

// UploadFile 上传文件到远程服务器
func (c *SSHClient) UploadFile(src io.Reader, dstPath string) error {
  if !c.authorized || c.client == nil {
    return fmt.Errorf("not connected to SSH server")
  }

  // 创建 SFTP 客户端
  sftpClient, err := sftp.NewClient(c.client)
  if err != nil {
    return fmt.Errorf("create sftp client failed: %w", err)
  }
  defer sftpClient.Close()

  // 确保远程目录存在
  dir := path.Dir(dstPath)
  if err := mkdirAllSFTP(sftpClient, dir); err != nil {
    return fmt.Errorf("create remote dir failed: %w", err)
  }

  // 创建远程文件（覆盖写）
  dstFile, err := sftpClient.OpenFile(
    dstPath,
    os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
  )
  if err != nil {
    return fmt.Errorf("open remote file failed: %w", err)
  }
  defer dstFile.Close()

  // 流式拷贝，支持大文件
  if _, err := io.Copy(dstFile, src); err != nil {
    return fmt.Errorf("upload failed: %w", err)
  }

  return nil
}

// UploadFileContent 上传字节内容到远程服务器
func (c *SSHClient) UploadFileContent(content []byte, dstPath string) error {
  return c.UploadFile(bytes.NewReader(content), dstPath)
}

func mkdirAllSFTP(c *sftp.Client, dir string) error {
  if dir == "." || dir == "/" {
    return nil
  }

  // 已存在直接返回
  if _, err := c.Stat(dir); err == nil {
    return nil
  }

  parent := path.Dir(dir)
  if parent != dir {
    if err := mkdirAllSFTP(c, parent); err != nil {
      return err
    }
  }

  // 忽略已存在错误（并发安全）
  if err := c.Mkdir(dir); err != nil {
    if _, statErr := c.Stat(dir); statErr == nil {
      return nil
    }
    return err
  }
  return nil
}

// DownloadFile 从远程服务器下载文件
func (c *SSHClient) DownloadFile(srcPath string) ([]byte, error) {
  if !c.authorized || c.client == nil {
    return nil, fmt.Errorf("not connected to SSH server")
  }

  // 创建SSH会话
  session, err := c.client.NewSession()
  if err != nil {
    return nil, fmt.Errorf("failed to create SSH session: %v", err)
  }
  defer session.Close()

  // 启动cat命令读取文件内容
  cmd := fmt.Sprintf("cat %s", srcPath)
  session.Stderr = os.Stderr

  // 读取命令输出
  output, err := session.Output(cmd)
  if err != nil {
    return nil, fmt.Errorf("failed to execute cat command: %v", err)
  }

  return output, nil
}

// ListFiles 列出远程服务器上的文件
func (c *SSHClient) ListFiles(root string, maxDepth int) ([]FileInfo, error) {
  if !c.authorized || c.client == nil {
    return nil, fmt.Errorf("not connected to SSH server")
  }

  sftpClient, err := sftp.NewClient(c.client)
  if err != nil {
    return nil, fmt.Errorf("create sftp client failed: %w", err)
  }
  defer sftpClient.Close()

  info, err := sftpClient.Stat(root)
  if err != nil {
    return nil, fmt.Errorf("stat path failed: %w", err)
  }
  if !info.IsDir() {
    return nil, fmt.Errorf("path is not a directory: %s", root)
  }

  var result []FileInfo
  err = listFilesRecursive(
    sftpClient,
    root,
    0,
    maxDepth,
    &result,
  )
  if err != nil {
    return nil, err
  }

  return result, nil
}

func listFilesRecursive(client *sftp.Client, dir string, depth int, maxDepth int, result *[]FileInfo) error {
  // 达到最大深度
  if depth > maxDepth {
    return nil
  }

  entries, err := client.ReadDir(dir)
  if err != nil {
    return err
  }

  for _, entry := range entries {
    fullPath := path.Join(dir, entry.Name())

    fi := FileInfo{
      Name:    entry.Name(),
      Path:    fullPath,
      Size:    entry.Size(),
      IsDir:   entry.IsDir(),
      Mode:    entry.Mode().String(),
      ModTime: entry.ModTime().Format(time.RFC3339),
      Depth:   depth + 1,
    }

    *result = append(*result, fi)
    if entry.IsDir() {
      if err := listFilesRecursive(
        client,
        fullPath,
        depth+1,
        maxDepth,
        result,
      ); err != nil {
        return err
      }
    }
  }
  return nil
}

// Close 关闭SSH连接
func (c *SSHClient) Close() error {
  if c.session != nil {
    c.session.Close()
    log.Printf("SSH session closed for user: %s", c.username)
  }

  if c.client != nil {
    err := c.client.Close()
    if err != nil {
      return fmt.Errorf("failed to close SSH connection: %v", err)
    }
    log.Printf("SSH connection closed for user: %s", c.username)
  }
  return nil
}

// AddRestrictedCommand 添加被限制的命令
func AddRestrictedCommand(cmd string) {
  restrictedCommands[cmd] = true
}

// RemoveRestrictedCommand 移除被限制的命令
func RemoveRestrictedCommand(cmd string) {
  delete(restrictedCommands, cmd)
}

// IsCommandRestricted 检查命令是否被限制
func IsCommandRestricted(cmd string) bool {
  cmdName := strings.Fields(cmd)[0]
  return restrictedCommands[cmdName]
}
