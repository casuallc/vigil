# MQTT 命令

MQTT命令用于与MQTT服务器进行交互，支持发布和订阅消息。

## 命令格式

```
bbx-cli mqtt [command] [flags]
```

## 全局参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--server` | MQTT服务器地址 | 127.0.0.1 |
| `--port` | MQTT服务器端口 | 1883 |
| `--user` | MQTT用户名 |  |
| `--password` | MQTT密码 |  |
| `--client-id` | 客户端ID（不指定时自动生成） | 自动生成 |
| `--clean-start` | Clean session 标志 | true |
| `--persistent` | 启用持久会话（等价于 `--clean-start=false`，断线重连后恢复服务端保存的订阅；必须同时指定固定的 `--client-id`） | false |
| `--keep-alive` | Keepalive时间（秒） | 60 |
| `--timeout` | 连接超时时间（秒） | 30 |

## 命令列表

### publish - 发布消息

向MQTT主题发布消息。

**用法：**
```
bbx-cli mqtt publish [flags]
```

**参数：**
- `-t, --topic string`：主题名称（必填）
- `-m, --message string`：要发布的消息
- `-q, --qos int`：消息QoS级别（0/1/2）
- `-r, --repeat int`：重复发送次数（默认：1）
- `-i, --interval int`：发送间隔（毫秒，默认：1000）
- `-R, --retained`：保留消息标志
- `--print-log`：打印发送日志（默认：true）

**失败检测：**
- 任一条消息发布失败（含 QoS 1/2 未收到回执）时，命令以非零状态退出并报告失败数量；
- MQTT 3.1.1 下服务端因 ACL 拒绝发布时通常直接断开连接，客户端会检测发布期间的连接丢失并判定发布失败，避免「无权限仍显示发送成功」的假象（QoS 0 无回执，该检测基于连接状态，存在约 100ms 的判定宽限期）。

### subscribe - 订阅消息

订阅MQTT主题并接收消息。

**用法：**
```
bbx-cli mqtt subscribe [flags]
```

**参数：**
- `-t, --topic string`：主题名称（必填）
- `-q, --qos int`：订阅QoS级别（0/1/2）
- `-o, --timeout int`：超时时间（秒，0 表示不限时，默认：0）
- `--print-log`：打印接收日志（默认：true）

**失败检测：**
- 服务端返回 SUBACK 0x80（无权限或非法主题过滤器）时，命令立即报错并以非零状态退出，不会继续挂起等待。

## 示例

```bash
# 发布消息到主题
./bbx-cli mqtt publish -t topic1 -m "hello mqtt" -q 1 --server 127.0.0.1 --port 1883

# 订阅主题接收消息
./bbx-cli mqtt subscribe -t topic1 -q 0 --server 127.0.0.1 --port 1883

# 持久会话订阅（断线重连后恢复订阅，离线期间 QoS1/2 消息由服务端暂存）
./bbx-cli mqtt subscribe -t topic1 --client-id my-subscriber --persistent
```
