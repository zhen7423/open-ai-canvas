package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

// TestDramaSegmentTailFrameCapabilityAdaptation 锁定渠道能力适配段间衔接（缺陷#4）：
// 不接真首尾帧的渠道（cangyuan-seedance-te，参考图布局强制纯参考图）尾帧必须降级为参考图软承接，
// 并在段提示词里告知一致性差异；支持真首帧的渠道（volcengine-ark-seedance-25）尾帧单独发送时走首帧硬接。
func TestDramaSegmentTailFrameCapabilityAdaptation(t *testing.T) {
	svc, fake := newDramaTestService(t)
	settings := DramaSettings{Models: fakeDramaModels}
	settings.AspectRatio = "16:9"
	settings.VideoContinuity = DramaContinuityTailFrame
	previous := &model.DramaSegment{VideoStatus: model.DramaMediaReady, TailFrameResourceID: fake.resource("usr-drama", "image", "image/png")}
	segment := model.DramaSegment{SegmentIndex: 1, VideoPrompt: "人物起身。"}

	for _, test := range []struct {
		provider, modelKey string
		wantOperation      string
		wantTailAsRef      bool
		wantSoftNote       bool
		wantTailRole       string
	}{
		{"cangyuan-seedance-te", "seedance-2.5-te", "reference_to_video", true, true, "reference_image"},
		{"fy-seedance-25", "FY-seedance-2.5-满血", "reference_to_video", true, true, "reference_image"},
		{"volcengine-ark-seedance-25", "doubao-seedance-2-5-260628", "image_to_video", false, false, "first_frame"},
	} {
		t.Run(test.provider, func(t *testing.T) {
			video := dramaVideoFixture()
			video.GenerateAudio = VideoBooleanConfig{}
			video.Resolutions, video.DefaultResolution = []string{"720p"}, "720p"
			setDramaVideoCapability(t, svc, fake, video)
			if err := fake.db.Model(&model.ChannelModel{}).Where("id = ?", "drama-video").Updates(map[string]any{"protocol": test.provider, "provider_model_key": test.modelKey}).Error; err != nil {
				t.Fatal(err)
			}
			// 只带上一段尾帧、没有其它参考图：TE 仍须软承接，ark 走首帧硬接。
			draft := dramaSegmentDraft{view: DramaSegmentView{DurationMs: 5000}}
			preview, refs, _, err := svc.prepareDramaSegment(settings, draft, segment, previous, nil)
			if err != nil {
				t.Fatal(err)
			}
			if preview.Operation != test.wantOperation || preview.TailFrameAsReference != test.wantTailAsRef || len(refs) != 1 {
				t.Fatalf("tail-only continuation preview=%+v refs=%d", preview, len(refs))
			}
			if tail := refs[0].(map[string]any); tail["role"] != test.wantTailRole {
				t.Fatalf("wrong tail role: %v", tail)
			}
			if got := strings.Contains(preview.Header, dramaTailSoftHandoffNote); got != test.wantSoftNote {
				t.Fatalf("soft-handoff note present=%v want=%v header=%q", got, test.wantSoftNote, preview.Header)
			}
		})
	}
}

// TestDramaVideoProfileSupportsFirstLastFrame 直接校验渠道能力判定：强制纯参考图布局不接真首尾帧，
// 保留角色的布局与未声明合同视为可硬接。
func TestDramaVideoProfileSupportsFirstLastFrame(t *testing.T) {
	svc, fake := newDramaTestService(t)
	for _, test := range []struct {
		provider, modelKey string
		want               bool
	}{
		{"cangyuan-seedance-te", "seedance-2.5-te", false},
		{"fy-seedance-25", "FY-seedance-2.5-满血", false},
		{"volcengine-ark-seedance-25", "doubao-seedance-2-5-260628", true},
		{"dashscope-wan3-video", "wan3.0-video-prime", true},
	} {
		t.Run(test.provider, func(t *testing.T) {
			video := dramaVideoFixture()
			setDramaVideoCapability(t, svc, fake, video)
			if err := fake.db.Model(&model.ChannelModel{}).Where("id = ?", "drama-video").Updates(map[string]any{"protocol": test.provider, "provider_model_key": test.modelKey}).Error; err != nil {
				t.Fatal(err)
			}
			profile, err := svc.dramaVideoProfile(fakeDramaModels.Video)
			if err != nil {
				t.Fatal(err)
			}
			if got := profile.supportsFirstLastFrame(); got != test.want {
				t.Fatalf("supportsFirstLastFrame=%v want=%v", got, test.want)
			}
			// C3 前端渠道能力提示消费目录里的 tailFrameHardChain：须与渠道判定一致，且这些渠道都能尾帧续接。
			option := svc.dramaModelOption(fakeDramaModels.Video, "video", "")
			if option.TailFrameHardChain != test.want {
				t.Fatalf("catalog TailFrameHardChain=%v want=%v", option.TailFrameHardChain, test.want)
			}
			if !option.TailFrameChain {
				t.Fatalf("catalog TailFrameChain should be true for %s", test.provider)
			}
		})
	}
}
