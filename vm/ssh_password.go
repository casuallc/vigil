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
	"strings"
)

// ErrPasswordChangeRequired 表示服务器要求修改密码后才能继续认证（密码过期等场景）。
var ErrPasswordChangeRequired = errors.New("ssh: password change required")

// ResolvePasswordChangeAnswers 为 keyboard-interactive 改密流程生成每个问题的答案。
// 规则：
//   - 问题包含 retype/again/confirm/verify/确认/再次/重复 -> newPassword
//   - 问题包含 new/新 -> newPassword
//   - 问题包含 current/old/原/当前 -> oldPassword
//   - 其余按位置兜底：下标 0 -> oldPassword，下标 > 0 -> newPassword
func ResolvePasswordChangeAnswers(questions []string, echos []bool, oldPassword, newPassword string) []string {
	answers := make([]string, 0, len(questions))
	for i, q := range questions {
		q = strings.TrimSpace(strings.ToLower(q))
		var ans string
		switch {
		case strings.Contains(q, "retype") || strings.Contains(q, "again") ||
			strings.Contains(q, "confirm") || strings.Contains(q, "verify") ||
			strings.Contains(q, "确认") || strings.Contains(q, "再次") ||
			strings.Contains(q, "重复"):
			ans = newPassword
		case strings.Contains(q, "new") || strings.Contains(q, "新"):
			ans = newPassword
		case strings.Contains(q, "current") || strings.Contains(q, "old") ||
			strings.Contains(q, "原") || strings.Contains(q, "当前"):
			ans = oldPassword
		default:
			if i == 0 {
				ans = oldPassword
			} else {
				ans = newPassword
			}
		}
		answers = append(answers, ans)
	}
	return answers
}
