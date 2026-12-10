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
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/casuallc/vigil/docker"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/image"
	"github.com/gorilla/websocket"
)

// DockerPing pings the Docker daemon.
func (c *Client) DockerPing() (types.Ping, error) {
	var ping types.Ping
	resp, err := c.doRequest("GET", "/api/docker/ping", nil)
	if err != nil {
		return ping, err
	}

	if resp.StatusCode != http.StatusOK {
		return ping, c.errorFromResponse(resp)
	}

	if err := c.getJSONResponse(resp, &ping); err != nil {
		return ping, err
	}
	return ping, nil
}

// DockerVersion returns version information about the Docker daemon.
func (c *Client) DockerVersion() (types.Version, error) {
	var version types.Version
	resp, err := c.doRequest("GET", "/api/docker/version", nil)
	if err != nil {
		return version, err
	}

	if resp.StatusCode != http.StatusOK {
		return version, c.errorFromResponse(resp)
	}

	if err := c.getJSONResponse(resp, &version); err != nil {
		return version, err
	}
	return version, nil
}

// DockerListContainers lists all Docker containers.
func (c *Client) DockerListContainers(all bool) ([]docker.ContainerSummary, error) {
	path := "/api/docker/containers?all=" + strconv.FormatBool(all)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var containers []docker.ContainerSummary
	if err := c.getJSONResponse(resp, &containers); err != nil {
		return nil, err
	}
	return containers, nil
}

// DockerInspectContainer inspects a container.
func (c *Client) DockerInspectContainer(id string) (types.ContainerJSON, error) {
	var info types.ContainerJSON
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/containers/%s", id), nil)
	if err != nil {
		return info, err
	}

	if resp.StatusCode != http.StatusOK {
		return info, c.errorFromResponse(resp)
	}

	if err := c.getJSONResponse(resp, &info); err != nil {
		return info, err
	}
	return info, nil
}

// DockerCreateContainer creates a new container.
func (c *Client) DockerCreateContainer(name, image string, cmd, env []string, ports map[string]string) (string, error) {
	reqBody := docker.CreateContainerRequest{
		Name:  name,
		Image: image,
		Cmd:   cmd,
		Env:   env,
		Ports: ports,
	}
	resp, err := c.doRequest("POST", "/api/docker/containers", reqBody)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusCreated {
		return "", c.errorFromResponse(resp)
	}

	var result map[string]string
	if err := c.getJSONResponse(resp, &result); err != nil {
		return "", err
	}
	return result["id"], nil
}

// DockerStartContainer starts a container.
func (c *Client) DockerStartContainer(id string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/start", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerStopContainer stops a container with an optional timeout.
func (c *Client) DockerStopContainer(id string, timeout *int) error {
	reqBody := map[string]interface{}{}
	if timeout != nil {
		reqBody["timeout"] = *timeout
	}
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/stop", id), reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerRestartContainer restarts a container with an optional timeout.
func (c *Client) DockerRestartContainer(id string, timeout *int) error {
	reqBody := map[string]interface{}{}
	if timeout != nil {
		reqBody["timeout"] = *timeout
	}
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/restart", id), reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerPauseContainer pauses a container.
func (c *Client) DockerPauseContainer(id string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/pause", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerUnpauseContainer unpauses a container.
func (c *Client) DockerUnpauseContainer(id string) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/unpause", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerRemoveContainer removes a container.
func (c *Client) DockerRemoveContainer(id string, force bool) error {
	path := fmt.Sprintf("/api/docker/containers/%s", id)
	if force {
		path += "?force=true"
	}
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerExecContainer executes a one-shot command in a container.
func (c *Client) DockerExecContainer(id, command string, tty bool) (string, error) {
	reqBody := docker.ExecContainerRequest{
		Command: command,
		Tty:     tty,
	}
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/containers/%s/exec", id), reqBody)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", c.errorFromResponse(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// DockerStreamLogs streams container logs over HTTP.
func (c *Client) DockerStreamLogs(id string, follow bool, tail, since string) (io.ReadCloser, error) {
	q := url.Values{}
	q.Set("follow", strconv.FormatBool(follow))
	if tail != "" {
		q.Set("tail", tail)
	}
	if since != "" {
		q.Set("since", since)
	}
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/containers/%s/logs?%s", id, q.Encode()), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}
	return resp.Body, nil
}

// DockerStreamStats streams container stats over HTTP.
func (c *Client) DockerStreamStats(id string, stream bool) (io.ReadCloser, error) {
	q := url.Values{}
	q.Set("stream", strconv.FormatBool(stream))
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/containers/%s/stats?%s", id, q.Encode()), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}
	return resp.Body, nil
}

// DockerExecWebSocket opens an interactive exec WebSocket for a container.
func (c *Client) DockerExecWebSocket(id, command string, tty bool, width, height int) (*websocket.Conn, error) {
	wsScheme := "ws"
	if strings.HasPrefix(c.baseURL, "https://") {
		wsScheme = "wss"
	}
	baseURL := strings.TrimPrefix(c.baseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")

	wsURL := fmt.Sprintf("%s://%s/api/docker/containers/%s/exec/ws", wsScheme, baseURL, id)

	headers := http.Header{}
	if c.basicUser != "" && c.basicPass != "" {
		auth := c.basicUser + ":" + c.basicPass
		encodedAuth := base64.StdEncoding.EncodeToString([]byte(auth))
		headers.Add("Authorization", "Basic "+encodedAuth)
	}

	dialer := c.internalWebSocketDialer()
	conn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		return nil, err
	}

	initMsg := docker.WSExecRequest{
		Command: command,
		Tty:     tty,
		Width:   width,
		Height:  height,
	}
	if err := conn.WriteJSON(initMsg); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

// DockerLogsWebSocket opens a log streaming WebSocket for a container.
func (c *Client) DockerLogsWebSocket(id, tail, since string) (*websocket.Conn, error) {
	wsScheme := "ws"
	if strings.HasPrefix(c.baseURL, "https://") {
		wsScheme = "wss"
	}
	baseURL := strings.TrimPrefix(c.baseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")

	q := url.Values{}
	if tail != "" {
		q.Set("tail", tail)
	}
	if since != "" {
		q.Set("since", since)
	}

	wsURL := fmt.Sprintf("%s://%s/api/docker/containers/%s/logs/ws?%s", wsScheme, baseURL, id, q.Encode())

	headers := http.Header{}
	if c.basicUser != "" && c.basicPass != "" {
		auth := c.basicUser + ":" + c.basicPass
		encodedAuth := base64.StdEncoding.EncodeToString([]byte(auth))
		headers.Add("Authorization", "Basic "+encodedAuth)
	}

	dialer := c.internalWebSocketDialer()
	conn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// DockerComposeDeploy deploys a compose project.
func (c *Client) DockerComposeDeploy(req docker.ComposeDeployRequest) (*docker.ComposeProjectStatus, error) {
	resp, err := c.doRequest("POST", "/api/docker/composes", req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, c.errorFromResponse(resp)
	}

	var status docker.ComposeProjectStatus
	if err := c.getJSONResponse(resp, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// DockerComposeDeployFromDir deploys a compose project from a server-side directory.
func (c *Client) DockerComposeDeployFromDir(req docker.ComposeDeployFromDirRequest) (*docker.ComposeProjectStatus, error) {
	resp, err := c.doRequest("POST", "/api/docker/composes/dir", req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, c.errorFromResponse(resp)
	}

	var status docker.ComposeProjectStatus
	if err := c.getJSONResponse(resp, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// DockerComposeGet returns the status of a compose project.
func (c *Client) DockerComposeGet(project string) (*docker.ComposeProjectStatus, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/composes/%s", project), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var status docker.ComposeProjectStatus
	if err := c.getJSONResponse(resp, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// DockerComposeRemove removes a compose project.
func (c *Client) DockerComposeRemove(project string, force bool) error {
	path := fmt.Sprintf("/api/docker/composes/%s", project)
	if force {
		path += "?force=true"
	}
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerComposeStart starts all non-running containers of a compose project.
func (c *Client) DockerComposeStart(project string) (*docker.ComposeProjectStatus, error) {
	return c.dockerComposeAction(project, "start", nil)
}

// DockerComposeStop stops all running containers of a compose project.
func (c *Client) DockerComposeStop(project string, timeout *int) (*docker.ComposeProjectStatus, error) {
	return c.dockerComposeAction(project, "stop", timeout)
}

// DockerComposeRestart restarts all running containers of a compose project.
func (c *Client) DockerComposeRestart(project string, timeout *int) (*docker.ComposeProjectStatus, error) {
	return c.dockerComposeAction(project, "restart", timeout)
}

// DockerComposeUp starts all containers of a compose project.
// Note: the compose YAML is not stored server-side, so up can only start
// existing containers; use DockerComposeDeploy to create or recreate a project.
func (c *Client) DockerComposeUp(project string) (*docker.ComposeProjectStatus, error) {
	return c.dockerComposeAction(project, "up", nil)
}

// DockerComposeDown stops and removes all containers, networks, and volumes of
// a compose project.
func (c *Client) DockerComposeDown(project string, force bool) error {
	path := fmt.Sprintf("/api/docker/composes/%s/down", project)
	if force {
		path += "?force=true"
	}
	resp, err := c.doRequest("POST", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// dockerComposeAction invokes a compose project lifecycle action and returns
// the resulting project status.
func (c *Client) dockerComposeAction(project, action string, timeout *int) (*docker.ComposeProjectStatus, error) {
	var body any
	if timeout != nil {
		body = struct {
			Timeout *int `json:"timeout,omitempty"`
		}{Timeout: timeout}
	}
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/docker/composes/%s/%s", project, action), body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var status docker.ComposeProjectStatus
	if err := c.getJSONResponse(resp, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// DockerListImages lists Docker images.
func (c *Client) DockerListImages(all, dangling bool, labels []string, filter string) ([]docker.ImageSummary, error) {
	q := url.Values{}
	q.Set("all", strconv.FormatBool(all))
	q.Set("dangling", strconv.FormatBool(dangling))
	for _, label := range labels {
		q.Add("label", label)
	}
	if filter != "" {
		q.Set("filter", filter)
	}
	resp, err := c.doRequest("GET", "/api/docker/images?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var images []docker.ImageSummary
	if err := c.getJSONResponse(resp, &images); err != nil {
		return nil, err
	}
	return images, nil
}

// DockerInspectImage inspects a Docker image.
func (c *Client) DockerInspectImage(id string) (types.ImageInspect, error) {
	var info types.ImageInspect
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/images/%s", id), nil)
	if err != nil {
		return info, err
	}

	if resp.StatusCode != http.StatusOK {
		return info, c.errorFromResponse(resp)
	}

	if err := c.getJSONResponse(resp, &info); err != nil {
		return info, err
	}
	return info, nil
}

// DockerPullImage pulls a Docker image synchronously.
func (c *Client) DockerPullImage(image string) error {
	reqBody := docker.PullImageRequest{Image: image}
	resp, err := c.doRequest("POST", "/api/docker/images/pull", reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerRemoveImage removes a Docker image.
func (c *Client) DockerRemoveImage(id string, force, noPrune bool) (*docker.ImageRemoveResponse, error) {
	q := url.Values{}
	q.Set("force", strconv.FormatBool(force))
	q.Set("noprune", strconv.FormatBool(noPrune))
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/api/docker/images/%s?%s", id, q.Encode()), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var result docker.ImageRemoveResponse
	if err := c.getJSONResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DockerTagImage tags a Docker image.
func (c *Client) DockerTagImage(source, target string) error {
	reqBody := docker.TagImageRequest{Source: source, Target: target}
	resp, err := c.doRequest("POST", "/api/docker/images/tag", reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}

// DockerImageHistory returns the history of a Docker image.
func (c *Client) DockerImageHistory(id string) ([]image.HistoryResponseItem, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/images/%s/history", id), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var history []image.HistoryResponseItem
	if err := c.getJSONResponse(resp, &history); err != nil {
		return nil, err
	}
	return history, nil
}

// DockerLoadImage submits an asynchronous request to download and load a docker
// tar image archive.
func (c *Client) DockerLoadImage(req docker.LoadImageRequest) (*docker.LoadImageResponse, error) {
	resp, err := c.doRequest("POST", "/api/docker/images/load", req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusAccepted {
		return nil, c.errorFromResponse(resp)
	}

	var result docker.LoadImageResponse
	if err := c.getJSONResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DockerLoadImageStatus queries the status of an asynchronous image load task.
func (c *Client) DockerLoadImageStatus(taskID string) (*docker.LoadImageTask, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/docker/images/load/%s/status", taskID), nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var task docker.LoadImageTask
	if err := c.getJSONResponse(resp, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// DockerLoadImageList lists asynchronous image load tasks, optionally filtered by state.
func (c *Client) DockerLoadImageList(state string) ([]docker.LoadImageTask, error) {
	path := "/api/docker/images/load"
	if state != "" {
		path = path + "?state=" + url.QueryEscape(state)
	}

	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.errorFromResponse(resp)
	}

	var tasks []docker.LoadImageTask
	if err := c.getJSONResponse(resp, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// DockerDeleteLoadImage deletes an asynchronous image load task by ID.
func (c *Client) DockerDeleteLoadImage(taskID string) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/api/docker/images/load/%s", taskID), nil)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return c.errorFromResponse(resp)
	}
	return nil
}
