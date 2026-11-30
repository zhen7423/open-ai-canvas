package protocol

import (
	"context"
	"testing"
)

func TestOfficialPrismSeedanceVideoProfile(t *testing.T) {
	adapter := officialPackageAdapter(t, "prism-seedance.yingce-plugin", "prism-seedance")
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "seedance2.5",
		Prompt:      "一只小猫在窗边看雨，镜头缓慢推进。",
		Duration:    10,
		AspectRatio: "16:9",
		Resolution:  "1080p",
		Extra:       map[string]any{"idempotencyKey": "trace-abc"},
		Images: []MediaReference{
			{URL: "https://assets.example/a.png", Kind: "image"},
			{URL: "https://assets.example/b.png", Kind: "image"},
		},
		Videos: []MediaReference{{URL: "https://assets.example/m.mp4", Kind: "video"}},
		Audios: []MediaReference{{URL: "https://assets.example/r.mp3", Kind: "audio"}},
	}

	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/v1/videos" || create.ContentType != "application/json" {
		t.Fatalf("棱镜 create = %#v", create)
	}
	if got := create.Headers["X-Trace-Id"]; got != "trace-abc" {
		t.Fatalf("棱镜 X-Trace-Id = %q, want %q", got, "trace-abc")
	}
	body := manifestTestBody(t, create)
	if body["model"] != request.Model || body["prompt"] != request.Prompt {
		t.Fatalf("棱镜 create body = %#v", body)
	}
	if body["line"] != "agent_plan" {
		t.Fatalf("棱镜 line default = %#v, want agent_plan", body["line"])
	}
	if body["reference_type"] != "omni" {
		t.Fatalf("棱镜 reference_type default = %#v, want omni", body["reference_type"])
	}
	if body["duration_seconds"] != float64(10) || body["aspect_ratio"] != "16:9" || body["resolution"] != "1080p" {
		t.Fatalf("棱镜 duration/frame fields = %#v", body)
	}
	media, _ := body["reference_media"].([]any)
	if len(media) != 4 {
		t.Fatalf("棱镜 reference_media len = %d (%#v)", len(media), media)
	}
	wantTypes := []string{"image", "image", "video", "audio"}
	wantURLs := []string{
		"https://assets.example/a.png",
		"https://assets.example/b.png",
		"https://assets.example/m.mp4",
		"https://assets.example/r.mp3",
	}
	for index, item := range media {
		entry, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("棱镜 reference_media[%d] = %#v", index, item)
		}
		if entry["type"] != wantTypes[index] || entry["url"] != wantURLs[index] {
			t.Fatalf("棱镜 reference_media[%d] = %#v", index, entry)
		}
		if entry["order"] != float64(index+1) {
			t.Fatalf("棱镜 reference_media[%d] order = %#v, want %d", index, entry["order"], index+1)
		}
	}

	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"seed-task-1","status":"queued"}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "seed-task-1" || created.Status != StatusPending {
		t.Fatalf("棱镜 create result = %#v", created)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil {
		t.Fatal(err)
	}
	if poll.Method != "GET" || poll.Path != "/v1/videos/seed-task-1" {
		t.Fatalf("棱镜 poll = %#v", poll)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"id":"seed-task-1","status":"completed","video_url":"https://api.seed-4k.com/videos/result.mp4"}`))
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 || state.Result.Videos[0].URL != "https://api.seed-4k.com/videos/result.mp4" {
		t.Fatalf("棱镜 poll result = %#v", state)
	}

	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("棱镜 adapter does not expose binary result download")
	}
	result, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil {
		t.Fatal(err)
	}
	if result.Method != "GET" || result.Path != "/v1/videos/seed-task-1/content" || result.Headers["Accept"] != "video/mp4" {
		t.Fatalf("棱镜 result download = %#v", result)
	}

	cancel, err := adapter.BuildCancel(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil {
		t.Fatal(err)
	}
	if cancel.Method != "POST" || cancel.Path != "/v1/videos/seed-task-1/cancel" {
		t.Fatalf("棱镜 cancel = %#v", cancel)
	}
}

func TestOfficialPrismSeedanceLineOverride(t *testing.T) {
	adapter := officialPackageAdapter(t, "prism-seedance.yingce-plugin", "prism-seedance")
	request := GenerationRequest{
		Capability:      CapabilityVideo,
		Model:           "seedance2.0",
		Prompt:          "海边日落",
		Duration:        4,
		AspectRatio:     "9:16",
		Resolution:      "720p",
		ProviderOptions: map[string]map[string]any{"prism-seedance": {"line": "standard", "fps": "60fps"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["line"] != "standard" {
		t.Fatalf("棱镜 line override = %#v, want standard", body["line"])
	}
	if body["fps"] != "60fps" {
		t.Fatalf("棱镜 fps override = %#v, want 60fps", body["fps"])
	}
	if _, ok := body["reference_media"]; ok {
		t.Fatalf("棱镜 pure text request must omit reference_media, got %#v", body["reference_media"])
	}
	if body["aspect_ratio"] != "9:16" || body["resolution"] != "720p" {
		t.Fatalf("棱镜 frame fields = %#v", body)
	}
}

// TestOfficialPrismSeedanceReferenceNumbering 保证短剧参考图编号能落到
// reference_media 里的图片槽位：协议必须声明编号规则，且图片按顺序拿到 参考图N。
func TestOfficialPrismSeedanceReferenceNumbering(t *testing.T) {
	adapter := officialPackageAdapter(t, "prism-seedance.yingce-plugin", "prism-seedance")
	rule := adapter.Metadata().VideoReferences
	if rule == nil {
		t.Fatal("棱镜未声明参考图编号规则")
	}
	if err := rule.CheckNumbering("prism-seedance", "seedance2.5"); err != nil {
		t.Fatalf("CheckNumbering: %v", err)
	}
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "seedance2.5",
		Prompt:     "参考图1 中的人物在海边散步，镜头跟随。",
		Duration:   8,
		Images: []MediaReference{
			{ID: "cast:1", URL: "https://assets.example/a.png", Kind: "image", Role: "reference_image", Order: 1},
			{ID: "cast:2", URL: "https://assets.example/b.png", Kind: "image", Role: "reference_image", Order: 2},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	bound, err := rule.Bind(request, &create)
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if got := bound.Tokens["cast:1"]; got != "参考图1" {
		t.Fatalf("cast:1 token = %q, want 参考图1", got)
	}
	if got := bound.Tokens["cast:2"]; got != "参考图2" {
		t.Fatalf("cast:2 token = %q, want 参考图2", got)
	}
}
