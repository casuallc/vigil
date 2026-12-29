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
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestResolvePasswordChangeAnswers(t *testing.T) {
	cases := []struct {
		name      string
		questions []string
		oldPass   string
		newPass   string
		want      []string
	}{
		{
			name:      "standard english three questions",
			questions: []string{"Current password: ", "New password: ", "Retype new password: "},
			oldPass:   "old",
			newPass:   "new",
			want:      []string{"old", "new", "new"},
		},
		{
			name:      "english variants",
			questions: []string{"  OLD Password:", "Enter NEW password:", "Confirm password:", "Verify password:", "Password again:"},
			oldPass:   "o",
			newPass:   "n",
			want:      []string{"o", "n", "n", "n", "n"},
		},
		{
			name:      "chinese questions",
			questions: []string{"当前密码：", "新密码：", "再次输入新密码：", "请确认密码："},
			oldPass:   "旧",
			newPass:   "新",
			want:      []string{"旧", "新", "新", "新"},
		},
		{
			name:      "unknown wording falls back to position",
			questions: []string{"Password: ", "passwd: ", "passwd (repeat): "},
			oldPass:   "o",
			newPass:   "n",
			want:      []string{"o", "n", "n"},
		},
		{
			name:      "empty questions",
			questions: []string{},
			oldPass:   "o",
			newPass:   "n",
			want:      []string{},
		},
		{
			name:      "current password question",
			questions: []string{"Current UNIX password:", "New UNIX password:", "Retype new UNIX password:"},
			oldPass:   "old",
			newPass:   "new",
			want:      []string{"old", "new", "new"},
		},
		{
			name:      "retype priority over new",
			questions: []string{"Retype new password:"},
			oldPass:   "o",
			newPass:   "n",
			want:      []string{"n"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			echos := make([]bool, len(tc.questions))
			got := ResolvePasswordChangeAnswers(tc.questions, echos, tc.oldPass, tc.newPass)
			if len(got) != len(tc.questions) {
				t.Fatalf("answers count = %d, want %d", len(got), len(tc.questions))
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("answer[%d] for question %q = %q, want %q", i, tc.questions[i], got[i], tc.want[i])
				}
			}
		})
	}
}

func TestConnectErrorPasswordChangeRequired(t *testing.T) {
	base := errors.New("ssh: unable to authenticate, attempted methods [none password], no supported methods remain; password change required")

	wrapped := wrapConnectError("127.0.0.1:22", base)
	if !errors.Is(wrapped, ErrPasswordChangeRequired) {
		t.Fatalf("errors.Is(wrapped, ErrPasswordChangeRequired) = false, want true; err = %v", wrapped)
	}

	nested := fmt.Errorf("outer: %w", wrapConnectError("127.0.0.1:22", base))
	if !errors.Is(nested, ErrPasswordChangeRequired) {
		t.Fatalf("errors.Is(nested, ErrPasswordChangeRequired) = false, want true")
	}

	upper := wrapConnectError("127.0.0.1:22", errors.New("PASSWORD CHANGE REQUIRED"))
	if !errors.Is(upper, ErrPasswordChangeRequired) {
		t.Fatalf("case-insensitive detection failed; err = %v", upper)
	}

	normal := wrapConnectError("127.0.0.1:22", errors.New("ssh: handshake failed: auth failed"))
	if errors.Is(normal, ErrPasswordChangeRequired) {
		t.Fatalf("normal auth error should not match ErrPasswordChangeRequired; err = %v", normal)
	}
	if !strings.Contains(normal.Error(), "failed to connect to 127.0.0.1:22") {
		t.Fatalf("normal error missing address context: %v", normal)
	}
	if !errors.Is(normal, normal) {
		t.Fatal("sanity check failed")
	}
}

func TestNewSSHClientWithKeyboardInteractive(t *testing.T) {
	if _, err := NewSSHClientWithKeyboardInteractive(&SSHConfig{Username: ""}, nil); err == nil {
		t.Fatal("expected error for empty username")
	}

	called := false
	client, err := NewSSHClientWithKeyboardInteractive(&SSHConfig{Username: "root", Password: "secret"}, func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		called = true
		return ResolvePasswordChangeAnswers(questions, echos, "secret", "new"), nil
	})
	if err != nil {
		t.Fatalf("NewSSHClientWithKeyboardInteractive: %v", err)
	}
	if client == nil {
		t.Fatal("client is nil")
	}
	if !client.authorized {
		t.Fatal("client not marked authorized")
	}
	if len(client.config.Auth) != 1 {
		t.Fatalf("auth methods = %d, want 1 (keyboard-interactive only)", len(client.config.Auth))
	}
	if called {
		t.Fatal("challenge should not be invoked during construction")
	}
}
