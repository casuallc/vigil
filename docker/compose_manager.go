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

package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	composetypes "github.com/compose-spec/compose-go/v2/types"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
)

// ComposeManager deploys and removes docker-compose projects using container labels.
type ComposeManager struct {
	mgr *Manager
}

// NewComposeManager creates a compose manager from a Docker manager.
func NewComposeManager(mgr *Manager) *ComposeManager {
	return &ComposeManager{mgr: mgr}
}

// Version returns the installed Docker Compose version by invoking the CLI.
// It tries the modern plugin form `docker compose version --short` first,
// then falls back to the legacy `docker-compose version --short`.
func (cm *ComposeManager) Version(ctx context.Context) (*ComposeVersionResponse, error) {
	out, err := cm.runComposeVersion(ctx, "docker", "compose")
	if err != nil {
		out, err = cm.runComposeVersion(ctx, "docker-compose")
		if err != nil {
			return nil, fmt.Errorf("failed to get docker-compose version: %w", err)
		}
	}
	return &ComposeVersionResponse{
		Version:   strings.TrimSpace(out),
		RawOutput: strings.TrimSpace(out),
	}, nil
}

func (cm *ComposeManager) runComposeVersion(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, args[0], append(args[1:], "version", "--short")...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return "", fmt.Errorf("%s: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}

// DeployProjectFromDir deploys a compose project by reading docker-compose.yml from a local directory.
func (cm *ComposeManager) DeployProjectFromDir(ctx context.Context, req ComposeDeployFromDirRequest) (*ComposeProjectStatus, error) {
	if req.Dir == "" {
		return nil, fmt.Errorf("dir is required")
	}
	info, err := os.Stat(req.Dir)
	if err != nil {
		return nil, fmt.Errorf("dir %q does not exist: %w", req.Dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("dir %q is not a directory", req.Dir)
	}

	project := req.Name
	if project == "" {
		project = filepath.Base(req.Dir)
	}
	project, err = NormalizeProjectName(project)
	if err != nil {
		return nil, err
	}

	composePath := filepath.Join(req.Dir, "docker-compose.yml")
	content, err := os.ReadFile(composePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("docker-compose.yml not found in %q", req.Dir)
		}
		return nil, fmt.Errorf("failed to read compose file: %w", err)
	}

	// Load an optional .env file from the same directory. Explicit env values
	// from the request take precedence over .env, and the server process
	// environment takes precedence over both (matching docker-compose CLI).
	env, err := LoadEnvFile(filepath.Join(req.Dir, ".env"))
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}
	for k, v := range req.Env {
		env[k] = v
	}

	return cm.DeployProject(ctx, ComposeDeployRequest{
		Name:    project,
		Content: string(content),
		Start:   req.Start,
		Env:     env,
	})
}

// DeployProject deploys a compose project from YAML.
func (cm *ComposeManager) DeployProject(ctx context.Context, req ComposeDeployRequest) (*ComposeProjectStatus, error) {
	project, err := NormalizeProjectName(req.Name)
	if err != nil {
		return nil, err
	}
	if req.Content == "" {
		return nil, fmt.Errorf("compose content is required")
	}

	// Build the interpolation environment: request env, then process env
	// (matching docker-compose CLI precedence).
	env := composeEnvMap(req.Env)

	proj, err := LoadCompose(ctx, project, []byte(req.Content), env)
	if err != nil {
		return nil, fmt.Errorf("failed to load compose project: %w", err)
	}

	// Stateless conflict check: reject if the project already has containers.
	existing, err := cm.mgr.ListProjectContainers(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing project containers: %w", err)
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("project %q already exists", project)
	}

	// Pull images once per image reference, skipping images already present
	// locally to match docker-compose up behavior.
	images := map[string]struct{}{}
	for _, svc := range proj.Services {
		images[svc.Image] = struct{}{}
	}
	for img := range images {
		if cm.mgr.ImageExists(ctx, img) {
			continue
		}
		if err := cm.mgr.PullImage(ctx, img); err != nil {
			return nil, fmt.Errorf("failed to pull image %q: %w", img, err)
		}
	}

	// Collect referenced networks and volumes.
	referencedNetworks := map[string]struct{}{}
	if len(proj.Services) > 0 {
		referencedNetworks["default"] = struct{}{}
	}
	referencedVolumes := map[string]struct{}{}
	for _, svc := range proj.Services {
		for netName := range svc.Networks {
			referencedNetworks[netName] = struct{}{}
		}
		for _, vm := range svc.Volumes {
			if vm.Type == "volume" || vm.Type == "" {
				if _, ok := proj.Volumes[vm.Source]; ok {
					referencedVolumes[vm.Source] = struct{}{}
				}
			}
		}
	}

	// Create networks.
	createdNetworks := map[string]string{}
	for netName := range referencedNetworks {
		if netName == "default" {
			dockerName := ProjectNetworkName(project, "default")
			id, err := cm.mgr.CreateNetwork(ctx, dockerName, project, ComposeNetwork{})
			if err != nil {
				return nil, fmt.Errorf("failed to create default network: %w", err)
			}
			createdNetworks[dockerName] = id
			continue
		}
		cfg, ok := proj.Networks[netName]
		if ok && bool(cfg.External) {
			// Verify external network exists (best-effort).
			list, err := cm.mgr.cli.NetworkList(ctx, network.ListOptions{})
			if err != nil {
				return nil, fmt.Errorf("failed to list networks: %w", err)
			}
			found := false
			for _, n := range list {
				if n.Name == netName {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("external network %q not found", netName)
			}
			continue
		}
		dockerName := ProjectNetworkName(project, netName)
		id, err := cm.mgr.CreateNetwork(ctx, dockerName, project, toComposeNetwork(cfg))
		if err != nil {
			return nil, fmt.Errorf("failed to create network %q: %w", netName, err)
		}
		createdNetworks[dockerName] = id
	}

	// Create volumes.
	createdVolumes := map[string]string{}
	for volName := range referencedVolumes {
		cfg, ok := proj.Volumes[volName]
		if ok && bool(cfg.External) {
			// Verify external volume exists (best-effort).
			list, err := cm.mgr.cli.VolumeList(ctx, volume.ListOptions{})
			if err != nil {
				return nil, fmt.Errorf("failed to list volumes: %w", err)
			}
			found := false
			for _, v := range list.Volumes {
				if v.Name == volName {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("external volume %q not found", volName)
			}
			continue
		}
		dockerName := ProjectVolumeName(project, volName)
		id, err := cm.mgr.CreateVolume(ctx, dockerName, project, toComposeVolume(cfg))
		if err != nil {
			return nil, fmt.Errorf("failed to create volume %q: %w", volName, err)
		}
		createdVolumes[dockerName] = id
	}

	// Create containers.
	createdContainers := []types.Container{}
	for _, svc := range proj.Services {
		replicas := ServiceReplicas(svc)
		for i := 1; i <= replicas; i++ {
			cfg, hostCfg, netCfg, err := serviceToDockerConfigs(project, svc.Name, svc, i, proj.Networks)
			if err != nil {
				return nil, fmt.Errorf("failed to build config for service %q: %w", svc.Name, err)
			}
			name := ServiceContainerName(project, svc.Name, i)
			resp, err := cm.mgr.cli.ContainerCreate(ctx, cfg, hostCfg, netCfg, nil, name)
			if err != nil {
				return nil, fmt.Errorf("failed to create container %q: %w", name, err)
			}
			createdContainers = append(createdContainers, types.Container{ID: resp.ID, Names: []string{"/" + name}, Image: svc.Image, Labels: cfg.Labels})
		}
	}

	// Start containers unless explicitly disabled.
	start := true
	if req.Start != nil {
		start = *req.Start
	}
	if start {
		for _, c := range createdContainers {
			if err := cm.mgr.StartContainer(ctx, c.ID); err != nil {
				return nil, fmt.Errorf("failed to start container %s: %w", c.ID, err)
			}
		}
	}

	services := make(map[string]composetypes.ServiceConfig, len(proj.Services))
	for _, svc := range proj.Services {
		services[svc.Name] = svc
	}
	status := cm.buildProjectStatus(project, services, createdContainers)
	return status, nil
}

// GetProject returns the current status of a compose project from container labels.
func (cm *ComposeManager) GetProject(ctx context.Context, project string) (*ComposeProjectStatus, error) {
	project, err := NormalizeProjectName(project)
	if err != nil {
		return nil, err
	}

	containers, err := cm.mgr.ListProjectContainers(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("failed to list project containers: %w", err)
	}

	// Build a minimal service map from labels; the original YAML is not stored.
	services := map[string]composetypes.ServiceConfig{}
	for _, c := range containers {
		svcName := c.Labels[ComposeServiceLabel]
		services[svcName] = composetypes.ServiceConfig{Name: svcName, Image: c.Image}
	}

	status := cm.buildProjectStatus(project, services, containers)
	return status, nil
}

// StartProject starts all non-running containers of a project and returns the
// updated project status. It returns an error if the project has no containers.
func (cm *ComposeManager) StartProject(ctx context.Context, project string) (*ComposeProjectStatus, error) {
	project, err := NormalizeProjectName(project)
	if err != nil {
		return nil, err
	}

	containers, err := cm.listProjectContainersOrNotFound(ctx, project)
	if err != nil {
		return nil, err
	}

	for _, c := range containers {
		if c.State == "running" {
			continue
		}
		if err := cm.mgr.StartContainer(ctx, c.ID); err != nil {
			return nil, fmt.Errorf("failed to start container %s: %w", c.ID, err)
		}
	}

	return cm.GetProject(ctx, project)
}

// StopProject stops all running containers of a project and returns the updated
// project status. An optional timeout (seconds) is applied to each container stop.
func (cm *ComposeManager) StopProject(ctx context.Context, project string, timeout *int) (*ComposeProjectStatus, error) {
	project, err := NormalizeProjectName(project)
	if err != nil {
		return nil, err
	}

	containers, err := cm.listProjectContainersOrNotFound(ctx, project)
	if err != nil {
		return nil, err
	}

	for _, c := range containers {
		if c.State != "running" {
			continue
		}
		if err := cm.mgr.StopContainer(ctx, c.ID, timeout); err != nil {
			return nil, fmt.Errorf("failed to stop container %s: %w", c.ID, err)
		}
	}

	return cm.GetProject(ctx, project)
}

// RestartProject restarts all running containers of a project and returns the
// updated project status. Stopped containers are left untouched, matching
// `docker compose restart` behavior.
func (cm *ComposeManager) RestartProject(ctx context.Context, project string, timeout *int) (*ComposeProjectStatus, error) {
	project, err := NormalizeProjectName(project)
	if err != nil {
		return nil, err
	}

	containers, err := cm.listProjectContainersOrNotFound(ctx, project)
	if err != nil {
		return nil, err
	}

	for _, c := range containers {
		if c.State != "running" {
			continue
		}
		if err := cm.mgr.RestartContainer(ctx, c.ID, timeout); err != nil {
			return nil, fmt.Errorf("failed to restart container %s: %w", c.ID, err)
		}
	}

	return cm.GetProject(ctx, project)
}

// listProjectContainersOrNotFound lists project containers and returns a
// "not found" error when the project has none.
func (cm *ComposeManager) listProjectContainersOrNotFound(ctx context.Context, project string) ([]types.Container, error) {
	containers, err := cm.mgr.ListProjectContainers(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("failed to list project containers: %w", err)
	}
	if len(containers) == 0 {
		return nil, fmt.Errorf("project %q not found", project)
	}
	return containers, nil
}

// RemoveProject stops and removes all containers, networks, and volumes for a project.
func (cm *ComposeManager) RemoveProject(ctx context.Context, project string, force bool) error {
	project, err := NormalizeProjectName(project)
	if err != nil {
		return err
	}

	containers, err := cm.mgr.ListProjectContainers(ctx, project)
	if err != nil {
		return fmt.Errorf("failed to list project containers: %w", err)
	}

	for _, c := range containers {
		if err := cm.mgr.RemoveContainer(ctx, c.ID, force); err != nil {
			return fmt.Errorf("failed to remove container %s: %w", c.ID, err)
		}
	}

	networks, err := cm.mgr.ListProjectNetworks(ctx, project)
	if err != nil {
		return fmt.Errorf("failed to list project networks: %w", err)
	}
	for _, n := range networks {
		if err := cm.mgr.RemoveNetwork(ctx, n.ID); err != nil {
			return fmt.Errorf("failed to remove network %s: %w", n.Name, err)
		}
	}

	volumes, err := cm.mgr.ListProjectVolumes(ctx, project)
	if err != nil {
		return fmt.Errorf("failed to list project volumes: %w", err)
	}
	for _, v := range volumes {
		if err := cm.mgr.RemoveVolume(ctx, v.Name, force); err != nil {
			return fmt.Errorf("failed to remove volume %s: %w", v.Name, err)
		}
	}

	return nil
}

func (cm *ComposeManager) buildProjectStatus(project string, services map[string]composetypes.ServiceConfig, containers []types.Container) *ComposeProjectStatus {
	status := &ComposeProjectStatus{Name: project}

	groups := map[string][]types.Container{}
	for _, c := range containers {
		svcName := c.Labels[ComposeServiceLabel]
		groups[svcName] = append(groups[svcName], c)
	}

	svcNames := make([]string, 0, len(groups))
	for name := range groups {
		svcNames = append(svcNames, name)
	}
	sort.Strings(svcNames)

	for _, svcName := range svcNames {
		svc := services[svcName]
		restart := svc.Restart
		if restart == "" && len(groups[svcName]) > 0 {
			restart = groups[svcName][0].Labels[ComposeRestartLabel]
		}
		svcStatus := ComposeServiceStatus{
			Name:     svcName,
			Image:    svc.Image,
			Restart:  restart,
			Replicas: len(groups[svcName]),
		}
		if len(svc.Command) > 0 {
			svcStatus.Command = fmt.Sprintf("%v", svc.Command)
		}
		for _, c := range groups[svcName] {
			svcStatus.Containers = append(svcStatus.Containers, ToContainerSummaries([]types.Container{c})[0])
		}
		status.Services = append(status.Services, svcStatus)
	}

	status.Status = computeProjectStatus(status.Services)
	return status
}

// computeProjectStatus returns an aggregate status for a compose project.
// Services with restart policy "no" are treated as one-off tasks; exited
// containers for those services do not degrade the aggregate status.
func computeProjectStatus(services []ComposeServiceStatus) string {
	if len(services) == 0 {
		return "completed"
	}

	longRunningReplicas := 0
	longRunningRunning := 0
	oneoffReplicas := 0
	oneoffExited := 0

	for _, svc := range services {
		if svc.Restart == "no" {
			oneoffReplicas += svc.Replicas
			for _, c := range svc.Containers {
				if c.State == "exited" {
					oneoffExited++
				}
			}
			continue
		}

		longRunningReplicas += svc.Replicas
		for _, c := range svc.Containers {
			if c.State == "running" {
				longRunningRunning++
			}
		}
	}

	if longRunningReplicas == 0 {
		if oneoffReplicas == 0 || oneoffExited == oneoffReplicas {
			return "completed"
		}
		return "running"
	}

	if longRunningRunning == longRunningReplicas {
		return "running"
	}
	if longRunningRunning == 0 {
		return "stopped"
	}
	return "partial"
}

// LoadEnvFile reads KEY=VALUE pairs from a .env style file.
// It returns an empty map and no error if the file does not exist.
func LoadEnvFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}

	env := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 {
			switch {
			case val[0] == '"' && val[len(val)-1] == '"':
				val = val[1 : len(val)-1]
			case val[0] == '\'' && val[len(val)-1] == '\'':
				val = val[1 : len(val)-1]
			}
		}
		if key != "" {
			env[key] = val
		}
	}
	return env, nil
}

// composeEnvMap builds an env map from reqEnv, then overlays the process
// environment so that shell variables take precedence (matching docker-compose).
func composeEnvMap(reqEnv map[string]string) map[string]string {
	env := map[string]string{}
	for k, v := range reqEnv {
		env[k] = v
	}
	for _, e := range os.Environ() {
		idx := strings.Index(e, "=")
		if idx >= 0 {
			env[e[:idx]] = e[idx+1:]
		}
	}
	return env
}
