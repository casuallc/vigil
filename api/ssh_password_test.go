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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type wsPasswordServer struct {
	server  *httptest.Server
	done    chan struct{}
	result  string
	err     error
	outputs []string
}

// startWSPasswordServer 启动一个测试 WebSocket 服务，处理函数 fn 在其中调用
// readWSPassword / promptNewPassword，最后把结果与输出帧通过通道返回。
func startWSPasswordServer(t *testing.T, fn func(ws *websocket.Conn) (string, error)) *wsPasswordServer {
	t.Helper()
	s := &wsPasswordServer{done: make(chan struct{})}

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		s.result, s.err = fn(ws)
		close(s.done)
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *wsPasswordServer) dial(t *testing.T) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(s.server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// waitResult 等待服务端处理函数返回。
func (s *wsPasswordServer) waitResult(t *testing.T) (string, error) {
	t.Helper()
	select {
	case <-s.done:
		return s.result, s.err
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for server handler")
		return "", nil
	}
}

func readFrame(t *testing.T, conn *websocket.Conn) (int, []byte) {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	mt, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read frame: %v", err)
	}
	return mt, payload
}

// drainUntilClose 读取服务端关闭前输出的所有帧。
func drainUntilClose(conn *websocket.Conn) []string {
	var out []string
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		out = append(out, string(payload))
	}
	return out
}

func TestReadWSPassword(t *testing.T) {
	cases := []struct {
		name     string
		messages []struct {
			messageType int
			payload     []byte
		}
		want string
	}{
		{
			name: "ignores resize control messages",
			messages: []struct {
				messageType int
				payload     []byte
			}{
				{websocket.TextMessage, []byte("resize:{\"cols\":120,\"rows\":40}")},
				{websocket.TextMessage, []byte("se")},
				{websocket.TextMessage, []byte("resize:{\"cols\":100,\"rows\":30}")},
				{websocket.TextMessage, []byte("cret\r")},
			},
			want: "secret",
		},
		{
			name: "backspace deletes previous character",
			messages: []struct {
				messageType int
				payload     []byte
			}{
				{websocket.TextMessage, []byte("secx")},
				{websocket.TextMessage, []byte{0x7f}},
				{websocket.TextMessage, []byte("ret")},
				{websocket.TextMessage, []byte("x\x08")},
				{websocket.TextMessage, []byte("\r")},
			},
			want: "secret",
		},
		{
			name: "multi-byte characters",
			messages: []struct {
				messageType int
				payload     []byte
			}{
				{websocket.TextMessage, []byte("密")},
				{websocket.TextMessage, []byte("码")},
				{websocket.BinaryMessage, []byte("abc")},
				{websocket.TextMessage, []byte("\n")},
			},
			want: "密码abc",
		},
		{
			name: "carriage return terminates",
			messages: []struct {
				messageType int
				payload     []byte
			}{
				{websocket.TextMessage, []byte("p@ss word\rignored")},
			},
			want: "p@ss word",
		},
		{
			name: "control characters filtered",
			messages: []struct {
				messageType int
				payload     []byte
			}{
				{websocket.TextMessage, []byte{'a', 0x01, 'b', 0x00, 'c', '\r'}},
			},
			want: "abc",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := startWSPasswordServer(t, func(ws *websocket.Conn) (string, error) {
				return readWSPassword(ws, "Password: ", 128)
			})
			conn := srv.dial(t)

			mt, payload := readFrame(t, conn)
			if mt != websocket.BinaryMessage || string(payload) != "Password: " {
				t.Fatalf("prompt = (%d, %q), want BinaryMessage %q", mt, payload, "Password: ")
			}

			for _, m := range tc.messages {
				if err := conn.WriteMessage(m.messageType, m.payload); err != nil {
					t.Fatalf("write: %v", err)
				}
			}

			got, err := srv.waitResult(t)
			if err != nil {
				t.Fatalf("readWSPassword: %v", err)
			}
			if got != tc.want {
				t.Fatalf("password = %q, want %q", got, tc.want)
			}

			// 结束帧只能是换行，不能回显用户输入的字符。
			frames := drainUntilClose(conn)
			for _, f := range frames {
				if strings.Contains(f, "secret") || strings.Contains(f, "密码") {
					t.Fatalf("server echoed password input: %q", f)
				}
			}
			joined := strings.Join(frames, "")
			if joined != "\r\n" {
				t.Fatalf("frames after input = %q, want only CRLF", joined)
			}
		})
	}
}

func TestReadWSPasswordMaxLen(t *testing.T) {
	srv := startWSPasswordServer(t, func(ws *websocket.Conn) (string, error) {
		return readWSPassword(ws, "Password: ", 4)
	})
	conn := srv.dial(t)
	readFrame(t, conn)

	conn.WriteMessage(websocket.TextMessage, []byte("abcdefgh\r"))
	got, err := srv.waitResult(t)
	if err != nil {
		t.Fatalf("readWSPassword: %v", err)
	}
	if got != "abcd" {
		t.Fatalf("password = %q, want truncated %q", got, "abcd")
	}
}

func TestReadWSPasswordCloseError(t *testing.T) {
	srv := startWSPasswordServer(t, func(ws *websocket.Conn) (string, error) {
		return readWSPassword(ws, "Password: ", 128)
	})
	conn := srv.dial(t)
	readFrame(t, conn)
	conn.Close()

	_, err := srv.waitResult(t)
	if err == nil {
		t.Fatal("expected error when client closes without input")
	}
}

// TestPromptNewPasswordSuccess 驱动一次成功的两次输入。
func TestPromptNewPasswordSuccess(t *testing.T) {
	srv := startWSPasswordServer(t, promptNewPassword)
	conn := srv.dial(t)

	// 说明 + 第一次 New password 提示
	readFrame(t, conn)
	_, prompt := readFrame(t, conn)
	if string(prompt) != "New password: " {
		t.Fatalf("prompt = %q, want %q", prompt, "New password: ")
	}
	conn.WriteMessage(websocket.TextMessage, []byte("newpass\r"))

	readFrame(t, conn) // CRLF
	_, prompt = readFrame(t, conn)
	if string(prompt) != "Confirm new password: " {
		t.Fatalf("confirm prompt = %q", prompt)
	}
	conn.WriteMessage(websocket.TextMessage, []byte("newpass\r"))

	got, err := srv.waitResult(t)
	if err != nil {
		t.Fatalf("promptNewPassword: %v", err)
	}
	if got != "newpass" {
		t.Fatalf("new password = %q, want %q", got, "newpass")
	}
}

func TestPromptNewPasswordRetry(t *testing.T) {
	cases := []struct {
		name    string
		inputs  []string
		want    string
		wantErr bool
	}{
		{
			name:   "empty then valid",
			inputs: []string{"\r", "ok\r", "ok\r"},
			want:   "ok",
		},
		{
			name:   "mismatch then valid",
			inputs: []string{"a\r", "b\r", "good\r", "good\r"},
			want:   "good",
		},
		{
			name:    "three empty attempts fails",
			inputs:  []string{"\r", "\r", "\r"},
			wantErr: true,
		},
		{
			name:    "three mismatches fails",
			inputs:  []string{"a\r", "b\r", "a\r", "b\r", "a\r", "b\r"},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := startWSPasswordServer(t, promptNewPassword)
			conn := srv.dial(t)

			// 按提示驱动输入：读到 New/Confirm 提示就发送下一条输入。
			go func() {
				idx := 0
				conn.SetReadDeadline(time.Now().Add(10 * time.Second))
				for {
					_, payload, err := conn.ReadMessage()
					if err != nil {
						return
					}
					text := string(payload)
					if text == "New password: " || text == "Confirm new password: " {
						if idx >= len(tc.inputs) {
							conn.Close()
							return
						}
						conn.WriteMessage(websocket.TextMessage, []byte(tc.inputs[idx]))
						idx++
					}
				}
			}()

			got, err := srv.waitResult(t)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got password %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("promptNewPassword: %v", err)
			}
			if got != tc.want {
				t.Fatalf("password = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadWSPasswordPromptIsBinary(t *testing.T) {
	srv := startWSPasswordServer(t, func(ws *websocket.Conn) (string, error) {
		return readWSPassword(ws, "提示: ", 0) // maxLen <=0 用默认值
	})
	conn := srv.dial(t)
	mt, payload := readFrame(t, conn)
	if mt != websocket.BinaryMessage {
		t.Fatalf("prompt message type = %d, want BinaryMessage", mt)
	}
	if string(payload) != "提示: " {
		t.Fatalf("prompt = %q", payload)
	}
	conn.WriteMessage(websocket.TextMessage, []byte("x\r"))
	if _, err := srv.waitResult(t); err != nil {
		t.Fatalf("readWSPassword: %v", err)
	}
}
