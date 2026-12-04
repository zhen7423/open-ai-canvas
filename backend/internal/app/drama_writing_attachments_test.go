package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/production"
)

func TestSegmentWriterUsesNamesForOrdinaryAttachments(t *testing.T) {
	input := production.SegmentPromptInput{References: []production.SegmentReference{
		{Label: "参考图1", Kind: "character", Name: "林夏·雨衣"},
		{Label: "参考图2", Kind: "image", Name: "站台夜景"},
		{Label: "参考图3", Kind: "prop", Name: "怀表"},
	}}
	request := DramaSegmentRequest{ReferenceAttachmentsOnly: true, References: []DramaSegmentReference{
		{Label: "参考图1", Sent: true}, {Label: "参考图2", Sent: true}, {Label: "参考图3"},
	}}
	constrained := segmentPromptInputWithAvailableReferences(input, request)
	prompt := production.SegmentWriterPrompt(constrained, "", nil)
	for _, want := range []string{"随段附图的资产有林夏·雨衣、站台夜景", "随段附图：站台夜景", "林夏·雨衣。外貌、服装与发型以参考图为准", "本段文字写明的伤势、血迹、汗湿、脏污、衣物破损与持物优先于参考图，逐镜延续不得复原", "怀表。外形与材质按文字设定保持一致；破损、沾污、开合与归属逐镜延续不得复原"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("writing prompt is missing %q", want)
		}
	}
	for _, unwanted := range []string{"参考图1", "参考图2", "参考图3", "名称（参考图N）", "本段不会附带参考图"} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("writing prompt contains %q", unwanted)
		}
	}
	request.ReferenceAttachmentsOnly = false
	numbered := segmentPromptInputWithAvailableReferences(input, request)
	if numbered.References[0].Label != "参考图1" || numbered.References[0].AttachmentOnly || numbered.References[2].Label != "" {
		t.Fatalf("numbered preview reused plain-attachment state: %+v", numbered.References)
	}
}
