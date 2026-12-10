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

package audit

import (
	"time"
)

// ActionType 审计操作类型
type ActionType string

// 审计操作类型常量
const (
	ActionLogin            ActionType = "login"
	ActionLogout           ActionType = "logout"
	ActionVMAdd            ActionType = "vm_add"
	ActionVMDelete         ActionType = "vm_delete"
	ActionVMUpdate         ActionType = "vm_update"
	ActionVMGet            ActionType = "vm_get"
	ActionVMList           ActionType = "vm_list"
	ActionVMSSH            ActionType = "vm_ssh"
	ActionFileUpload       ActionType = "file_upload"
	ActionFileDownload     ActionType = "file_download"
	ActionFileList         ActionType = "file_list"
	ActionFileDelete       ActionType = "file_delete"
	ActionFileMkdir        ActionType = "file_mkdir"
	ActionFileTouch        ActionType = "file_touch"
	ActionFileRmdir        ActionType = "file_rmdir"
	ActionGroupAdd         ActionType = "group_add"
	ActionGroupDelete      ActionType = "group_delete"
	ActionGroupUpdate      ActionType = "group_update"
	ActionGroupGet         ActionType = "group_get"
	ActionGroupList        ActionType = "group_list"
	ActionPermissionAdd    ActionType = "permission_add"
	ActionPermissionRemove ActionType = "permission_remove"
	ActionPermissionList   ActionType = "permission_list"
	ActionProcessManage    ActionType = "process_manage"
	ActionResourceMonitor  ActionType = "resource_monitor"
	ActionConfigManage     ActionType = "config_manage"
	ActionCommandExecute   ActionType = "command_exec"
	ActionNetworkProbe     ActionType = "network_probe"

	ActionProxyCreate        ActionType = "proxy_create"
	ActionProxyUpdate        ActionType = "proxy_update"
	ActionProxyDelete        ActionType = "proxy_delete"
	ActionProxyStart         ActionType = "proxy_start"
	ActionProxyStop          ActionType = "proxy_stop"
	ActionProxyList          ActionType = "proxy_list"
	ActionProxyGet           ActionType = "proxy_get"
	ActionProxyDenied        ActionType = "proxy_denied"         // whitelist rejection (listen + tunnel)
	ActionProxyTunnelSession ActionType = "proxy_tunnel_session" // tunnel session summary

	ActionDockerContainerList    ActionType = "docker_container_list"
	ActionDockerContainerInspect ActionType = "docker_container_inspect"
	ActionDockerContainerStart   ActionType = "docker_container_start"
	ActionDockerContainerStop    ActionType = "docker_container_stop"
	ActionDockerContainerRestart ActionType = "docker_container_restart"
	ActionDockerContainerPause   ActionType = "docker_container_pause"
	ActionDockerContainerUnpause ActionType = "docker_container_unpause"
	ActionDockerContainerRemove  ActionType = "docker_container_remove"
	ActionDockerContainerCreate  ActionType = "docker_container_create"
	ActionDockerContainerExec    ActionType = "docker_container_exec"
	ActionDockerContainerLogs    ActionType = "docker_container_logs"
	ActionDockerContainerStats   ActionType = "docker_container_stats"
	ActionDockerContainerPing    ActionType = "docker_container_ping"

	ActionDockerComposeDeploy  ActionType = "docker_compose_deploy"
	ActionDockerComposeGet     ActionType = "docker_compose_get"
	ActionDockerComposeRemove  ActionType = "docker_compose_remove"
	ActionDockerComposeStart   ActionType = "docker_compose_start"
	ActionDockerComposeStop    ActionType = "docker_compose_stop"
	ActionDockerComposeRestart ActionType = "docker_compose_restart"
	ActionDockerComposeUp      ActionType = "docker_compose_up"
	ActionDockerComposeDown    ActionType = "docker_compose_down"

	ActionDockerImageLoad       ActionType = "docker_image_load"
	ActionDockerImageLoadList   ActionType = "docker_image_load_list"
	ActionDockerImageLoadStatus ActionType = "docker_image_load_status"
	ActionDockerImageLoadDelete ActionType = "docker_image_load_delete"

	ActionDockerImageList    ActionType = "docker_image_list"
	ActionDockerImageInspect ActionType = "docker_image_inspect"
	ActionDockerImagePull    ActionType = "docker_image_pull"
	ActionDockerImageRemove  ActionType = "docker_image_remove"
	ActionDockerImageTag     ActionType = "docker_image_tag"
	ActionDockerImageHistory ActionType = "docker_image_history"

	ActionDockerRegistryCatalogList    ActionType = "docker_registry_catalog_list"
	ActionDockerRegistryTagsList       ActionType = "docker_registry_tags_list"
	ActionDockerRegistryManifestGet    ActionType = "docker_registry_manifest_get"
	ActionDockerRegistryManifestPut    ActionType = "docker_registry_manifest_put"
	ActionDockerRegistryManifestDelete ActionType = "docker_registry_manifest_delete"
	ActionDockerRegistryBlobGet        ActionType = "docker_registry_blob_get"
	ActionDockerRegistryBlobPut        ActionType = "docker_registry_blob_put"
	ActionDockerRegistryBlobDelete     ActionType = "docker_registry_blob_delete"
	ActionDockerRegistryUploadInit     ActionType = "docker_registry_upload_init"
	ActionDockerRegistryUploadChunk    ActionType = "docker_registry_upload_chunk"
	ActionDockerRegistryUploadComplete ActionType = "docker_registry_upload_complete"
)

// StatusType 审计操作状态
type StatusType string

// 审计操作状态常量
const (
	StatusSuccess StatusType = "success"
	StatusFailed  StatusType = "failed"
)

// LogEntry 审计日志条目
type LogEntry struct {
	ID        string      `json:"id"`
	Timestamp time.Time   `json:"timestamp"`
	User      string      `json:"user"`
	IP        string      `json:"ip"`
	Action    ActionType  `json:"action"`
	Resource  string      `json:"resource"`
	Status    StatusType  `json:"status"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
}

// NewLogEntry 创建新的审计日志条目
func NewLogEntry(user, ip string, action ActionType, resource string, status StatusType, message string, details interface{}) *LogEntry {
	return &LogEntry{
		ID:        generateID(),
		Timestamp: time.Now(),
		User:      user,
		IP:        ip,
		Action:    action,
		Resource:  resource,
		Status:    status,
		Message:   message,
		Details:   details,
	}
}
