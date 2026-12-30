package protocol

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fySeedanceRequest() GenerationRequest {
	return GenerationRequest{
		Capability: CapabilityVideo, Model: "FY-seedance-2.5-满血", Prompt: "雨后霓虹街道，镜头低机位缓慢前推",
		Duration: 15, AspectRatio: "16:9", Resolution: "2k",
	}
}

func TestFYSeedance25PackageIdentity(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", "fy-seedance-25.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.Metadata.ID != "fy-seedance-25" || pkg.Manifest.Metadata.Name != "ZFZONE VIDEO" {
		t.Fatalf("plugin identity = %#v", pkg.Manifest.Metadata)
	}
	provider := pkg.Manifest.Contributes.Providers[0]
	if provider.Label != "ZFZONE VIDEO" || provider.BaseURL != "https://8ip8.com" || provider.Auth.Type != "bearer" || !provider.RequiresPublicMediaURLs || provider.IdempotentCreate {
		t.Fatalf("provider identity = %#v", provider)
	}
	references := provider.VideoReferences
	if references == nil || references.Layout != "role-images" || references.Token != "@图片{n}" || references.DramaTailFrame != "reference-image" || references.SupportsFirstLastFrame() {
		t.Fatalf("video references = %#v", references)
	}
}

func TestFYSeedance25CreateAndDefaults(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	request := fySeedanceRequest()
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/v1/videos" || create.ContentType != "application/json" {
		t.Fatalf("create = %#v", create)
	}
	body := manifestTestBody(t, create)
	want := map[string]any{
		"model": request.Model, "prompt": request.Prompt, "resolution": "2K",
		"seconds": float64(15), "ratio": "16:9",
	}
	if !reflect.DeepEqual(body, want) {
		t.Fatalf("body = %#v, want %#v", body, want)
	}
	defaults, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{Model: request.Model, Prompt: "a clip"}})
	if err != nil {
		t.Fatal(err)
	}
	want = map[string]any{"model": request.Model, "prompt": "a clip", "resolution": "720p", "ratio": "auto"}
	if got := manifestTestBody(t, defaults); !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults = %#v, want %#v", got, want)
	}
}

func TestFYSeedance25ResolutionAndRatioMapping(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	for _, test := range []struct{ input, want string }{
		{"", "720p"}, {"720p", "720p"}, {"1080p", "1080p"},
		{"2k", "2K"}, {"2K", "2K"}, {"1440p", "2K"},
		{"4k", "4K"}, {"4K", "4K"}, {"2160p", "4K"},
	} {
		t.Run("resolution "+test.input, func(t *testing.T) {
			request := fySeedanceRequest()
			request.Resolution = test.input
			create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if err != nil {
				t.Fatal(err)
			}
			if got := manifestTestBody(t, create)["resolution"]; got != test.want {
				t.Fatalf("resolution = %#v, want %q", got, test.want)
			}
		})
	}
	for _, test := range []struct{ input, want string }{
		{"", "auto"}, {"auto", "auto"}, {"adaptive", "auto"}, {"16:9", "16:9"}, {"9:16", "9:16"},
		{"4:3", "4:3"}, {"3:4", "3:4"}, {"1:1", "1:1"}, {"21:9", "21:9"},
	} {
		t.Run("ratio "+test.input, func(t *testing.T) {
			request := fySeedanceRequest()
			request.AspectRatio = test.input
			create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if err != nil {
				t.Fatal(err)
			}
			if got := manifestTestBody(t, create)["ratio"]; got != test.want {
				t.Fatalf("ratio = %#v, want %q", got, test.want)
			}
		})
	}
}

func TestFYSeedance25ReferencesAndOrdering(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	request := fySeedanceRequest()
	request.Prompt = "以 @图片1 中的主角为主体，复刻 @视频1 的镜头节奏，背景叠加 @音频1 的氛围配乐"
	request.Images = []MediaReference{
		{Kind: "image", URL: "https://cdn.example/second.png", Order: 2},
		{Kind: "image", DataURL: "data:image/png;base64,aW1hZ2U=", Order: 1},
	}
	request.Videos = []MediaReference{{Kind: "video", URL: "https://cdn.example/motion.mp4"}}
	request.Audios = []MediaReference{{Kind: "audio", URL: "https://cdn.example/bgm.mp3"}}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	wantImages := []any{"data:image/png;base64,aW1hZ2U=", "https://cdn.example/second.png"}
	if !reflect.DeepEqual(body["images"], wantImages) {
		t.Fatalf("images = %#v, want %#v", body["images"], wantImages)
	}
	if !reflect.DeepEqual(body["video_refs"], []any{"https://cdn.example/motion.mp4"}) {
		t.Fatalf("video_refs = %#v", body["video_refs"])
	}
	if !reflect.DeepEqual(body["audio_refs"], []any{"https://cdn.example/bgm.mp3"}) {
		t.Fatalf("audio_refs = %#v", body["audio_refs"])
	}

	audioOnly := fySeedanceRequest()
	audioOnly.Images, audioOnly.Videos = nil, nil
	audioOnly.Audios = []MediaReference{{Kind: "audio", URL: "https://cdn.example/voice.mp3"}}
	create, err = adapter.BuildCreate(context.Background(), RequestContext{Request: audioOnly})
	if err != nil {
		t.Fatal(err)
	}
	body = manifestTestBody(t, create)
	if _, exists := body["images"]; exists {
		t.Fatalf("audio-only request should omit images: %#v", body)
	}
	if _, exists := body["video_refs"]; exists {
		t.Fatalf("audio-only request should omit video_refs: %#v", body)
	}
	if !reflect.DeepEqual(body["audio_refs"], []any{"https://cdn.example/voice.mp3"}) {
		t.Fatalf("audio_refs = %#v", body["audio_refs"])
	}
}

func TestFYSeedance25Validation(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	images := func(count int) []MediaReference {
		items := make([]MediaReference, count)
		for index := range items {
			items[index] = MediaReference{Kind: "image", URL: "https://cdn.example/image.png"}
		}
		return items
	}
	videos := func(count int) []MediaReference {
		items := make([]MediaReference, count)
		for index := range items {
			items[index] = MediaReference{Kind: "video", URL: "https://cdn.example/video.mp4"}
		}
		return items
	}
	audios := func(count int) []MediaReference {
		items := make([]MediaReference, count)
		for index := range items {
			items[index] = MediaReference{Kind: "audio", URL: "https://cdn.example/audio.mp3"}
		}
		return items
	}
	tests := []struct {
		name    string
		change  func(*GenerationRequest)
		wantErr bool
	}{
		{"minimum duration", func(r *GenerationRequest) { r.Duration = 5 }, false},
		{"maximum duration", func(r *GenerationRequest) { r.Duration = 30 }, false},
		{"short duration", func(r *GenerationRequest) { r.Duration = 4 }, false},
		{"long duration", func(r *GenerationRequest) { r.Duration = 31 }, false},
		{"very long duration", func(r *GenerationRequest) { r.Duration = 600 }, false},
		{"negative duration", func(r *GenerationRequest) { r.Duration = -1 }, false},
		{"blank prompt", func(r *GenerationRequest) { r.Prompt = " \t\n" }, true},
		{"max unicode prompt", func(r *GenerationRequest) { r.Prompt = strings.Repeat("图", 45000) }, false},
		{"long unicode prompt", func(r *GenerationRequest) { r.Prompt = strings.Repeat("图", 45001) }, false},
		{"blank model", func(r *GenerationRequest) { r.Model = " \t" }, true},
		{"ratio", func(r *GenerationRequest) { r.AspectRatio = "21:9" }, false},
		{"unsupported ratio", func(r *GenerationRequest) { r.AspectRatio = "2:3" }, false},
		{"resolution 1080p", func(r *GenerationRequest) { r.Resolution = "1080p" }, false},
		{"resolution 4k", func(r *GenerationRequest) { r.Resolution = "4k" }, false},
		{"unsupported resolution", func(r *GenerationRequest) { r.Resolution = "480p" }, false},
		{"30 images", func(r *GenerationRequest) { r.Images = images(30) }, false},
		{"31 images", func(r *GenerationRequest) { r.Images = images(31) }, false},
		{"10 videos", func(r *GenerationRequest) { r.Videos = videos(10) }, false},
		{"11 videos", func(r *GenerationRequest) { r.Videos = videos(11) }, false},
		{"10 audios", func(r *GenerationRequest) { r.Audios = audios(10) }, false},
		{"11 audios", func(r *GenerationRequest) { r.Audios = audios(11) }, false},
		{"30 mixed references", func(r *GenerationRequest) { r.Images, r.Videos, r.Audios = images(10), videos(10), audios(10) }, false},
		{"31 mixed references", func(r *GenerationRequest) { r.Images, r.Videos, r.Audios = images(20), videos(10), audios(1) }, false},
		{"reference image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "reference_image", URL: "https://cdn.example/a.png"}}
		}, false},
		{"first frame image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "first_frame", URL: "https://cdn.example/a.png"}}
		}, false},
		{"last frame image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "last_frame", URL: "https://cdn.example/a.png"}}
		}, false},
		{"end frame image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "end_frame", URL: "https://cdn.example/a.png"}}
		}, false},
		{"first frame video", func(r *GenerationRequest) {
			r.Videos = []MediaReference{{Kind: "video", Role: "first_frame", URL: "https://cdn.example/a.mp4"}}
		}, false},
		{"reference audio", func(r *GenerationRequest) {
			r.Audios = []MediaReference{{Kind: "audio", Role: "reference_audio", URL: "https://cdn.example/a.mp3"}}
		}, false},
		{"voice audio", func(r *GenerationRequest) {
			r.Audios = []MediaReference{{Kind: "audio", Role: "reference_voice", URL: "https://cdn.example/a.mp3"}}
		}, false},
		{"wrong audio role", func(r *GenerationRequest) {
			r.Audios = []MediaReference{{Kind: "audio", Role: "reference_image", URL: "https://cdn.example/a.mp3"}}
		}, false},
		{"inline image data url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", DataURL: "data:image/png;base64,aW1hZ2U="}}
		}, false},
		{"public http url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", URL: "http://cdn.example/a.png"}}
		}, true},
		{"private url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", URL: "http://127.0.0.1/a.png"}}
		}, true},
		{"file url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", URL: "file:///tmp/a.png"}}
		}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := fySeedanceRequest()
			test.change(&request)
			_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if (err != nil) != test.wantErr {
				t.Fatalf("BuildCreate() error=%v, wantErr=%v", err, test.wantErr)
			}
		})
	}
}

func TestFYSeedance25LifecycleAndResult(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"task_fy","status":"queued","progress":0}`))
	if err != nil || created.TaskID != "task_fy" || created.Status != StatusPending {
		t.Fatalf("created = %#v, err=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || poll.Method != "GET" || poll.Path != "/v1/videos/task_fy" {
		t.Fatalf("poll = %#v, err=%v", poll, err)
	}
	for _, test := range []struct {
		name, payload string
		status        Status
		message       string
		videoURL      string
	}{
		{"queued", `{"id":"task_fy","status":"queued"}`, StatusPending, "", ""},
		{"in progress", `{"id":"task_fy","status":"in_progress","progress":42}`, StatusProcessing, "", ""},
		{"completed", `{"id":"task_fy","status":"completed","progress":100,"video_url":"https://cdn.example/output.mp4"}`, StatusSucceeded, "", "https://cdn.example/output.mp4"},
		{"completed relative", `{"id":"task_fy","status":"completed","video_url":"/v1/videos/task_fy/content"}`, StatusSucceeded, "", "/v1/videos/task_fy/content"},
		{"failed string", `{"id":"task_fy","status":"failed","error":"内容审核未通过"}`, StatusFailed, "内容审核未通过", ""},
		{"failed object", `{"id":"task_fy","status":"failed","error":{"code":"content_policy","message":"prompt rejected"}}`, StatusFailed, "prompt rejected", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(test.payload))
			if err != nil || state.Status != test.status || state.TaskID != created.TaskID {
				t.Fatalf("state = %#v, err=%v", state, err)
			}
			if test.message != "" && state.Message != test.message {
				t.Fatalf("message = %q, want %q", state.Message, test.message)
			}
			if test.videoURL != "" {
				if state.Result == nil || len(state.Result.Videos) != 1 || state.Result.Videos[0].URL != test.videoURL || !state.Result.Videos[0].Ephemeral {
					t.Fatalf("result = %#v", state.Result)
				}
			}
			if test.status != StatusSucceeded && state.Result != nil {
				t.Fatalf("unexpected result = %#v", state.Result)
			}
		})
	}
	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("binary result contract is missing")
	}
	result, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || result.Method != "GET" || result.Path != "/v1/videos/task_fy/content" || result.Headers["Accept"] != "video/mp4" {
		t.Fatalf("result spec = %#v, err=%v", result, err)
	}
}

func TestFYSeedance25ReferenceBindingUsesSoftTailFrame(t *testing.T) {
	adapter := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	metadata := adapter.Metadata()
	if metadata.VideoReferences == nil || metadata.VideoReferences.DramaTailFrameMode("FY-seedance-2.5-满血") != "reference-image" || metadata.VideoReferences.SupportsFirstLastFrame() {
		t.Fatalf("video references = %#v", metadata.VideoReferences)
	}
	request := GenerationRequest{
		Capability: CapabilityVideo, Model: "FY-seedance-2.5-满血", Prompt: "以参考图0作为本段的开场参考。",
		Images: []MediaReference{{ID: "first-frame", Kind: "image", Role: "reference_image", URL: "https://cdn.example/frame.png"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	bound, err := metadata.VideoReferences.Bind(request, &create)
	if err != nil {
		t.Fatal(err)
	}
	if bound.Tokens["first-frame"] != "@图片1" {
		t.Fatalf("bound tokens = %#v", bound.Tokens)
	}
}
