package protocol

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func kling45DealXRequest() GenerationRequest {
	return GenerationRequest{
		Capability: CapabilityVideo, Model: "kling4.5-deal-x", Prompt: "镜头缓慢推近，柔和的自然光映照画面。",
		Duration: 5, AspectRatio: "16:9", Resolution: "480p",
	}
}

func TestKling45DealXPackageIdentity(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", "kling45-deal-x.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.Metadata.ID != "kling45-deal-x" || pkg.Manifest.Metadata.Name != "Kling 4.5 Deal X" {
		t.Fatalf("plugin identity = %#v", pkg.Manifest.Metadata)
	}
	provider := pkg.Manifest.Contributes.Providers[0]
	if provider.Label != "Kling 4.5 Deal X" || provider.BaseURL != "https://yuxibox.xyz" || provider.Auth.Type != "bearer" || !provider.RequiresPublicMediaURLs || provider.IdempotentCreate {
		t.Fatalf("provider identity = %#v", provider)
	}
	references := provider.VideoReferences
	if references == nil || references.Layout != "role-images" || references.Token != "@图片{n}" || references.DramaTailFrame != "reference-image" || references.SupportsFirstLastFrame() {
		t.Fatalf("video references = %#v", references)
	}
}

func TestKling45DealXCreateAndDefaults(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	request := kling45DealXRequest()
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/v1/videos" || create.ContentType != "application/json" {
		t.Fatalf("create = %#v", create)
	}
	want := map[string]any{
		"model": request.Model, "prompt": request.Prompt, "resolution": "480p",
		"seconds": float64(5), "ratio": "16:9",
	}
	if !reflect.DeepEqual(manifestTestBody(t, create), want) {
		t.Fatalf("body = %#v, want %#v", manifestTestBody(t, create), want)
	}
	defaults, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{Model: request.Model, Prompt: "a clip"}})
	if err != nil {
		t.Fatal(err)
	}
	want = map[string]any{"model": request.Model, "prompt": "a clip", "resolution": "480p", "ratio": "16:9"}
	if got := manifestTestBody(t, defaults); !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults = %#v, want %#v", got, want)
	}
}

func TestKling45DealXRatioMapping(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	for _, test := range []struct{ input, want string }{
		{"", "16:9"}, {"16:9", "16:9"}, {"9:16", "9:16"}, {"4:3", "4:3"}, {"3:4", "3:4"}, {"1:1", "1:1"},
	} {
		t.Run("ratio "+test.input, func(t *testing.T) {
			request := kling45DealXRequest()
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

func TestKling45DealXReferencesAndOrdering(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	request := kling45DealXRequest()
	request.Images = []MediaReference{
		{Kind: "image", URL: "http://cdn.example/second.png", Order: 2},
		{Kind: "image", URL: "http://cdn.example/first.png", Order: 1},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	want := []any{"http://cdn.example/first.png", "http://cdn.example/second.png"}
	if !reflect.DeepEqual(body["images"], want) {
		t.Fatalf("images = %#v, want %#v", body["images"], want)
	}
	if _, exists := body["videos"]; exists {
		t.Fatalf("unexpected videos field: %#v", body)
	}
	if _, exists := body["audios"]; exists {
		t.Fatalf("unexpected audios field: %#v", body)
	}
}

func TestKling45DealXValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	images := func(count int) []MediaReference {
		items := make([]MediaReference, count)
		for index := range items {
			items[index] = MediaReference{Kind: "image", URL: "https://cdn.example/image.png"}
		}
		return items
	}
	tests := []struct {
		name    string
		change  func(*GenerationRequest)
		wantErr bool
	}{
		{"minimum duration", func(r *GenerationRequest) { r.Duration = 4 }, false},
		{"maximum duration", func(r *GenerationRequest) { r.Duration = 45 }, false},
		{"short duration", func(r *GenerationRequest) { r.Duration = 3 }, true},
		{"long duration", func(r *GenerationRequest) { r.Duration = 46 }, true},
		{"negative duration", func(r *GenerationRequest) { r.Duration = -1 }, true},
		{"blank prompt", func(r *GenerationRequest) { r.Prompt = " \t\n" }, true},
		{"blank model", func(r *GenerationRequest) { r.Model = " \t" }, true},
		{"ratio 16:9", func(r *GenerationRequest) { r.AspectRatio = "16:9" }, false},
		{"ratio 9:16", func(r *GenerationRequest) { r.AspectRatio = "9:16" }, false},
		{"unsupported ratio", func(r *GenerationRequest) { r.AspectRatio = "21:9" }, true},
		{"resolution 480p", func(r *GenerationRequest) { r.Resolution = "480p" }, false},
		{"unsupported resolution", func(r *GenerationRequest) { r.Resolution = "1080p" }, true},
		{"6 images", func(r *GenerationRequest) { r.Images = images(6) }, false},
		{"7 images", func(r *GenerationRequest) { r.Images = images(7) }, true},
		{"reference video", func(r *GenerationRequest) {
			r.Videos = []MediaReference{{Kind: "video", URL: "https://cdn.example/a.mp4"}}
		}, true},
		{"reference audio", func(r *GenerationRequest) {
			r.Audios = []MediaReference{{Kind: "audio", URL: "https://cdn.example/a.mp3"}}
		}, true},
		{"reference image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "reference_image", URL: "https://cdn.example/a.png"}}
		}, false},
		{"first frame image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "first_frame", URL: "https://cdn.example/a.png"}}
		}, false},
		{"last frame image", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "last_frame", URL: "https://cdn.example/a.png"}}
		}, true},
		{"inline image data url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", DataURL: "data:image/png;base64,aW1hZ2U="}}
		}, false},
		{"private url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", URL: "http://127.0.0.1/a.png"}}
		}, true},
		{"file url", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", URL: "file:///tmp/a.png"}}
		}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := kling45DealXRequest()
			test.change(&request)
			_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if (err != nil) != test.wantErr {
				t.Fatalf("BuildCreate() error=%v, wantErr=%v", err, test.wantErr)
			}
		})
	}
}

func TestKling45DealXLifecycle(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"task_example","object":"video","model":"kling4.5-deal-x","status":"queued"}`))
	if err != nil || created.TaskID != "task_example" || created.Status != StatusPending {
		t.Fatalf("created = %#v, err=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || poll.Method != "GET" || poll.Path != "/v1/videos/task_example" {
		t.Fatalf("poll = %#v, err=%v", poll, err)
	}
	for _, test := range []struct {
		name, payload string
		status        Status
		message       string
		videoURL      string
	}{
		{"queued", `{"id":"task_example","status":"queued"}`, StatusPending, "", ""},
		{"in progress", `{"id":"task_example","status":"in_progress","progress":42}`, StatusProcessing, "", ""},
		{"completed", `{"id":"task_example","status":"completed","video_url":"https://cdn.example/output.mp4"}`, StatusSucceeded, "", "https://cdn.example/output.mp4"},
		{"failed string", `{"id":"task_example","status":"failed","error":"内容审核未通过"}`, StatusFailed, "内容审核未通过", ""},
		{"failed object", `{"id":"task_example","status":"failed","error":{"code":"content_policy","message":"prompt rejected"}}`, StatusFailed, "prompt rejected", ""},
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
}

func TestKling45DealXReferenceBindingUsesSoftTailFrame(t *testing.T) {
	adapter := officialPackageAdapter(t, "kling45-deal-x.yingce-plugin", "kling45-deal-x")
	metadata := adapter.Metadata()
	if metadata.VideoReferences == nil || metadata.VideoReferences.DramaTailFrameMode("kling4.5-deal-x") != "reference-image" || metadata.VideoReferences.SupportsFirstLastFrame() {
		t.Fatalf("video references = %#v", metadata.VideoReferences)
	}
	request := GenerationRequest{
		Capability: CapabilityVideo, Model: "kling4.5-deal-x", Prompt: "以参考图0作为本段的开场参考。",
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
