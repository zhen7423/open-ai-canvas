package app

import (
	"testing"

	"yingce/backend/internal/production"
)

// 新作品默认必须与前端创建页/制作设置面板的显示一致：尾帧续接 + 按稿出声。
// 显式选择与平台推荐预设（scene_tail/on_set）不被默认值覆盖；旧作品仍走 legacy 预填。
func TestDramaCreationDefaultsMatchUI(t *testing.T) {
	svc, _ := newDramaTestService(t)
	chapters := []DramaChapterInput{{Title: "第一章", Text: "正文"}}
	fresh, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "默认", Settings: DramaSettings{Models: fakeDramaModels, MediaMode: DramaMediaManual}, Chapters: chapters})
	if err != nil {
		t.Fatal(err)
	}
	settings := fresh.Production.Settings
	if settings.VideoContinuity != DramaContinuityTailFrame || settings.SoundMode != production.SoundAsWritten {
		t.Fatalf("new project defaults: continuity=%q sound=%q, want tail_frame/as_written", settings.VideoContinuity, settings.SoundMode)
	}

	explicit, err := svc.CreateDrama("usr-drama", CreateDramaRequest{Name: "显式", Settings: DramaSettings{Models: fakeDramaModels, MediaMode: DramaMediaManual, VideoContinuity: DramaContinuityScene, SoundMode: production.SoundOnSet}, Chapters: chapters})
	if err != nil {
		t.Fatal(err)
	}
	if explicit.Production.Settings.VideoContinuity != DramaContinuityScene || explicit.Production.Settings.SoundMode != production.SoundOnSet {
		t.Fatalf("explicit choices overridden: %+v", explicit.Production.Settings)
	}

	presetReq := defaultDramaSettingsPreset().NewCreationRequest()
	presetReq.Name = "推荐预设"
	presetReq.Settings.Models = fakeDramaModels
	presetReq.Settings.MediaMode = DramaMediaManual
	presetReq.Chapters = chapters
	preset, err := svc.CreateDrama("usr-drama", presetReq)
	if err != nil {
		t.Fatal(err)
	}
	if preset.Production.Settings.VideoContinuity != DramaContinuityScene || preset.Production.Settings.SoundMode != production.SoundOnSet {
		t.Fatalf("curated preset overridden: %+v", preset.Production.Settings)
	}

	// 旧作品（设置早于这些字段）读取时仍按 legacy 预填：as_written + rapid/fixed/dense/camera3 + 尾帧续接。
	old := parseDramaSettings(`{}`)
	if old.SoundMode != production.SoundAsWritten || old.VideoContinuity != DramaContinuityTailFrame ||
		old.Storyboard.Pacing != production.PacingRapid || old.Storyboard.SegmentMode != production.SegmentFixed ||
		old.Storyboard.Dialogue != production.DialogueDense || old.Storyboard.CameraMotion != 3 {
		t.Fatalf("legacy fallback changed: %+v", old)
	}
}
