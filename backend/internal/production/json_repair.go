package production

import (
	"encoding/json"
	"strings"
)

// extractOrRepairJSON 先按常规提取 JSON 对象；失败（多为 token 上限截断）时尝试截断修复，
// 让 ParseScript/ParsePlan 不因整集尾部被截断而直接失败。
func extractOrRepairJSON(raw string) (string, error) {
	text, err := ExtractJSONObject(raw)
	if err == nil {
		return text, nil
	}
	if repaired, ok := repairTruncatedJSON(raw); ok {
		return repaired, nil
	}
	return "", err
}

// repairTruncatedJSON 恢复被截断的分镜/分集 JSON：保留最后一个完整的顶层数组元素，丢弃残缺的
// 尾部元素，再补齐未闭合的括号。与 repairBibleJSON 互补——后者修分隔符/粘连，本函数修截断。
// 仅处理 {"shots":[...]} / {"episodes":[...]} 这类「根对象 + 首个数组」结构；不凭空补写内容。
func repairTruncatedJSON(raw string) (string, bool) {
	start := strings.Index(raw, "{")
	if start < 0 {
		return "", false
	}
	s := raw[start:]
	var stack []byte
	inString, escaped := false, false
	type cut struct {
		pos   int
		stack []byte
	}
	var cuts []cut
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			stack = append(stack, c)
			if len(stack) > 64 {
				return "", false
			}
		case '}', ']':
			if len(stack) == 0 {
				return "", false
			}
			top := stack[len(stack)-1]
			if (top == '{' && c != '}') || (top == '[' && c != ']') {
				return "", false
			}
			stack = stack[:len(stack)-1]
			// 闭合后恰为「根对象 + 一层数组」→ 一个完整顶层元素刚结束，是可安全截断的边界。
			if len(stack) == 2 && stack[0] == '{' && stack[1] == '[' {
				cuts = append(cuts, cut{pos: i + 1, stack: append([]byte(nil), stack...)})
			}
		}
	}
	if len(stack) == 0 && !inString {
		return "", false // 结构本就闭合，截断修复不适用
	}
	for k := len(cuts) - 1; k >= 0; k-- {
		prefix := strings.TrimRight(s[:cuts[k].pos], " \t\r\n")
		prefix = strings.TrimSuffix(prefix, ",")
		var b strings.Builder
		b.WriteString(prefix)
		for j := len(cuts[k].stack) - 1; j >= 0; j-- {
			if cuts[k].stack[j] == '{' {
				b.WriteByte('}')
			} else {
				b.WriteByte(']')
			}
		}
		if candidate := b.String(); json.Valid([]byte(candidate)) {
			return candidate, true
		}
	}
	return "", false
}
