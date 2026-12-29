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
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/casuallc/vigil/vm"
	"github.com/gorilla/websocket"
)

const (
	defaultPasswordMaxLen = 128
	maxPasswordPromptTry  = 3
)

// readWSPassword 通过 WebSocket 终端提示并读取一行密码输入。
// 输入不会回显；忽略 CLI 周期发送的 resize: 控制消息；支持退格与 UTF-8 多字节字符；
// 遇到回车/换行结束并输出换行。
func readWSPassword(ws *websocket.Conn, prompt string, maxLen int) (string, error) {
	if maxLen <= 0 {
		maxLen = defaultPasswordMaxLen
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, []byte(prompt)); err != nil {
		return "", err
	}

	chars := make([]rune, 0, 32)
	for {
		messageType, payload, err := ws.ReadMessage()
		if err != nil {
			return "", err
		}
		if messageType == websocket.TextMessage && strings.HasPrefix(string(payload), "resize:") {
			continue
		}

		finished := false
		i := 0
		for i < len(payload) {
			b := payload[i]
			switch b {
			case '\r', '\n':
				finished = true
				i = len(payload)
			case 0x7f, 0x08:
				if len(chars) > 0 {
					chars = chars[:len(chars)-1]
				}
				i++
			default:
				if b < 0x20 {
					// 忽略其他控制字符
					i++
					break
				}

				r, size := utf8.DecodeRune(payload[i:])
				if r == utf8.RuneError && size == 1 {
					// 非法字节，跳过
					i++
					break
				}
				if unicode.IsControl(r) {
					i += size
					break
				}
				if len(chars) < maxLen {
					chars = append(chars, r)
				}
				i += size
			}
		}

		if finished {
			break
		}
	}

	if err := ws.WriteMessage(websocket.BinaryMessage, []byte("\r\n")); err != nil {
		return "", err
	}
	return string(chars), nil
}

// promptNewPassword 在终端内引导用户输入两次新密码（不回显），最多重试 3 次。
func promptNewPassword(ws *websocket.Conn) (string, error) {
	if err := ws.WriteMessage(websocket.BinaryMessage, []byte("目标服务器要求修改登录密码，请设置新密码（输入不会回显）。\r\n")); err != nil {
		return "", err
	}

	for attempt := 0; attempt < maxPasswordPromptTry; attempt++ {
		first, err := readWSPassword(ws, "New password: ", defaultPasswordMaxLen)
		if err != nil {
			return "", err
		}
		if first == "" {
			if err := ws.WriteMessage(websocket.BinaryMessage, []byte("Password cannot be empty.\r\n")); err != nil {
				return "", err
			}
			continue
		}

		second, err := readWSPassword(ws, "Confirm new password: ", defaultPasswordMaxLen)
		if err != nil {
			return "", err
		}
		if first != second {
			if err := ws.WriteMessage(websocket.BinaryMessage, []byte("Passwords do not match, please try again.\r\n")); err != nil {
				return "", err
			}
			continue
		}
		return first, nil
	}

	return "", fmt.Errorf("修改密码失败：连续 %d 次输入为空或两次输入不一致", maxPasswordPromptTry)
}

// connectWithPasswordChange 使用 keyboard-interactive 认证完成 SSH 改密登录。
// 仅注册 keyboard-interactive 认证方式，避免服务器在 PASSWD_CHANGEREQ 阶段终止认证。
func connectWithPasswordChange(vmInfo *vm.VM, newPassword string) (*vm.SSHClient, error) {
	challenge := func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		return vm.ResolvePasswordChangeAnswers(questions, echos, vmInfo.Password, newPassword), nil
	}

	client, err := vm.NewSSHClientWithKeyboardInteractive(&vm.SSHConfig{
		Host:     vmInfo.IP,
		Port:     vmInfo.Port,
		Username: vmInfo.Username,
		Password: vmInfo.Password,
		KeyPath:  vmInfo.KeyPath,
	}, challenge)
	if err != nil {
		return nil, fmt.Errorf("创建键盘交互式 SSH 客户端失败：%v；目标服务器需启用 keyboard-interactive/PAM 改密，或请先在服务器改密后通过 PUT /api/vms/servers/{name} 更新凭据", err)
	}

	if err := client.Connect(vmInfo.IP, vmInfo.Port); err != nil {
		return nil, fmt.Errorf("密码修改后登录失败：目标服务器需启用 keyboard-interactive/PAM 改密（若未启用，请先在服务器改密后通过 PUT /api/vms/servers/{name} 更新凭据），或原密码不正确：%v", err)
	}
	return client, nil
}
