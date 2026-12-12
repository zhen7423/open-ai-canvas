package production

import (
	"strings"
	"testing"
)

func TestChibiInnerVoiceLineOnlyWhenEnabled(t *testing.T) {
	if ChibiInnerVoiceLine(false, false) != "" || ChibiInnerVoiceLine(false, true) != "" {
		t.Fatal("disabled setting must not add a line")
	}
	asset, script := ChibiInnerVoiceLine(true, false), ChibiInnerVoiceLine(true, true)
	if asset != "Q版心声化身：启用。为主要角色各建一条名字为“本体标准名·Q版”的独立角色条目，只用于出镜说心声，不是独立角色。\n" {
		t.Fatalf("asset line changed: %q", asset)
	}
	if script != "Q版心声化身：启用。角色表中“角色名·Q版”是对应角色的心声化身，可作其心声的 speaker 并同时列入 characters；角色表没有对应条目的角色不启用。\n" {
		t.Fatalf("script line changed: %q", script)
	}
}

func TestChibiInnerVoiceReachesAssetAndScriptPrompts(t *testing.T) {
	chapters := []Chapter{{Index: 1, Title: "第一章", Text: "林舒看着病历夹。"}}
	build := func(enabled bool) map[string]string {
		settings := Settings{ChibiInnerVoice: enabled}
		return map[string]string{
			"bible": BiblePrompt("签字", settings, chapters, 0, nil),
			"late":  LateAssetPrompt("签字", settings, []LateAsset{{Kind: "character", Name: "陈默"}}, chapters, "【镜头一】林舒看着病历夹。", nil),
			"script": ScriptPrompt(ScriptContext{
				Title: "签字", Settings: settings, EpisodeNumber: 1, EpisodeTitle: "病房", Synopsis: "陈默让林舒签字。",
				CastSummary: "- 林舒：主角", SourceFormat: SourceNovel, SourceChapters: chapters,
			}),
		}
	}
	off, on := build(false), build(true)
	asset, script := ChibiInnerVoiceLine(true, false), ChibiInnerVoiceLine(true, true)
	wantLine := map[string]string{"bible": asset, "late": asset, "script": script}
	for name, prompt := range on {
		if strings.Count(prompt, wantLine[name]) != 1 {
			t.Fatalf("%s prompt must carry the enabled line exactly once", name)
		}
		if other := asset; name == "script" {
			if strings.Contains(prompt, other) {
				t.Fatalf("script prompt carries the asset line")
			}
		} else if strings.Contains(prompt, script) {
			t.Fatalf("%s prompt carries the script line", name)
		}
		// 开启后的提示词只多出这一行，其余逐字不变。
		if stripped := strings.Replace(prompt, wantLine[name], "", 1); stripped != off[name] {
			t.Fatalf("%s prompt changed beyond the enabled line", name)
		}
	}
	for name, prompt := range off {
		if strings.Contains(prompt, "Q版") {
			t.Fatalf("%s prompt mentions the disabled feature", name)
		}
	}
}
