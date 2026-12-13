package production

import (
	"strings"
	"testing"
)

// 分集 PlanPrompt 必须注入稳定「题材：X」行：技能 genre-playbook 的题材节奏档 keyed 段以 PlanPrompt 为唯一触发源。
func TestPlanPromptInjectsThemeLine(t *testing.T) {
	settings := Settings{StylePrompt: premiumStyle, EpisodeSeconds: 90}
	prompt := PlanPrompt("测试作品", settings, "圣经摘要", nil, 1, "", nil)
	if !strings.Contains(prompt, "题材：都市逆袭世界\n") {
		t.Fatalf("PlanPrompt 缺少稳定题材行：\n%s", prompt)
	}
	// 无题材时不新增该行，保持旧分集提示词逐字不变。
	plain := PlanPrompt("测试作品", Settings{EpisodeSeconds: 90}, "圣经摘要", nil, 1, "", nil)
	if strings.Contains(plain, "题材：") {
		t.Fatalf("无题材 StylePrompt 不应注入题材行：\n%s", plain)
	}
}

// 视频 SegmentWriterPrompt 按作品六开关注入个性化条件行，供视频技能 keyed 段消费（心声/打戏/惊悚/语气/插入场）。
func TestSegmentWriterPromptInjectsPersonalization(t *testing.T) {
	in := SegmentPromptInput{
		Index: 0, Count: 1, Title: "段",
		Personalization: Personalization{
			InnerVoiceMode:     InnerVoiceVisual,
			CombatEnhance:      true,
			ThrillerAtmosphere: true,
			DialogueToneTag:    false,
			InsertSceneDouble:  true,
		},
	}
	prompt := SegmentWriterPrompt(in, "", nil)
	for _, want := range []string{"【个性化条件】", "打戏增强：启用", "惊悚悬疑氛围：启用", "插入场额度：翻倍", "心声呈现：纯画面", "台词语气标注：关闭"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("SegmentWriterPrompt 缺少个性化条件行 %q：\n%s", want, prompt)
		}
	}
	// 默认六开关（闭嘴心声/自动设计开/语气标注开，其余关）不产生条件块，保持旧视频提示词逐字不变。
	defaultPrompt := SegmentWriterPrompt(SegmentPromptInput{Index: 0, Count: 1, Title: "段", Personalization: DefaultPersonalization()}, "", nil)
	if strings.Contains(defaultPrompt, "【个性化条件】") {
		t.Fatalf("默认六开关不应注入个性化条件块：\n%s", defaultPrompt)
	}
}
