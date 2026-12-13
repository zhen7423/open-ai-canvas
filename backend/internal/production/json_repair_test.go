package production

import (
	"strings"
	"testing"
)

const fullScriptJSON = `{"shots":[{"characters":["林晚"],"speaker":"林晚","dialogue":"你来了。","action":"林晚抬头","videoPrompt":"推近","imagePrompt":"中景"},{"characters":["顾沉"],"speaker":"顾沉","dialogue":"嗯。","action":"顾沉点头","videoPrompt":"反打","imagePrompt":"近景"}]}`

// TestRepairTruncatedScriptKeepsCompletePrefix 截断在第二镜内部时，保留完整的第一镜。
func TestRepairTruncatedScriptKeepsCompletePrefix(t *testing.T) {
	// 多个截断点都落在第二镜内部（第一镜已完整闭合）。
	for _, marker := range []string{`"顾沉点头`, `"反打`, `"近景`, `,"videoPrompt":"反打"`} {
		at := strings.Index(fullScriptJSON, marker)
		if at < 0 {
			t.Fatalf("marker %q not found", marker)
		}
		truncated := fullScriptJSON[:at]
		shots, err := ParseScript(truncated)
		if err != nil {
			t.Fatalf("截断点 %q 应修复成功，got %v", marker, err)
		}
		if len(shots) != 1 {
			t.Fatalf("截断点 %q 应保留 1 个完整镜头，got %d", marker, len(shots))
		}
		if shots[0].Speaker != "林晚" {
			t.Fatalf("保留的应是第一镜，got speaker %q", shots[0].Speaker)
		}
	}
}

// TestRepairTruncatedScriptAfterCompleteElement 截断在完整元素之后（缺尾括号/尾逗号）也能修复。
func TestRepairTruncatedScriptAfterCompleteElement(t *testing.T) {
	// 去掉结尾 "]}"：两镜都完整，仅缺闭合括号。
	two := strings.TrimSuffix(fullScriptJSON, "]}")
	shots, err := ParseScript(two)
	if err != nil || len(shots) != 2 {
		t.Fatalf("缺尾括号应修复出 2 镜，got %d err %v", len(shots), err)
	}
	// 第一镜后带尾逗号即截断。
	firstEnd := strings.Index(fullScriptJSON, `},{"characters":["顾沉"]`)
	withComma := fullScriptJSON[:firstEnd+1] + ","
	shots, err = ParseScript(withComma)
	if err != nil || len(shots) != 1 {
		t.Fatalf("尾逗号截断应修复出 1 镜，got %d err %v", len(shots), err)
	}
}

// TestRepairTruncatedJSONNoopOnValid 完整 JSON 不触发截断修复。
func TestRepairTruncatedJSONNoopOnValid(t *testing.T) {
	if _, ok := repairTruncatedJSON(fullScriptJSON); ok {
		t.Fatal("完整 JSON 不应触发截断修复")
	}
	if _, err := ParseScript(fullScriptJSON); err != nil {
		t.Fatalf("完整 JSON 应正常解析，got %v", err)
	}
}

// TestRepairTruncatedScriptNoCompleteElement 首镜即被截断（无完整元素）时优雅失败，不 panic。
func TestRepairTruncatedScriptNoCompleteElement(t *testing.T) {
	truncated := `{"shots":[{"characters":["林晚"],"speaker":"林`
	if _, ok := repairTruncatedJSON(truncated); ok {
		t.Fatal("无完整元素时不应声称修复成功")
	}
	if _, err := ParseScript(truncated); err == nil {
		t.Fatal("无完整元素应返回错误而非静默通过")
	}
}

// TestRepairTruncatedPlanRecoversEpisodes 分集规划截断后修复，且批次章节仍被全覆盖。
func TestRepairTruncatedPlanRecoversEpisodes(t *testing.T) {
	full := `{"episodes":[{"title":"第一集","synopsis":"开端","chapters":[1,2]},{"title":"第二集","synopsis":"发展","chapters":[3,4]},{"title":"第三集","synopsis":"高潮","chapters":[5,6]}]}`
	at := strings.Index(full, `"高潮`)
	truncated := full[:at]
	batch := []Chapter{
		{Index: 1, Title: "c1", Text: "第一章正文"},
		{Index: 2, Title: "c2", Text: "第二章正文"},
		{Index: 3, Title: "c3", Text: "第三章正文"},
		{Index: 4, Title: "c4", Text: "第四章正文"},
		{Index: 5, Title: "c5", Text: "第五章正文"},
		{Index: 6, Title: "c6", Text: "第六章正文"},
	}
	episodes, err := ParsePlan(truncated, batch)
	if err != nil {
		t.Fatalf("分集截断应修复成功，got %v", err)
	}
	covered := map[int]bool{}
	for _, ep := range episodes {
		for _, ch := range ep.Chapters {
			covered[ch] = true
		}
	}
	for _, ch := range batch {
		if !covered[ch.Index] {
			t.Fatalf("章节 %d 未被覆盖（修复+补齐应全覆盖）", ch.Index)
		}
	}
}
