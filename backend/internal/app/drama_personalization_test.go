package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

func TestDramaThinkingReserve(t *testing.T) {
	if dramaThinkingReserve(ThinkingLevelOff, 16384) != 0 {
		t.Fatal("off 不预留思考")
	}
	if got := dramaThinkingReserve(ThinkingLevelHigh, 16384); got != 9830 {
		t.Fatalf("high 预留 0.6×16384=9830，got %d", got)
	}
	if got := dramaThinkingReserve(ThinkingIntentAuto, 16384); got != 6553 {
		t.Fatalf("auto 按 medium 0.4×16384=6553，got %d", got)
	}
	if got := dramaThinkingReserve(ThinkingLevelLow, 2048); got < thinkingBudgetFloor {
		t.Fatalf("思考预留不得低于下限 %d，got %d", thinkingBudgetFloor, got)
	}
}

func TestBuildDramaCastImagePromptChibiPreset(t *testing.T) {
	settings := DramaSettings{}
	meta := dramaBibleMeta{}
	// StripFrameDirectives 会把顿号归一成逗号，故按可稳定存活的片段断言画风预设。
	const chibiStyleMark = "三头身 Q 版萌系卡通"
	chibi := model.DramaCast{Kind: "character", Name: "林晚·Q版", Appearance: "三头身萌系化身"}
	prompt := buildDramaCastImagePrompt(settings, meta, chibi)
	if !strings.Contains(prompt, chibiStyleMark) || !strings.Contains(prompt, "大头小身") || !strings.Contains(prompt, dramaChibiViewNote) {
		t.Fatalf("Q 版条目无独立画风时必须套 Q 版预设与单视图指引: %s", prompt)
	}

	normal := model.DramaCast{Kind: "character", Name: "林晚", Appearance: "都市女性"}
	if strings.Contains(buildDramaCastImagePrompt(settings, meta, normal), chibiStyleMark) {
		t.Fatal("普通角色不得套 Q 版预设")
	}

	styled := model.DramaCast{Kind: "character", Name: "林晚·Q版", Appearance: "三头身化身", ImageStylePrompt: "水墨写意"}
	if strings.Contains(buildDramaCastImagePrompt(settings, meta, styled), chibiStyleMark) {
		t.Fatal("Q 版条目有独立画风时尊重用户画风")
	}

	custom := model.DramaCast{Kind: "character", Name: "林晚·Q版", Appearance: "三头身化身", ImagePrompt: "自定义完整正文"}
	if strings.Contains(buildDramaCastImagePrompt(settings, meta, custom), dramaChibiViewNote) {
		t.Fatal("Q 版条目有自定义提示词时不追加视图指引")
	}
}

func TestPersonalizationFocusNote(t *testing.T) {
	p := production.Personalization{InnerVoiceMode: production.InnerVoiceChibi, CombatEnhance: true, ThrillerAtmosphere: true}
	s := DramaSettings{Settings: production.Settings{Personalization: &p}}
	script := s.personalizationFocusNote(true)
	for _, want := range []string{"Q版心声化身：启用", "打戏增强：启用", "惊悚悬疑氛围：启用"} {
		if !strings.Contains(script, want) {
			t.Fatalf("分镜简报缺少 %q: %s", want, script)
		}
	}
	asset := s.personalizationFocusNote(false)
	if !strings.Contains(asset, "Q版心声化身：启用") || strings.Contains(asset, "打戏增强") {
		t.Fatalf("资产简报只关心心声档位: %s", asset)
	}
	if (DramaSettings{}).personalizationFocusNote(true) != "" {
		t.Fatal("默认个性化不产生简报附加句")
	}
}
