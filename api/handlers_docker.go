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
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/casuallc/vigil/docker"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/gorilla/mux"
)

// handleDockerListContainers GET /api/docker/containers?all=true
func (s *Server) handleDockerListContainers(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	all := r.URL.Query().Get("all") == "true"
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	containers, err := s.dockerManager.ListContainers(ctx, all)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, docker.ToContainerSummaries(containers))
}

// handleDockerInspectContainer GET /api/docker/containers/{id}
func (s *Server) handleDockerInspectContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	info, err := s.dockerManager.InspectContainer(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// handleDockerCreateContainer POST /api/docker/containers
func (s *Server) handleDockerCreateContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	var req docker.CreateContainerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Image == "" {
		writeError(w, http.StatusBadRequest, "image is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	id, err := s.dockerManager.CreateContainer(ctx, req.Name, req.Image, req.Cmd, req.Env, req.Ports)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

// handleDockerRemoveContainer DELETE /api/docker/containers/{id}?force=true
func (s *Server) handleDockerRemoveContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	force := r.URL.Query().Get("force") == "true"

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := s.dockerManager.RemoveContainer(ctx, id, force); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// handleDockerStartContainer POST /api/docker/containers/{id}/start
func (s *Server) handleDockerStartContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := s.dockerManager.StartContainer(ctx, id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

// handleDockerStopContainer POST /api/docker/containers/{id}/stop
func (s *Server) handleDockerStopContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	var req struct {
		Timeout *int `json:"timeout,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := s.dockerManager.StopContainer(ctx, id, req.Timeout); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

// handleDockerRestartContainer POST /api/docker/containers/{id}/restart
func (s *Server) handleDockerRestartContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	var req struct {
		Timeout *int `json:"timeout,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := s.dockerManager.RestartContainer(ctx, id, req.Timeout); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restarted"})
}

// handleDockerPauseContainer POST /api/docker/containers/{id}/pause
func (s *Server) handleDockerPauseContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := s.dockerManager.PauseContainer(ctx, id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "paused"})
}

// handleDockerUnpauseContainer POST /api/docker/containers/{id}/unpause
func (s *Server) handleDockerUnpauseContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := s.dockerManager.UnpauseContainer(ctx, id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "unpaused"})
}

// handleDockerExecContainer POST /api/docker/containers/{id}/exec
func (s *Server) handleDockerExecContainer(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	var req docker.ExecContainerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Command == "" {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	output, err := s.dockerManager.ExecCommand(ctx, id, []string{"sh", "-c", req.Command}, req.Tty)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(output))
}

// handleDockerStreamLogs GET /api/docker/containers/{id}/logs?follow=true&tail=100&since=...
func (s *Server) handleDockerStreamLogs(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	follow := r.URL.Query().Get("follow") == "true"
	tail := r.URL.Query().Get("tail")
	since := r.URL.Query().Get("since")

	ctx := r.Context()
	if !follow {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	flusher, ok := w.(http.Flusher)
	if ok {
		flusher.Flush()
	}

	fw := &flushWriter{w: w, flusher: flusher}
	if err := s.dockerManager.StreamLogs(ctx, id, follow, tail, since, fw); err != nil {
		log.Printf("Docker log stream error: %v", err)
	}
}

// handleDockerStreamStats GET /api/docker/containers/{id}/stats?stream=true
func (s *Server) handleDockerStreamStats(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	stream := r.URL.Query().Get("stream") != "false" // default true

	ctx := r.Context()
	if !stream {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.WriteHeader(http.StatusOK)
	flusher, ok := w.(http.Flusher)
	if ok {
		flusher.Flush()
	}

	fw := &flushWriter{w: w, flusher: flusher}
	if err := s.dockerManager.StreamStats(ctx, id, stream, fw); err != nil {
		log.Printf("Docker stats stream error: %v", err)
	}
}

// handleDockerComposeDeploy POST /api/docker/composes
func (s *Server) handleDockerComposeDeploy(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	var req docker.ComposeDeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "content is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	status, err := s.composeManager.DeployProject(ctx, req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, status)
}

// handleDockerComposeDeployFromDir POST /api/docker/composes/dir
func (s *Server) handleDockerComposeDeployFromDir(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	var req docker.ComposeDeployFromDirRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Dir == "" {
		writeError(w, http.StatusBadRequest, "dir is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	status, err := s.composeManager.DeployProjectFromDir(ctx, req)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "already exists") {
			writeError(w, http.StatusConflict, msg)
			return
		}
		if strings.Contains(msg, "dir is required") ||
			strings.Contains(msg, "does not exist") ||
			strings.Contains(msg, "is not a directory") ||
			strings.Contains(msg, "docker-compose.yml not found") ||
			strings.Contains(msg, "project name") {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		writeError(w, http.StatusInternalServerError, msg)
		return
	}
	writeJSON(w, http.StatusCreated, status)
}

// handleDockerComposeGet GET /api/docker/composes/{project}
func (s *Server) handleDockerComposeGet(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	project := mux.Vars(r)["project"]
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	status, err := s.composeManager.GetProject(ctx, project)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, status)
}

// handleDockerComposeRemove DELETE /api/docker/composes/{project}?force=true
func (s *Server) handleDockerComposeRemove(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	project := mux.Vars(r)["project"]
	force := r.URL.Query().Get("force") == "true"

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := s.composeManager.RemoveProject(ctx, project, force); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// handleDockerComposeVersion GET /api/docker/compose-version
func (s *Server) handleDockerComposeVersion(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	version, err := s.composeManager.Version(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, version)
}

// handleDockerComposeStart POST /api/docker/composes/{project}/start
func (s *Server) handleDockerComposeStart(w http.ResponseWriter, r *http.Request) {
	s.composeProjectAction(w, r, "start")
}

// handleDockerComposeStop POST /api/docker/composes/{project}/stop
func (s *Server) handleDockerComposeStop(w http.ResponseWriter, r *http.Request) {
	s.composeProjectAction(w, r, "stop")
}

// handleDockerComposeRestart POST /api/docker/composes/{project}/restart
func (s *Server) handleDockerComposeRestart(w http.ResponseWriter, r *http.Request) {
	s.composeProjectAction(w, r, "restart")
}

// handleDockerComposeUp POST /api/docker/composes/{project}/up
func (s *Server) handleDockerComposeUp(w http.ResponseWriter, r *http.Request) {
	s.composeProjectAction(w, r, "up")
}

// composeProjectAction runs a lifecycle action (start/stop/restart/up) against
// a compose project and writes the resulting project status. An optional JSON
// body {"timeout": seconds} is honored by the stop and restart actions.
func (s *Server) composeProjectAction(w http.ResponseWriter, r *http.Request, action string) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	project := mux.Vars(r)["project"]

	var timeout *int
	if action == "stop" || action == "restart" {
		var req struct {
			Timeout *int `json:"timeout,omitempty"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		timeout = req.Timeout
	}

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	var (
		status *docker.ComposeProjectStatus
		err    error
	)
	switch action {
	case "start", "up":
		// The original compose YAML is not stored, so "up" can only start
		// existing project containers; redeploy via POST /api/docker/composes
		// to recreate them.
		status, err = s.composeManager.StartProject(ctx, project)
	case "stop":
		status, err = s.composeManager.StopProject(ctx, project, timeout)
	case "restart":
		status, err = s.composeManager.RestartProject(ctx, project, timeout)
	default:
		writeError(w, http.StatusBadRequest, "unsupported compose action: "+action)
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, status)
}

// handleDockerComposeDown POST /api/docker/composes/{project}/down?force=true
func (s *Server) handleDockerComposeDown(w http.ResponseWriter, r *http.Request) {
	if s.composeManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker compose manager not initialized")
		return
	}

	project := mux.Vars(r)["project"]
	force := r.URL.Query().Get("force") == "true"

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := s.composeManager.RemoveProject(ctx, project, force); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// handleDockerListImages GET /api/docker/images?all=true&dangling=true&label=...&filter=...
func (s *Server) handleDockerListImages(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	opts := image.ListOptions{All: r.URL.Query().Get("all") == "true"}
	args := filters.NewArgs()

	if r.URL.Query().Get("dangling") == "true" {
		args.Add("dangling", "true")
	}
	for _, label := range r.URL.Query()["label"] {
		args.Add("label", label)
	}
	if filterJSON := r.URL.Query().Get("filter"); filterJSON != "" {
		parsed, err := filters.FromJSON(filterJSON)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid filter JSON: "+err.Error())
			return
		}
		args = parsed
	}
	opts.Filters = args

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	images, err := s.dockerManager.ListImages(ctx, opts)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, docker.ToImageSummaries(images))
}

// handleDockerInspectImage GET /api/docker/images/{id}
func (s *Server) handleDockerInspectImage(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	info, err := s.dockerManager.InspectImage(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// handleDockerPullImage POST /api/docker/images/pull
func (s *Server) handleDockerPullImage(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	var req docker.PullImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Image == "" {
		writeError(w, http.StatusBadRequest, "image is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	if err := s.dockerManager.PullImage(ctx, req.Image); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "pulled"})
}

// handleDockerRemoveImage DELETE /api/docker/images/{id}?force=true&noprune=false
func (s *Server) handleDockerRemoveImage(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	force := r.URL.Query().Get("force") == "true"
	noPrune := r.URL.Query().Get("noprune") == "true"

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	deleted, err := s.dockerManager.RemoveImage(ctx, id, force, noPrune)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := docker.ImageRemoveResponse{Deleted: make([]docker.ImageDeleteResponseItem, 0, len(deleted))}
	for _, d := range deleted {
		resp.Deleted = append(resp.Deleted, docker.ImageDeleteResponseItem{
			Deleted:  d.Deleted,
			Untagged: d.Untagged,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleDockerTagImage POST /api/docker/images/tag
func (s *Server) handleDockerTagImage(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	var req docker.TagImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Source == "" || req.Target == "" {
		writeError(w, http.StatusBadRequest, "source and target are required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := s.dockerManager.TagImage(ctx, req.Source, req.Target); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "tagged"})
}

// handleDockerImageHistory GET /api/docker/images/{id}/history
func (s *Server) handleDockerImageHistory(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	history, err := s.dockerManager.ImageHistory(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// handleDockerPing GET /api/docker/ping
func (s *Server) handleDockerPing(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	ping, err := s.dockerManager.Ping(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ping)
}

// handleDockerVersion GET /api/docker/version
func (s *Server) handleDockerVersion(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	version, err := s.dockerManager.Version(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, version)
}

// handleDockerLoadImage POST /api/docker/images/load
func (s *Server) handleDockerLoadImage(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	var req docker.LoadImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	task := &docker.LoadImageTask{
		URL:      req.URL,
		Metadata: req.Metadata,
		State:    taskStatePending,
	}
	taskID := s.loadImageTasks.create(task)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()

		s.loadImageTasks.update(taskID, func(t *docker.LoadImageTask) {
			t.State = taskStateDownloading
		})

		// LoadImageFromURL downloads and loads the image in one call.
		s.loadImageTasks.update(taskID, func(t *docker.LoadImageTask) {
			t.State = taskStateLoading
		})

		images, err := s.dockerManager.LoadImageFromURL(ctx, req.URL, req.Metadata)
		if err != nil {
			s.loadImageTasks.update(taskID, func(t *docker.LoadImageTask) {
				t.State = taskStateFailed
				t.ErrorMsg = err.Error()
			})
			return
		}

		s.loadImageTasks.update(taskID, func(t *docker.LoadImageTask) {
			t.State = taskStateSuccess
			t.Images = images
		})
	}()

	writeJSON(w, http.StatusAccepted, docker.LoadImageResponse{TaskID: taskID})
}

// handleDockerLoadImageStatus GET /api/docker/images/load/{id}/status
func (s *Server) handleDockerLoadImageStatus(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	task, ok := s.loadImageTasks.get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// handleDockerLoadImageDelete DELETE /api/docker/images/load/{id}
func (s *Server) handleDockerLoadImageDelete(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	id := mux.Vars(r)["id"]
	if !s.loadImageTasks.delete(id) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// handleDockerLoadImageList GET /api/docker/images/load
func (s *Server) handleDockerLoadImageList(w http.ResponseWriter, r *http.Request) {
	if s.dockerManager == nil {
		writeError(w, http.StatusServiceUnavailable, "docker manager not initialized")
		return
	}

	state := r.URL.Query().Get("state")

	var tasks []*docker.LoadImageTask
	if state != "" {
		tasks = s.loadImageTasks.listByState(state)
	} else {
		tasks = s.loadImageTasks.list()
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	const maxLimit = 1000
	if limit <= 0 || limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}

	if offset > len(tasks) {
		offset = len(tasks)
	}
	end := offset + limit
	if end > len(tasks) {
		end = len(tasks)
	}

	writeJSON(w, http.StatusOK, tasks[offset:end])
}

// flushWriter wraps an http.ResponseWriter so that every Write is followed by a
// Flush. This is required for real-time streaming endpoints (logs, stats) where
// the default ResponseWriter buffers data until its internal buffer is full.
type flushWriter struct {
	w       io.Writer
	flusher http.Flusher
}

func (fw *flushWriter) Write(p []byte) (int, error) {
	n, err := fw.w.Write(p)
	if fw.flusher != nil {
		fw.flusher.Flush()
	}
	return n, err
}
