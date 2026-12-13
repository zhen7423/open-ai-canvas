package production

import (
	"strings"
	"testing"
)

// premiumStyle 是 C2 精品画风预设产出的新自由文本格式（含 forbid/画质/题材），
// 用「题材：」而非旧五栏「题材场景：」，故 RenderStylePrompt 原样透传。
const premiumStyle = "表现形式：写实真人电影。色彩光影：自然光电影级布光。题材：都市逆袭世界。服化道：现代都市着装。禁止：水润光滑无毛孔磨皮瓷白皮肤。画质：自然皮肤毛孔，电影级光位与明暗比，空气感"

func TestRenderStylePromptPassesPremiumFreeTextThrough(t *testing.T) {
	if got := RenderStylePrompt(premiumStyle); got != premiumStyle {
		t.Fatalf("新精品画风应原样透传，got %q", got)
	}
	// 旧五栏仍按旧规则提取（回归）。
	if got := RenderStylePrompt(oldPalaceStyle); got != palaceRenderStyle {
		t.Fatalf("旧五栏提取回归：got %q want %q", got, palaceRenderStyle)
	}
}

func TestStyleThemeWorldExtractsTheme(t *testing.T) {
	if got := StyleThemeWorld(premiumStyle); got != "都市逆袭世界" {
		t.Fatalf("题材世界提取 got %q", got)
	}
	if got := StyleThemeWorld(oldPalaceStyle); got != "" {
		t.Fatalf("旧「题材场景：」不应被当作「题材：」，got %q", got)
	}
	if got := StyleThemeWorld("表现形式：3D。色彩光影：冷调"); got != "" {
		t.Fatalf("无题材段应返回空，got %q", got)
	}
}

func TestScriptPromptInjectsThemeLineAndForbid(t *testing.T) {
	prompt := ScriptPrompt(ScriptContext{Settings: Settings{StylePrompt: premiumStyle}, SourceFormat: SourceNovel})
	// 稳定题材注入行，格式恰为「题材：X」，供技能分集 keyed 段消费。
	if !strings.Contains(prompt, "\n题材：都市逆袭世界\n") {
		t.Fatalf("缺少稳定题材行：\n%s", prompt)
	}
	// forbid 与画质经视觉风格透传进入写作提示词。
	for _, want := range []string{"禁止：水润光滑无毛孔磨皮瓷白皮肤", "画质：自然皮肤毛孔", "表现形式：写实真人电影"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("写作提示词缺少 %q", want)
		}
	}
	// 无题材段时不注入题材行。
	plain := ScriptPrompt(ScriptContext{Settings: Settings{StylePrompt: "表现形式：3D。色彩光影：冷调"}, SourceFormat: SourceNovel})
	if strings.Contains(plain, "\n题材：") {
		t.Fatalf("无题材段不应注入题材行")
	}
}

func TestBiblePromptCarriesPremiumForbid(t *testing.T) {
	prompt := BiblePrompt("都市", Settings{StylePrompt: premiumStyle}, []Chapter{{Text: "原文"}}, 2000, nil)
	for _, want := range []string{"禁止：水润光滑无毛孔磨皮瓷白皮肤", "画质：自然皮肤毛孔"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("Bible 提示词缺少 %q", want)
		}
	}
}
