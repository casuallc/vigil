# HTTP API 接口说明文档

## 1. 概述

本文档描述了 Vigil 系统的 HTTP API 接口，包括接口路径、请求方法、请求参数、响应格式等。

## 2. 接口列表

| 模块 | 接口路径                                                 | 请求方法 | 功能描述 |
|------|------------------------------------------------------|----------|----------|
| 健康检查 | /health                                              | GET | 检查系统健康状态 |
| 进程管理 | /api/processes/scan                                  | GET | 扫描进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}/add     | POST | 添加进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}/start   | POST | 启动进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}/stop    | POST | 停止进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}/restart | POST | 重启进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}         | GET | 获取进程详情 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}         | PUT | 编辑进程 |
| 进程管理 | /api/namespaces/{namespace}/processes/{name}         | DELETE | 删除进程 |
| 进程管理 | /api/namespaces/{namespace}/processes                | GET | 列出进程 |
| 资源监控 | /api/resources/system                                | GET | 获取系统资源信息 |
| 资源监控 | /api/resources/process/{pid}                         | GET | 获取进程资源信息 |
| 配置管理 | /api/config                                          | GET | 获取配置 |
| 配置管理 | /api/config                                          | PUT | 更新配置 |
| 命令执行 | /api/exec                                            | POST | 执行命令 |
| 巡检检查 | /api/inspect                                         | POST | 执行巡检检查 |
| VM 服务器管理 | /api/vms/servers/{name}                              | POST | 添加 VM |
| VM 服务器管理 | /api/vms/servers                                     | GET | 列出 VM |
| VM 服务器管理 | /api/vms/servers/{name}                              | GET | 获取 VM 详情 |
| VM 服务器管理 | /api/vms/servers/{name}                              | PUT | 更新 VM |
| VM 服务器管理 | /api/vms/servers/{name}                              | DELETE | 删除 VM |
| VM 组管理 | /api/vms/groups/{name}                               | POST | 添加 VM 组 |
| VM 组管理 | /api/vms/groups                                      | GET | 列出 VM 组 |
| VM 组管理 | /api/vms/groups/{name}                               | GET | 获取 VM 组详情 |
| VM 组管理 | /api/vms/groups/{name}                               | PUT | 更新 VM 组 |
| VM 组管理 | /api/vms/groups/{name}                               | DELETE | 删除 VM 组 |
| VM SSH | /api/vms/ssh/ws                                      | WebSocket | WebSocket SSH 连接 |
| VM 文件管理 | /api/vms/files/{name}/upload                         | POST | 上传文件到 VM |
| VM 文件管理 | /api/vms/files/{name}/download                       | POST | 从 VM 下载文件 |
| VM 文件管理 | /api/vms/files/{name}/list                           | POST | 列出 VM 中的文件 |
| VM 文件管理 | /api/vms/files/{name}/delete                         | POST | 删除 VM 上的文件 |
| VM 文件管理 | /api/vms/files/{name}/mkdir                          | POST | 在 VM 上新建文件夹 |
| VM 文件管理 | /api/vms/files/{name}/touch                          | POST | 在 VM 上新建文件 |
| VM 文件管理 | /api/vms/files/{name}/rmdir                          | POST | 删除 VM 上的文件夹 |
| 权限管理 | /api/vms/permissions/{name}                          | POST | 添加权限 |
| 权限管理 | /api/vms/permissions/{name}                          | DELETE | 移除权限 |
| 权限管理 | /api/vms/permissions/{name}/check                    | POST | 检查权限 |
| 权限管理 | /api/vms/servers/{name}/permissions                  | GET | 列出权限 |
| VM 命令执行 | /api/vms/servers/{name}/exec                           | POST | 在 VM 上执行命令 |
| VM 连接测试 | /api/vms/servers/{name}/ping                           | GET | 测试 VM 连接 |
| VM SSH 连接管理 | /api/vms/ssh/connections                             | GET | 列出活动的 SSH 连接 |
| VM SSH 连接管理 | /api/vms/ssh/connections                             | DELETE | 关闭所有 SSH 连接 |
| VM SSH 连接管理 | /api/vms/ssh/connections/{id}                        | DELETE | 关闭特定 SSH 连接 |
| 文件管理 | /api/files/upload                                    | POST | 上传文件 |
| 文件管理 | /api/files/download                                  | POST | 下载文件 |
| 文件管理 | /api/files/list                                      | POST | 列出文件 |
| 文件管理 | /api/files/delete                                    | POST | 删除文件 |
| 文件管理 | /api/files/copy                                      | POST | 复制文件 |
| 文件管理 | /api/files/move                                      | POST | 移动文件 |
| 文件管理 | /api/files/fetch                                     | POST | 根据元数据（URL）下载文件 |
| 用户管理 | /api/users/register                                | POST | 注册用户 |
| 用户管理 | /api/users/login                                   | POST | 用户登录 |
| 用户管理 | /api/users                                         | GET | 列出用户 |
| 用户管理 | /api/users/{username}                              | GET | 获取用户详情 |
| 用户管理 | /api/users/{username}                              | PUT | 更新用户 |
| 用户管理 | /api/users/{username}                              | DELETE | 删除用户 |
| 用户管理 | /api/users/{username}/configs                      | GET | 获取用户配置 |
| 用户管理 | /api/users/{username}/configs                      | PUT | 更新用户配置 |

## 3. 详细接口说明

### 3.1 健康检查

#### GET /health

**功能描述**：检查系统健康状态

**请求参数**：无

**响应格式**：
```json
{
  "status": "ok"
}
```

### 3.2 进程管理

#### GET /api/processes/scan

**功能描述**：扫描进程

**请求参数**：
- `query`：扫描查询条件

**响应格式**：
```json
[
  {
    "metadata": {
      "name": "process-name",
      "namespace": "default",
      "description": "Process description"
    },
    "command": "command",
    "args": ["arg1", "arg2"],
    "env": {"key": "value"},
    "working_dir": "/path/to/dir",
    "restart": true,
    "user": "username"
  }
]
```

#### POST /api/namespaces/{namespace}/processes/{name}/add

**功能描述**：添加进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）
- 请求体：进程配置

**请求体示例**：
```json
{
  "metadata": {
    "name": "process-name",
    "namespace": "default",
    "description": "Process description"
  },
  "command": "command",
  "args": ["arg1", "arg2"],
  "env": {"key": "value"},
  "working_dir": "/path/to/dir",
  "restart": true,
  "user": "username"
}
```

**响应格式**：
- 成功：201 Created
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/namespaces/{namespace}/processes/{name}/start

**功能描述**：启动进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）

**响应格式**：
- 成功：200 OK
- 失败：404 Not Found 或 500 Internal Server Error

#### POST /api/namespaces/{namespace}/processes/{name}/stop

**功能描述**：停止进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）

**响应格式**：
- 成功：200 OK
- 失败：404 Not Found 或 500 Internal Server Error

#### POST /api/namespaces/{namespace}/processes/{name}/restart

**功能描述**：重启进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）

**响应格式**：
- 成功：200 OK
- 失败：404 Not Found 或 500 Internal Server Error

#### GET /api/namespaces/{namespace}/processes/{name}

**功能描述**：获取进程详情

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）

**响应格式**：
```json
{
  "metadata": {
    "name": "process-name",
    "namespace": "default",
    "description": "Process description"
  },
  "command": "command",
  "args": ["arg1", "arg2"],
  "env": {"key": "value"},
  "working_dir": "/path/to/dir",
  "restart": true,
  "user": "username"
}
```

#### PUT /api/namespaces/{namespace}/processes/{name}

**功能描述**：编辑进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）
- 请求体：进程配置

**请求体示例**：同添加进程

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 404 Not Found 或 500 Internal Server Error

#### DELETE /api/namespaces/{namespace}/processes/{name}

**功能描述**：删除进程

**请求参数**：
- `namespace`：命名空间（路径参数）
- `name`：进程名称（路径参数）

**响应格式**：
- 成功：200 OK
- 失败：404 Not Found 或 500 Internal Server Error

#### GET /api/namespaces/{namespace}/processes

**功能描述**：列出进程

**请求参数**：
- `namespace`：命名空间（路径参数）

**响应格式**：
```json
[
  {
    "metadata": {
      "name": "process-name",
      "namespace": "default",
      "description": "Process description"
    },
    "command": "command",
    "args": ["arg1", "arg2"],
    "env": {"key": "value"},
    "working_dir": "/path/to/dir",
    "restart": true,
    "user": "username"
  }
]
```

### 3.3 资源监控

#### GET /api/resources/system

**功能描述**：获取系统资源信息

**请求参数**：无

**响应格式**：
```json
{
  "cpu_usage": 10.5,
  "memory_usage": 50.2,
  "disk_usage": 75.8,
  "network_stats": {
    "rx_bytes": 1024,
    "tx_bytes": 2048
  }
}
```

#### GET /api/resources/process/{pid}

**功能描述**：获取进程资源信息

**请求参数**：
- `pid`：进程 ID（路径参数）

**响应格式**：
```json
{
  "pid": 1234,
  "cpu_usage": 5.2,
  "memory_usage": 20.5,
  "disk_usage": 10.1,
  "network_stats": {
    "rx_bytes": 512,
    "tx_bytes": 1024
  }
}
```

### 3.4 配置管理

#### GET /api/config

**功能描述**：获取配置

**请求参数**：无

**响应格式**：
```json
{
  "addr": ":8080",
  "auth": {
    "enabled": true,
    "username": "username",
    "password": "password"
  },
  "log": {
    "level": "info"
  },
  "monitor": {
    "rate": 60
  },
  "process": {
    "pid_file": "/path/to/pid/file"
  },
  "security": {
    "encryption_key": "encryption-key"
  },
  "https": {
    "enabled": false,
    "cert_path": "",
    "key_path": ""
  }
}
```

#### PUT /api/config

**功能描述**：更新配置

**请求参数**：
- 请求体：配置信息

**请求体示例**：同获取配置

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 500 Internal Server Error

### 3.5 命令执行

#### POST /api/exec

**功能描述**：执行命令

**请求参数**：
- 请求体：
  - `command`：命令内容
  - `env`：环境变量数组

**请求体示例**：
```json
{
  "command": "ls -la",
  "env": ["key=value"]
}
```

**响应格式**：
```json
"command output"
```

### 3.6 巡检检查

#### POST /api/inspect

**功能描述**：执行巡检检查

**请求参数**：
- 请求体：巡检请求

**请求体示例**：
```json
{
  "type": "type",
  "target": "target",
  "parameters": {
    "key": "value"
  }
}
```

**响应格式**：
```json
{
  "type": "type",
  "target": "target",
  "status": "success",
  "result": {
    "key": "value"
  },
  "errors": ["error message"]
}
```

### 3.7 VM 服务器管理

#### POST /api/vms/servers/{name}

**功能描述**：添加 VM

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：VM 信息（不包含 name 字段）

**请求体示例**：
```json
{
  "ip": "192.168.1.1",
  "port": 22,
  "username": "username",
  "password": "password",
  "key_path": "/path/to/key"
}
```

**响应格式**：
```json
{
  "message": "VM added successfully"
}
```

#### GET /api/vms/servers

**功能描述**：列出 VM

**请求参数**：无

**响应格式**：
```json
[
  {
    "name": "vm-name",
    "ip": "192.168.1.1",
    "port": 22,
    "username": "username",
    "key_path": "/path/to/key"
  }
]
```

#### GET /api/vms/servers/{name}

**功能描述**：获取 VM 详情

**请求参数**：
- `name`：VM 名称（路径参数）

**响应格式**：
```json
{
  "name": "vm-name",
  "ip": "192.168.1.1",
  "port": 22,
  "username": "username",
  "key_path": "/path/to/key"
}
```

#### PUT /api/vms/servers/{name}

**功能描述**：更新 VM

**请求参数**：
- `name`：VM 名称（路径参数）
- 请求体：VM 信息，`password` 与 `key_path` 至少提供一个，空字符串表示该字段不变

**请求体示例**：
```json
{
  "password": "new-password",
  "key_path": "/path/to/new/key"
}
```

**响应格式**：
```json
{
  "message": "VM updated successfully"
}
```

**说明**：变更立即写入 SQLite（`password` / `key_path` 加密存储），重启 bbx-server 后依然生效；仅修改 `password` 时 `key_path` 保持原值，反之亦然。

#### DELETE /api/vms/servers/{name}

**功能描述**：删除 VM

**请求参数**：
- `name`：VM 名称（路径参数）

**响应格式**：
```json
{
  "message": "VM deleted successfully"
}
```

### 3.8 VM 组管理

#### POST /api/vms/groups/{name}

**功能描述**：添加 VM 组

**请求参数**：
- 路径参数：
  - `name`：组名称
- 请求体：组信息（不包含 name 字段）

**请求体示例**：
```json
{
  "description": "Group description",
  "vms": ["vm1", "vm2"]
}
```

**响应格式**：
```json
{
  "message": "Group added successfully"
}
```

#### GET /api/vms/groups

**功能描述**：列出 VM 组

**请求参数**：无

**响应格式**：
```json
[
  {
    "name": "group-name",
    "description": "Group description",
    "vms": ["vm1", "vm2"]
  }
]
```

#### GET /api/vms/groups/{name}

**功能描述**：获取 VM 组详情

**请求参数**：
- `name`：组名称（路径参数）

**响应格式**：
```json
{
  "name": "group-name",
  "description": "Group description",
  "vms": ["vm1", "vm2"]
}
```

#### PUT /api/vms/groups/{name}

**功能描述**：更新 VM 组

**请求参数**：
- `name`：组名称（路径参数）
- 请求体：组信息

**请求体示例**：
```json
{
  "description": "New group description",
  "vms": ["vm1", "vm2", "vm3"]
}
```

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 404 Not Found 或 500 Internal Server Error

#### DELETE /api/vms/groups/{name}

**功能描述**：删除 VM 组

**请求参数**：
- `name`：组名称（路径参数）

**响应格式**：
- 成功：200 OK
- 失败：404 Not Found 或 500 Internal Server Error

### 3.9 VM SSH

#### WebSocket /api/vms/ssh/ws

**功能描述**：WebSocket SSH 连接

**请求参数**：
- 查询参数：
  - `vm_name`：VM 名称
  - `username` / `password`：认证凭据（浏览器 WebSocket 握手无法携带 `Authorization` 头，故支持放在查询参数里，详见 [5.3 WebSocket 认证](#53-websocket-认证)）

**响应格式**：WebSocket 连接，双向通信

**使用说明**：
1. 客户端通过 WebSocket 协议连接到此端点
2. 连接时需要提供 `vm_name` 查询参数指定要连接的 VM
3. 连接建立后，客户端可以发送 SSH 命令，服务端返回命令执行结果
4. 支持窗口大小调整，客户端可以发送 `resize:{"cols":120,"rows":40}` 格式的消息调整终端大小
5. 认证失败时握手返回 401 并附带 `WWW-Authenticate` 挑战

**密码过期时的终端内改密**：
1. 若目标服务器账号密码已过期（SSH 返回 `password change required`），服务端会先完成 WebSocket 升级，然后在终端内提示「目标服务器要求修改登录密码，请设置新密码（输入不会回显）。」，并要求用户依次输入 `New password: ` 与 `Confirm new password: `（两次需一致且非空，最多重试 3 次，输入过程不回显）
2. 该流程依赖目标服务器启用 keyboard-interactive / PAM（`KbdInteractiveAuthentication yes`、`UsePAM yes`），服务端通过键盘交互式认证自动应答 PAM 的改密提示完成改密
3. 改密成功后，服务端自动通过加密存储更新该 VM 的凭据（等价于调用 `PUT /api/vms/servers/{name}`），随后继续使用该连接创建 PTY 并进入 shell，无需重连
4. 若目标服务器不支持键盘交互式改密、旧密码不正确或改密失败，服务端会通过 WebSocket BinaryMessage 输出可读错误与处理指引后关闭连接；此时可先在服务器上手动改密，再通过 `PUT /api/vms/servers/{name}` 更新凭据后重新连接

**示例**：
```
ws://host:57575/api/vms/ssh/ws?vm_name=web-1&username=admin&password=secret
```

### 3.10 VM SSH 连接管理

#### GET /api/vms/ssh/connections

**功能描述**：列出活动的 SSH 连接

**请求参数**：
- 查询参数：
  - `vm_name`：（可选）过滤特定 VM 的连接
  - `user_name`：（可选）过滤特定用户的连接
  - `client_ip`：（可选）过滤来自特定 IP 的连接

**响应格式**：
```json
[
  {
    "id": "connection-id",
    "vm_name": "vm-name",
    "client_ip": "192.168.1.100",
    "username": "authenticated-user",
    "connected_at": "2023-01-01T12:00:00Z",
    "duration": "5m23s"
  }
]
```

#### DELETE /api/vms/ssh/connections

**功能描述**：关闭所有 SSH 连接

**请求参数**：无

**响应格式**：
```json
{
  "message": "All SSH connections closed successfully",
  "count": 3
}
```

#### DELETE /api/vms/ssh/connections/{id}

**功能描述**：关闭特定 SSH 连接

**请求参数**：
- `id`：连接 ID（路径参数）

**响应格式**：
```json
{
  "message": "SSH connection closed successfully"
}
```

### 3.11 VM 文件管理

#### POST /api/vms/files/{name}/upload

**功能描述**：上传文件到 VM

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 表单数据：
  - `file`：文件内容
  - `target_path`：目标路径

**响应格式**：
```json
{
  "message": "File uploaded successfully"
}
```

#### POST /api/vms/files/{name}/download

**功能描述**：从 VM 下载文件

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `source_path`：源路径

**请求体示例**：
```json
{
  "source_path": "/path/to/file"
}
```

**响应格式**：
- 成功：文件内容
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/vms/files/{name}/list

**功能描述**：列出 VM 中的文件

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `path`：路径
  - `max_depth`：最大深度

**请求体示例**：
```json
{
  "path": "/path/to/dir",
  "max_depth": 1
}
```

**响应格式**：
```json
[
  {
    "name": "file-name",
    "path": "/path/to/file",
    "size": 1024,
    "is_dir": false,
    "mode": "-rw-r--r--",
    "mod_time": "2023-01-01T00:00:00Z",
    "depth": 1
  }
]
```

#### POST /api/vms/files/{name}/delete

**功能描述**：删除 VM 上的文件

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `path`：文件路径

**请求体示例**：
```json
{
  "path": "/tmp/old.log"
}
```

**响应格式**：
```json
{
  "message": "File deleted successfully"
}
```

#### POST /api/vms/files/{name}/mkdir

**功能描述**：在 VM 上新建文件夹

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `path`：目录路径
  - `parents`：是否创建父目录（可选，默认 false）

**请求体示例**：
```json
{
  "path": "/home/app/logs",
  "parents": true
}
```

**响应格式**：
```json
{
  "message": "Directory created successfully"
}
```

#### POST /api/vms/files/{name}/touch

**功能描述**：在 VM 上新建文件

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `path`：文件路径

**请求体示例**：
```json
{
  "path": "/tmp/newfile.txt"
}
```

**响应格式**：
```json
{
  "message": "File created successfully"
}
```

#### POST /api/vms/files/{name}/rmdir

**功能描述**：删除 VM 上的文件夹

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `path`：目录路径
  - `recursive`：是否递归删除（可选，默认 false）

**请求体示例**：
```json
{
  "path": "/var/log/nginx",
  "recursive": true
}
```

**响应格式**：
```json
{
  "message": "Directory deleted successfully"
}
```

### 3.11 权限管理

#### POST /api/vms/permissions/{name}

**功能描述**：添加权限

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：权限信息

**请求体示例**：
```json
{
  "username": "username",
  "permissions": ["read", "write"]
}
```

**响应格式**：
```json
{
  "message": "Permission added successfully"
}
```

#### DELETE /api/vms/permissions/{name}

**功能描述**：移除权限

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：权限信息

**请求体示例**：
```json
{
  "username": "username",
  "permissions": ["read", "write"]
}
```

**响应格式**：
```json
{
  "message": "Permission removed successfully"
}
```

#### POST /api/vms/permissions/{name}/check

**功能描述**：检查权限

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `username`：用户名
  - `permission`：权限

**请求体示例**：
```json
{
  "username": "username",
  "permission": "read"
}
```

**响应格式**：
```json
{
  "has_permission": true
}
```

#### GET /api/vms/servers/{name}/permissions

**功能描述**：列出权限

**请求参数**：
- 路径参数：
  - `name`：VM 名称

**响应格式**：
```json
[
  {
    "vm_name": "vm-name",
    "username": "username",
    "permissions": ["read", "write"]
  }
]
```

### 3.12 VM 命令执行

#### POST /api/vms/servers/{name}/exec

**功能描述**：在虚拟机上执行远程命令

**请求参数**：
- 路径参数：
  - `name`：VM 名称
- 请求体：
  - `command`：要执行的命令
  - `timeout`：超时时间（秒，可选，默认 30）

**请求体示例**：
```json
{
  "command": "uptime",
  "timeout": 30
}
```

**响应格式**：
```json
{
  "vm": "vm-name",
  "command": "uptime",
  "output": " 10:30:45 up 1 day,  2:15,  1 user,  load average: 0.05, 0.10, 0.05",
  "status": "success"
}
```

**错误响应**：
```json
{
  "error": "Failed to connect to VM"
}
```

### 3.13 VM 连接测试

#### GET /api/vms/servers/{name}/ping

**功能描述**：测试虚拟机 SSH 端口的连接性

**请求参数**：
- 路径参数：
  - `name`：VM 名称

**响应格式**：
```json
{
  "vm": "vm-name",
  "ip": "192.168.1.100",
  "port": 22,
  "success": true,
  "status": "OK",
  "latency_ms": 2.45
}
```

**成功响应示例**：
```json
{
  "vm": "vm1",
  "ip": "192.168.1.100",
  "port": 22,
  "success": true,
  "status": "OK",
  "latency_ms": 2.45
}
```

**失败响应示例**：
```json
{
  "vm": "vm2",
  "ip": "192.168.1.101",
  "port": 22,
  "success": false,
  "status": "TIMEOUT",
  "latency_ms": null,
  "message": "connection timeout"
}
```

### 3.14 文件管理

#### POST /api/files/upload

**功能描述**：上传文件

**请求参数**：
- 表单数据：
  - `file`：文件内容
  - `target_path`：目标路径

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/files/download

**功能描述**：下载文件

**请求参数**：
- 请求体：
  - `source_path`：源路径

**请求体示例**：
```json
{
  "source_path": "/path/to/file"
}
```

**响应格式**：
- 成功：文件内容
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/files/list

**功能描述**：列出文件

**请求参数**：
- 请求体：
  - `path`：路径
  - `max_depth`：最大深度

**请求体示例**：
```json
{
  "path": "/path/to/dir",
  "max_depth": 1
}
```

**响应格式**：
```json
[
  {
    "name": "file-name",
    "path": "/path/to/file",
    "size": 1024,
    "is_dir": false,
    "mode": "-rw-r--r--",
    "mod_time": "2023-01-01T00:00:00Z",
    "depth": 1
  }
]
```

#### POST /api/files/delete

**功能描述**：删除文件

**请求参数**：
- 请求体：
  - `path`：路径

**请求体示例**：
```json
{
  "path": "/path/to/file"
}
```

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/files/copy

**功能描述**：复制文件

**请求参数**：
- 请求体：
  - `source_path`：源路径
  - `target_path`：目标路径

**请求体示例**：
```json
{
  "source_path": "/path/to/source",
  "target_path": "/path/to/target"
}
```

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/files/move

**功能描述**：移动文件

**请求参数**：
- 请求体：
  - `source_path`：源路径
  - `target_path`：目标路径

**请求体示例**：
```json
{
  "source_path": "/path/to/source",
  "target_path": "/path/to/target"
}
```

**响应格式**：
- 成功：200 OK
- 失败：400 Bad Request 或 500 Internal Server Error

#### POST /api/files/fetch

**功能描述**：根据元数据从远程 URL 下载文件到服务器本地，支持一次下载多个文件

**请求参数**：
- 请求体：
  - `files`：文件元数据数组（必填，非空），每个元素包含：
    - `url`：下载地址（必填，仅支持 http/https）
    - `dir`：目标目录（可选，默认服务端工作目录，不存在时自动创建）
    - `name`：保存的文件名（可选，默认取 URL 路径的最后一段）
    - `mode`：文件权限，八进制字符串，如 `"0755"`（可选）
    - `owner`：文件所属用户，格式 `"user"` 或 `"user:group"`（可选，仅 Unix 有效）
    - `md5` / `sha1` / `sha256`：校验码（可选，提供则下载后校验，不匹配则失败且不留残文件）
    - `auth`：下载认证配置（可选），目前仅支持 `{"type": "basic", "username": "...", "password": "..."}`，预留其他认证类型扩展
    - `headers`：额外的下载请求头（可选，键值对）

**请求体示例**：
```json
{
  "files": [
    {
      "url": "https://example.com/app.tar.gz",
      "dir": "/opt/apps",
      "name": "app.tar.gz",
      "mode": "0755",
      "owner": "root:root",
      "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    },
    {
      "url": "https://example.com/config.yaml",
      "dir": "/opt/apps/conf",
      "auth": {"type": "basic", "username": "admin", "password": "secret"}
    }
  ]
}
```

**响应格式**：
- 成功：200 OK（逐个文件返回结果，单个失败不影响其他文件）
```json
{
  "results": [
    {
      "url": "https://example.com/app.tar.gz",
      "path": "/opt/apps/app.tar.gz",
      "size": 1024,
      "md5": "...",
      "sha1": "...",
      "sha256": "...",
      "success": true
    },
    {
      "url": "https://example.com/config.yaml",
      "success": false,
      "error": "unexpected status code: 404"
    }
  ]
}
```
- 失败：400 Bad Request（请求体非法或 `files` 为空）

**说明**：
- 下载为同步执行，跟随客户端连接上下文取消；大文件下载期间请保持连接
- 文件先下载到目标目录的临时文件，校验通过后再重命名为目标文件，失败不会留下残缺文件
- 响应中的 `md5` / `sha1` / `sha256` 为服务端实际计算的校验码，可用于事后核对

### 3.15 用户管理

#### POST /api/users/register

**功能描述**：注册新用户

**请求参数**：
- 请求体：
  - `username`：用户名（必填）
  - `password`：密码（必填）
  - `email`：邮箱（可选）
  - `role`：角色（可选，默认：user）
  - `nickname`：昵称（可选）
  - `avatar`：头像 URL（可选）
  - `region`：地区（可选）

**请求体示例**：
```json
{
  "username": "newuser",
  "password": "securepassword",
  "email": "newuser@example.com",
  "nickname": "张三",
  "avatar": "https://example.com/avatars/user.jpg",
  "region": "北京"
}
```

**响应格式**：
```json
{
  "message": "User registered successfully",
  "user": {
    "id": "usr_1234567890",
    "username": "newuser",
    "email": "newuser@example.com",
    "role": "user",
    "nickname": "张三",
    "avatar": "https://example.com/avatars/user.jpg",
    "region": "北京",
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

**错误响应**：
```json
{
  "error": "Username already exists"
}
```

#### GET /api/users

**功能描述**：列出所有用户

**请求参数**：无

**响应格式**：
```json
[
  {
    "id": "usr_1234567890",
    "username": "user1",
    "email": "user1@example.com",
    "role": "user",
    "nickname": "张三",
    "avatar": "https://example.com/avatars/user1.jpg",
    "region": "北京",
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  },
  {
    "id": "usr_1234567891",
    "username": "user2",
    "email": "user2@example.com",
    "role": "admin",
    "nickname": "李四",
    "avatar": "https://example.com/avatars/user2.jpg",
    "region": "上海",
    "created_at": "2023-01-02T00:00:00Z",
    "updated_at": "2023-01-02T00:00:00Z"
  }
]
```

#### GET /api/users/{username}

**功能描述**：获取用户详情

**请求参数**：
- `username`：用户名（路径参数）

**响应格式**：
```json
{
  "id": "usr_1234567890",
  "username": "username",
  "email": "user@example.com",
  "role": "user",
  "nickname": "张三",
  "avatar": "https://example.com/avatars/user.jpg",
  "region": "北京",
  "created_at": "2023-01-01T00:00:00Z",
  "updated_at": "2023-01-01T00:00:00Z"
}
```

#### PUT /api/users/{username}

**功能描述**：更新用户信息

**请求参数**：
- `username`：用户名（路径参数）
- 请求体：
  - `email`：邮箱（可选）
  - `password`：密码（可选）
  - `nickname`：昵称（可选）
  - `avatar`：头像 URL（可选）
  - `region`：地区（可选）

**请求体示例**：
```json
{
  "email": "updated@example.com",
  "nickname": "新昵称",
  "avatar": "https://example.com/avatars/new.jpg",
  "region": "深圳"
}
```

**响应格式**：
```json
{
  "message": "User updated successfully",
  "username": "username"
}
```

#### DELETE /api/users/{username}

**功能描述**：删除用户

**请求参数**：
- `username`：用户名（路径参数）

**响应格式**：
```json
{
  "message": "User deleted successfully",
  "username": "username"
}
```

#### GET /api/users/{username}/configs

**功能描述**：获取用户配置信息

**请求参数**：
- `username`：用户名（路径参数）

**响应格式**：
```json
{
  "configs": "{\"theme\":\"dark\",\"language\":\"zh-CN\",\"notifications\":true}"
}
```

#### PUT /api/users/{username}/configs

**功能描述**：更新用户配置信息

**请求参数**：
- `username`：用户名（路径参数）
- 请求体：
  - `configs`：配置信息（JSON 字符串，可以存储大型配置）

**请求体示例**：
```json
{
  "configs": "{\"theme\":\"dark\",\"language\":\"zh-CN\",\"notifications\":true,\"customSettings\":{\"fontSize\":14,\"sidebar\":\"collapsed\"}}"
}
```

**响应格式**：
```json
{
  "message": "User configs updated successfully"
}
```

**注意事项**：
- `configs` 字段支持存储大型 JSON 字符串（最大可达 1MB 以上）
- 建议将配置存储为 JSON 格式的字符串
- 配置内容应根据业务需求自行解析和处理

## 3.16 数据库配置

Vigil 使用 SQLite 数据库存储用户信息，配置文件位于 `conf/config.yaml`。

### 数据库配置项

```yaml
database:
  driver: sqlite      # 数据库驱动，目前支持 sqlite
  path: ./conf/users.db  # 数据库文件路径
```

### 数据库表结构

用户表 `users` 结构如下：

| 字段名 | 类型 | 描述 |
|--------|------|------|
| id | TEXT | 用户唯一标识 |
| username | TEXT | 用户名（唯一） |
| password | TEXT | 密码（bcrypt 加密） |
| email | TEXT | 邮箱地址 |
| role | TEXT | 角色（admin/user） |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |
| last_login_at | DATETIME | 最后登录时间 |
| last_login_ip | TEXT | 最后登录 IP |
| login_count | INTEGER | 登录次数 |
| avatar | TEXT | 头像 URL |
| nickname | TEXT | 昵称 |
| region | TEXT | 地区 |
| configs | TEXT | 用户配置（JSON 字符串） |

### 数据迁移

如果之前使用 JSON 文件存储用户数据（`conf/users.json`），系统会在启动时自动迁移到 SQLite 数据库。

**自动列迁移**：当数据库表结构更新时（如新增 avatar、nickname、region、configs 字段），系统会在启动时自动检测并执行 ALTER TABLE 语句添加新列，无需手动迁移。现有数据不会受到影响。

## 4. 错误处理

API 使用标准 HTTP 状态码来表示错误：

| 状态码 | 描述 |
|--------|------|
| 400 Bad Request | 请求参数错误 |
| 401 Unauthorized | 认证失败 |
| 404 Not Found | 资源未找到 |
| 409 Conflict | 资源冲突（如用户已存在） |
| 500 Internal Server Error | 服务器内部错误 |

错误响应格式：
```json
{
  "error": "Error message"
}
```

## 5. 认证

API 支持两种认证方式：

### 5.1 Basic Auth（配置文件中预设的超级管理员）

需要在请求头中添加 Authorization 字段：

```
Authorization: Basic base64(username:password)
```

### 5.2 数据库用户认证

通过 `/api/users/login` 接口获取用户信息，随后可使用 Basic Auth 访问需要认证的接口。

**登录示例**：

```bash
curl -X POST -H "Content-Type: application/json" -d '{"username":"admin","password":"admin123"}' http://localhost:57575/api/users/login
```

**响应示例**：

```json
{
  "message": "Login successful",
  "user": {
    "id": "usr_1773976593",
    "username": "admin",
    "email": "admin@example.com",
    "role": "admin",
    "created_at": "2026-03-20T11:16:33.071675+08:00",
    "updated_at": "2026-03-20T11:16:33.071675+08:00"
  }
}
```

### 5.3 WebSocket 认证

浏览器的 WebSocket 握手无法携带 `Authorization` 头，因此 WebSocket 端点（如
`/api/vms/ssh/ws`）额外支持把凭据放在 URL 查询参数里：

```
ws://host:57575/api/vms/ssh/ws?vm_name=web-1&username=admin&password=secret
```

- 凭据校验规则与 Basic Auth 完全一致（超管或用户库用户）
- `Authorization` 头优先；头里携带的是过期凭据时（例如浏览器缓存的旧密码），会回退到查询参数校验
- 仅对 WebSocket 升级请求生效，普通 API 请求不校验查询参数
- 审计日志中的 `password`/`passwd`/`pwd` 参数会被脱敏为 `***`

## 6. 版本控制

当前 API 版本为 v1，所有接口路径均以 `/api/` 开头。

## 7. 速率限制

API 目前没有速率限制，但建议客户端合理控制请求频率。

## 8. 最佳实践

1. 使用 HTTPS 协议访问 API（如果启用）
2. 合理设置超时时间
3. 处理错误响应
4. 不要在请求中包含敏感信息
5. 定期更新 API 客户端

## 9. 示例客户端

### 9.1 cURL 示例

**获取系统健康状态**：
```bash
curl -X GET http://localhost:8080/health
```

**列出进程**：
```bash
curl -X GET http://localhost:8080/api/namespaces/default/processes
```

**添加进程**：
```bash
curl -X POST -H "Content-Type: application/json" -d '{"metadata":{"name":"test-process","namespace":"default"},"command":"sleep","args":["10"]}' http://localhost:8080/api/namespaces/default/processes/test-process/add
```

### 9.2 Python 示例

```python
import requests

# 获取系统健康状态
response = requests.get("http://localhost:8080/health")
print(response.json())

# 列出进程
response = requests.get("http://localhost:8080/api/namespaces/default/processes")
print(response.json())
```

### 9.3 Go 示例

```go
package main

import (
  "encoding/json"
  "fmt"
  "net/http"
)

func main() {
  // 获取系统健康状态
  resp, err := http.Get("http://localhost:8080/health")
  if err != nil {
    panic(err)
  }
  defer resp.Body.Close()

  var result map[string]interface{}
  json.NewDecoder(resp.Body).Decode(&result)
  fmt.Println(result)
}
```

## 10. 变更日志

### v1.1.0

- 新增用户登录接口 `/api/users/login`
- 用户数据迁移到 SQLite 数据库
- 支持启动时自动从 JSON 文件迁移用户数据

### v1.0.0

- 初始版本
- 支持进程管理、资源监控、配置管理等功能
- 支持 VM 管理、文件管理、权限管理等功能
- 支持 WebSocket SSH 连接

## 11. 联系我们

如果您在使用 API 过程中遇到问题，请联系我们：

- 电子邮件：support@example.com
- 文档：https://example.com/docs
- GitHub：https://github.com/example/vigil
