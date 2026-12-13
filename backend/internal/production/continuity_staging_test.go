package production

import (
	"strings"
	"testing"
)

func TestVideoContinuityLine(t *testing.T) {
	if VideoContinuityLine("") != "" || VideoContinuityLine("unknown") != "" {
		t.Fatal("empty or unknown mode must not add a line")
	}
	want := map[string]string{
		"parallel":   "【段间衔接】本集各段并行独立生成，互不依赖、不带上一段画面：每段起幅须自足，段与段之间不假设空间与站位延续。\n",
		"scene_tail": "【段间衔接】本集同场各段以上一段尾帧续接、换场处断开重建：同场段首镜承接上一段尾帧即可，换场段首镜重新建立空间与站位。\n",
		"tail_frame": "【段间衔接】本集第2段起以上一段尾帧作首帧、按顺序续接：段首镜承接上一段尾帧即可，不必重建空间。\n",
	}
	for mode, line := range want {
		if got := VideoContinuityLine(mode); got != line {
			t.Fatalf("mode %q line changed: %q", mode, got)
		}
	}
}

func TestVideoContinuityReachesScriptPrompt(t *testing.T) {
	chapters := []Chapter{{Index: 1, Title: "第一章", Text: "林舒看着病历夹。"}}
	build := func(mode string) string {
		return ScriptPrompt(ScriptContext{
			Title: "签字", Settings: Settings{}, EpisodeNumber: 1, EpisodeTitle: "病房", Synopsis: "陈默让林舒签字。",
			CastSummary: "- 林舒：主角", SourceFormat: SourceNovel, SourceChapters: chapters, VideoContinuity: mode,
		})
	}
	base := build("")
	if strings.Contains(base, "【段间衔接】") {
		t.Fatal("empty mode must not inject the continuity line")
	}
	for _, mode := range []string{"parallel", "scene_tail", "tail_frame"} {
		prompt := build(mode)
		line := VideoContinuityLine(mode)
		if strings.Count(prompt, line) != 1 {
			t.Fatalf("mode %q must carry the continuity line exactly once", mode)
		}
		// 注入后只多出这一行，其余逐字不变（legacy 兜底）。
		if stripped := strings.Replace(prompt, line, "", 1); stripped != base {
			t.Fatalf("mode %q prompt changed beyond the continuity line", mode)
		}
	}
}

func TestSegmentOpeningStaging(t *testing.T) {
	// 固定句式两人，分号分隔，动作附缀保留。
	two := "画面右·陈默站在床右侧床栏外·前倾朝左·视线钉在林舒脸上，右手把病历夹抵在床栏；画面左·林舒半坐靠床头板·朝右·视线落在病历夹上，双手攥着被角；冷白顶灯。"
	got := segmentOpeningStaging(two)
	want := []string{
		"画面右·陈默站在床右侧床栏外·前倾朝左·视线钉在林舒脸上，右手把病历夹抵在床栏",
		"画面左·林舒半坐靠床头板·朝右·视线落在病历夹上，双手攥着被角",
	}
	if len(got) != len(want) {
		t.Fatalf("want %d lines, got %d: %#v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d changed:\n got %q\nwant %q", i, got[i], want[i])
		}
	}

	// 逗号紧接“画面方位”视为下一人。
	comma := segmentOpeningStaging("画面右·陈默·朝左·视线钉在林舒脸上，画面左·林舒·朝右·视线落在病历夹上")
	if len(comma) != 2 {
		t.Fatalf("comma-before-position must split into two people, got %#v", comma)
	}

	// 视线落点内部的逗号（不带画面＋方位前缀）不误切，落点里提到画面方位也不另起一人。
	gaze := segmentOpeningStaging("画面左·林舒半坐靠床头板·朝右·视线偏向画面左侧，落在画外一步远的沈砚身上")
	if len(gaze) != 1 || !strings.Contains(gaze[0], "落在画外一步远的沈砚身上") {
		t.Fatalf("gaze internal comma must stay one line, got %#v", gaze)
	}

	// 不足三个·分隔的四项不认。
	if lines := segmentOpeningStaging("画面右·陈默·朝左"); len(lines) != 0 {
		t.Fatalf("fewer than four items must be rejected, got %#v", lines)
	}
	// 没有画面方位前缀（非固定句式）安全退回空。
	if lines := segmentOpeningStaging("陈默站在床右侧，前倾朝左，视线钉在林舒脸上"); len(lines) != 0 {
		t.Fatalf("non-fixed phrasing must return empty, got %#v", lines)
	}
	// 重复行去重。
	dup := segmentOpeningStaging("画面右·陈默·朝左·视线钉在林舒脸上；画面右·陈默·朝左·视线钉在林舒脸上")
	if len(dup) != 1 {
		t.Fatalf("duplicate lines must dedup, got %#v", dup)
	}
	// 画面左侧／画面前景等前缀也认。
	if lines := segmentOpeningStaging("画面左侧·林舒·朝右·视线落在病历夹上"); len(lines) != 1 {
		t.Fatalf("画面左侧 prefix must be recognized, got %#v", lines)
	}
	if lines := segmentOpeningStaging("画面前景·林舒·朝右·视线落在病历夹上"); len(lines) != 1 {
		t.Fatalf("画面前景 prefix must be recognized, got %#v", lines)
	}
}

func TestSegmentStagingReachesLayout(t *testing.T) {
	fixed := "画面右·陈默站在床右侧·前倾朝左·视线钉在林舒脸上；画面左·林舒半坐靠床头板·朝右·视线落在病历夹上"
	refs := []SegmentReference{{Kind: "scene", Name: "病房", Detail: "夜，冷白顶灯"}}
	withStaging := SegmentVideoPrompt(SegmentPromptInput{
		Index: 0, Count: 2, References: refs,
		Shots: []SegmentShot{{Scene: "病房", DurationMs: 3000, ImagePrompt: fixed}},
	})
	header := "本段开场站位（按首镜起幅锁定画面左右与轴线，续接镜沿此不重摆）：\n"
	if !strings.Contains(withStaging, header) {
		t.Fatal("layout chapter must carry the staging header when the opening uses the fixed phrasing")
	}
	for _, line := range segmentOpeningStaging(fixed) {
		if !strings.Contains(withStaging, "· "+line+"\n") {
			t.Fatalf("layout chapter must carry staging line %q", line)
		}
	}
	// 顺序：空间锁定 → 本段开场站位 → 通用呈现说明。
	lock := strings.Index(withStaging, "空间锁定：")
	head := strings.Index(withStaging, header)
	general := strings.Index(withStaging, "按各镜的起幅、动作和机位呈现可见主体")
	if !(lock >= 0 && lock < head && head < general) {
		t.Fatalf("staging block must sit between the space lock and the general note (lock=%d head=%d general=%d)", lock, head, general)
	}

	// 起幅未用固定句式时不追加站位块，布局章退回现状。
	plain := SegmentVideoPrompt(SegmentPromptInput{
		Index: 0, Count: 2, References: refs,
		Shots: []SegmentShot{{Scene: "病房", DurationMs: 3000, ImagePrompt: "雨夜"}},
	})
	if strings.Contains(plain, "本段开场站位") {
		t.Fatal("non-fixed opening must not add a staging block")
	}
	if !strings.Contains(plain, "空间锁定：") || !strings.Contains(plain, "按各镜的起幅、动作和机位呈现可见主体") {
		t.Fatal("layout chapter must keep the space lock and general note when staging is absent")
	}
}
