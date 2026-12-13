package production

import (
	"strings"
	"testing"
)

// scriptJSON 拼一个最小可解析的分镜稿；cast 可选。
func scriptJSON(shots string, cast string) string {
	if cast == "" {
		return `{"shots":[` + shots + `]}`
	}
	return `{"shots":[` + shots + `],"cast":[` + cast + `]}`
}

// TestParseScriptContractSpeakerRequired 有台词必有说话人（checker 严格契约前移）。
func TestParseScriptContractSpeakerRequired(t *testing.T) {
	raw := scriptJSON(`{"characters":["林晚"],"dialogue":"你终于来了。","action":"林晚抬头"}`, "")
	if _, err := ParseScript(raw); err == nil || !strings.Contains(err.Error(), "没有说话人") {
		t.Fatalf("有台词无说话人应被硬校验拒绝，got %v", err)
	}
}

// TestParseScriptContractSpeakerAttribution 说话人须出镜或标注画外。
func TestParseScriptContractSpeakerAttribution(t *testing.T) {
	// 说话人不在本镜 characters，且无画外说明 → 拒绝。
	bad := scriptJSON(`{"characters":["林晚"],"speaker":"顾沉","dialogue":"出去。","action":"林晚站着"}`, "")
	if _, err := ParseScript(bad); err == nil || !strings.Contains(err.Error(), "不在本镜出镜角色中") {
		t.Fatalf("说话人未出镜且无画外应被拒绝，got %v", err)
	}
	// 同句但 action 写明画外 → 放行。
	offscreen := scriptJSON(`{"characters":["林晚"],"speaker":"顾沉","dialogue":"出去。","action":"顾沉画外音，林晚站着"}`, "")
	if _, err := ParseScript(offscreen); err != nil {
		t.Fatalf("标注画外的说话人应放行，got %v", err)
	}
	// 说话人在本镜 characters → 放行。
	onset := scriptJSON(`{"characters":["顾沉","林晚"],"speaker":"顾沉","dialogue":"出去。","action":"顾沉冷脸"}`, "")
	if _, err := ParseScript(onset); err != nil {
		t.Fatalf("说话人出镜应放行，got %v", err)
	}
}

// TestParseScriptContractNarratorExempt 旁白/画外音不要求出镜。
func TestParseScriptContractNarratorExempt(t *testing.T) {
	for _, speaker := range []string{"旁白", "画外音", "narrator"} {
		raw := scriptJSON(`{"characters":["林晚"],"speaker":"`+speaker+`","dialogue":"那一夜雨很大。","action":"雨夜"}`, "")
		if _, err := ParseScript(raw); err != nil {
			t.Fatalf("旁白类说话人 %q 应豁免出镜校验，got %v", speaker, err)
		}
	}
}

// TestParseScriptContractVoiceRequired 本集有台词的角色声线不能留空。
func TestParseScriptContractVoiceRequired(t *testing.T) {
	shots := `{"characters":["林晚"],"speaker":"林晚","dialogue":"你终于来了。","action":"林晚抬头"}`
	emptyVoice := scriptJSON(shots, `{"kind":"character","name":"林晚","appearance":"白裙","voice":""}`)
	if _, err := ParseScript(emptyVoice); err == nil || !strings.Contains(err.Error(), "声线为空") {
		t.Fatalf("有台词角色声线留空应被拒绝，got %v", err)
	}
	withVoice := scriptJSON(shots, `{"kind":"character","name":"林晚","appearance":"白裙","voice":"清冷女声"}`)
	if _, err := ParseScript(withVoice); err != nil {
		t.Fatalf("声线非空应放行，got %v", err)
	}
	// 无台词角色（不在 speaking 集合）声线留空不拦。
	silent := scriptJSON(`{"characters":["林晚"],"action":"林晚沉默"}`, `{"kind":"character","name":"林晚","appearance":"白裙","voice":""}`)
	if _, err := ParseScript(silent); err != nil {
		t.Fatalf("无台词角色声线留空不应拦，got %v", err)
	}
}

// TestParseScriptContractLateExtractionLenient 未列出镜角色的镜头交由 LateAsset 补全，不在解析阶段拒绝。
func TestParseScriptContractLateExtractionLenient(t *testing.T) {
	raw := scriptJSON(`{"characters":[],"speaker":"她","dialogue":"关好了。","action":"她转身"}`, "")
	if _, err := ParseScript(raw); err != nil {
		t.Fatalf("空 characters 的镜头应放行交 LateAsset，got %v", err)
	}
}
