package production

import (
	"strings"
	"testing"
)

func TestInnerVoiceLineModes(t *testing.T) {
	if InnerVoiceLine(InnerVoiceClosed, false) != "" || InnerVoiceLine(InnerVoiceClosed, true) != "" {
		t.Fatal("closed 是技能默认，必须返回空保持提示词逐字不变")
	}
	if InnerVoiceLine(InnerVoiceChibi, false) != ChibiInnerVoiceLine(true, false) || InnerVoiceLine(InnerVoiceChibi, true) != ChibiInnerVoiceLine(true, true) {
		t.Fatal("chibi 必须复用 Q 版心声化身行")
	}
	if !strings.Contains(InnerVoiceLine(InnerVoiceVisual, true), "纯画面") || !strings.Contains(InnerVoiceLine(InnerVoiceVisual, false), "不为主要角色建 Q 版") {
		t.Fatal("visual 必须说明纯画面呈现")
	}
}

func TestPersonalizationToggleLines(t *testing.T) {
	if AutoDesignLine(true) != "" || DialogueToneTagLine(true) != "" {
		t.Fatal("默认开启的开关必须返回空保持逐字不变")
	}
	if !strings.Contains(AutoDesignLine(false), "自动设计补全：关闭") {
		t.Fatal("关闭设计补全必须注入说明")
	}
	if !strings.Contains(DialogueToneTagLine(false), "台词语气标注：关闭") {
		t.Fatal("关闭语气标注必须注入说明")
	}
	for _, line := range []string{CombatEnhanceLine(true), ThrillerAtmosphereLine(true), InsertSceneDoubleLine(true)} {
		if line == "" {
			t.Fatal("启用的开关必须注入说明")
		}
	}
	if CombatEnhanceLine(false) != "" || ThrillerAtmosphereLine(false) != "" || InsertSceneDoubleLine(false) != "" {
		t.Fatal("关闭的开关必须返回空")
	}
}

func TestNormalizedPersonalizationLegacyAndOverride(t *testing.T) {
	legacy := Settings{ChibiInnerVoice: true}.Normalized()
	if legacy.Personalization == nil || legacy.Personalization.InnerVoiceMode != InnerVoiceChibi || !legacy.Personalization.AutoDesign || !legacy.Personalization.DialogueToneTag {
		t.Fatalf("旧作品 Q 版必须映射成 chibi 且其余取默认: %+v", legacy.Personalization)
	}
	def := Settings{}.Normalized()
	if def.Personalization.InnerVoiceMode != InnerVoiceClosed || def.ChibiInnerVoice {
		t.Fatal("缺省必须回退闭嘴画外音")
	}
	off := DefaultPersonalization()
	off.AutoDesign = false
	off.CombatEnhance = true
	custom := Settings{Personalization: &off}.Normalized()
	if custom.Personalization.AutoDesign || !custom.Personalization.CombatEnhance {
		t.Fatal("作品级覆盖必须生效")
	}
	// 显式 personalization 优先于旧字段。
	mixed := Settings{ChibiInnerVoice: true, Personalization: &Personalization{InnerVoiceMode: InnerVoiceVisual, AutoDesign: true, DialogueToneTag: true}}.Normalized()
	if mixed.Personalization.InnerVoiceMode != InnerVoiceVisual || mixed.ChibiInnerVoice {
		t.Fatal("显式档位必须覆盖旧 Q 版字段并同步 ChibiInnerVoice")
	}
}

func TestScriptPromptDefaultPersonalizationUnchanged(t *testing.T) {
	base := ScriptPrompt(ScriptContext{Settings: Settings{EpisodeSeconds: 90}, SourceFormat: SourceNovel})
	p := DefaultPersonalization()
	withDefault := ScriptPrompt(ScriptContext{Settings: Settings{EpisodeSeconds: 90, Personalization: &p}, SourceFormat: SourceNovel})
	if base != withDefault {
		t.Fatal("默认个性化下分镜提示词必须与现状逐字一致")
	}
}

func TestScriptPromptInjectsPersonalization(t *testing.T) {
	p := Personalization{InnerVoiceMode: InnerVoiceChibi, AutoDesign: false, CombatEnhance: true, ThrillerAtmosphere: true, DialogueToneTag: false, InsertSceneDouble: true}
	prompt := ScriptPrompt(ScriptContext{Settings: Settings{EpisodeSeconds: 90, Personalization: &p}, SourceFormat: SourceNovel})
	for _, want := range []string{"Q版心声化身：启用", "自动设计补全：关闭", "打戏增强：启用", "惊悚悬疑氛围：启用", "台词语气标注：关闭", "插入场额度：翻倍"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("分镜提示词缺少 %q", want)
		}
	}
}

func TestAssetEvidenceRuleScopedToPropsAndScenes(t *testing.T) {
	if !strings.Contains(assetEvidenceRule, "原文没写清道具外形或场景环境时") || !strings.Contains(assetEvidenceRule, "受限设计补全") {
		t.Fatal("证据纪律必须把留空限定到道具/场景，角色走受限设计补全")
	}
	if strings.Contains(assetEvidenceRule, "原文没写清外貌或环境时，appearance 必须留空") {
		t.Fatal("不得再用通用句强制角色 appearance 留空")
	}
}

func TestScriptPromptOutputBudgetCapsNovelShots(t *testing.T) {
	settings := Settings{EpisodeSeconds: 300, Storyboard: StoryboardSettings{Pacing: PacingFast}}
	natural := ScriptPrompt(ScriptContext{Settings: settings, SourceFormat: SourceNovel})
	if !strings.Contains(natural, "建议最多 120 镜") {
		t.Fatal("无预算时镜数不受收紧")
	}
	capped := ScriptPrompt(ScriptContext{Settings: settings, SourceFormat: SourceNovel, OutputBudgetTokens: 5000})
	if !strings.Contains(capped, "建议最多 10 镜") || !strings.Contains(capped, "输出预算有限") {
		t.Fatalf("输出预算必须收紧小说建议镜数: %s", capped)
	}
	// 转录分镜不能减镜，只要求紧凑。
	transcribe := ScriptPrompt(ScriptContext{Settings: settings, SourceFormat: SourceStoryboard, OutputBudgetTokens: 5000})
	if !strings.Contains(transcribe, "镜头数与原分镜一致") || !strings.Contains(transcribe, "输出预算有限") {
		t.Fatal("转录分镜保持镜数一致，仅要求紧凑")
	}
}

func TestIsChibiName(t *testing.T) {
	if !IsChibiName("林晚·Q版") || IsChibiName("林晚") || IsChibiName("林晚·Q版造型") {
		t.Fatal("Q 版条目识别必须按后缀精确匹配")
	}
}
