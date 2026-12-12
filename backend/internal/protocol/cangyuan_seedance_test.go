package protocol

import (
	"reflect"
	"strings"
	"testing"
)

func TestCangyuanSeedanceCreateRequests(t *testing.T) {
	adapter := officialPackageAdapter(t, "cangyuan-seedance-te.yingce-plugin", "cangyuan-seedance-te")
	if !adapter.Metadata().RequiresPublicMediaURLs {
		t.Fatal("expected public media URL transport")
	}
	for _, scenario := range []struct {
		request GenerationRequest
		body    map[string]any
	}{
		{GenerationRequest{Model: "seedance-2.5-TE", Output: OutputOptions{Duration: 5, AspectRatio: "9:16", Resolution: "720P"}}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "duration": float64(5), "aspect_ratio": "9:16", "resolution": "720P"}},
		{GenerationRequest{Model: "seedance-2.5-TE", Output: OutputOptions{Duration: 30, AspectRatio: "1:1", Resolution: "4K"}}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "duration": float64(30), "aspect_ratio": "1:1", "resolution": "4K"}},
		{GenerationRequest{Model: "seedance-2.5-te"}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "resolution": "720P"}},
		// 渠道里配置的其他模型名同样透传，插件不做白名单。
		{GenerationRequest{Model: "seedance-2.0-pro"}, map[string]any{"model": "seedance-2.0-pro", "prompt": "海边的旅人", "resolution": "720P"}},
		{GenerationRequest{Model: "Seedance-2.5-Pro"}, map[string]any{"model": "seedance-2.5-pro", "prompt": "海边的旅人", "resolution": "720P"}},
		// 宿主按模型能力配置下发小写档位，插件归一后发给上游大写。
		{GenerationRequest{Model: "seedance-2.5-TE", Output: OutputOptions{Duration: 6, AspectRatio: "1:1", Resolution: "720p"}}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "duration": float64(6), "aspect_ratio": "1:1", "resolution": "720P"}},
		{GenerationRequest{Model: "seedance-2.5-TE", Output: OutputOptions{Duration: 10, AspectRatio: "16:9", Resolution: "1080p"}}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "duration": float64(10), "aspect_ratio": "16:9", "resolution": "1080P"}},
		{GenerationRequest{Model: "seedance-2.5-TE", Output: OutputOptions{Duration: 12, AspectRatio: "9:16", Resolution: "4k"}}, map[string]any{"model": "seedance-2.5-te", "prompt": "海边的旅人", "duration": float64(12), "aspect_ratio": "9:16", "resolution": "4K"}},
	} {
		request := scenario.request
		request.Prompt = "海边的旅人"
		spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
		if err != nil {
			t.Fatalf("%s: %v", request.Model, err)
		}
		if spec.Method != "POST" || spec.Path != "/v1/videos" || spec.ContentType != "application/json" || spec.Auth.Type != "bearer" || spec.Auth.Field != "apiKey" {
			t.Fatalf("unexpected create operation: %+v", spec)
		}
		if got := manifestTestBody(t, spec); !reflect.DeepEqual(got, scenario.body) {
			t.Fatalf("body = %#v, want %#v", got, scenario.body)
		}
	}
}

func TestCangyuanSeedanceReferenceRequests(t *testing.T) {
	adapter := officialPackageAdapter(t, "cangyuan-seedance-te.yingce-plugin", "cangyuan-seedance-te")
	actor := MediaReference{ID: "actor", Kind: "image", Role: "reference_image", MIMEType: "image/jpeg", URL: "https://cdn.example.org/actor.jpg", Order: 1}
	scene := MediaReference{ID: "scene", Kind: "image", Role: "reference_image", MIMEType: "image/png", URL: "https://cdn.example.org/scene.png", Order: 2}
	clip := MediaReference{Kind: "video", Role: "reference_video", URL: "https://cdn.example.org/clip.mp4"}
	voice := MediaReference{Kind: "audio", Role: "reference_audio", URL: "https://cdn.example.org/voice.mp3"}
	request := GenerationRequest{
		Model: "seedance-2.5-TE", Operation: "reference_to_video", Prompt: "参考图1的旅人走出参考图2的树林",
		Images: []MediaReference{scene, actor}, Videos: []MediaReference{clip}, Audios: []MediaReference{voice},
		Output: OutputOptions{Duration: 15, AspectRatio: "16:9", Resolution: "1080P"},
	}
	spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"model": "seedance-2.5-te", "prompt": request.Prompt, "duration": float64(15), "aspect_ratio": "16:9", "resolution": "1080P",
		"reference_image_urls": []any{actor.URL, scene.URL},
		"reference_videos":     []any{clip.URL},
		"reference_audios":     []any{voice.URL},
	}
	if got := manifestTestBody(t, spec); !reflect.DeepEqual(got, want) {
		t.Fatalf("body = %#v, want %#v", got, want)
	}
	rule := adapter.Metadata().VideoReferences
	if rule == nil {
		t.Fatal("missing drama video reference contract")
	}
	bound, err := rule.Bind(request, &spec)
	if err != nil || !reflect.DeepEqual(bound.Tokens, map[string]string{"actor": "参考图1", "scene": "参考图2"}) {
		t.Fatalf("bound tokens = %v, err = %v", bound.Tokens, err)
	}
}

func TestCangyuanSeedanceRejectsInvalidRequests(t *testing.T) {
	adapter := officialPackageAdapter(t, "cangyuan-seedance-te.yingce-plugin", "cangyuan-seedance-te")
	image := MediaReference{URL: "https://cdn.example.org/image.png", Kind: "image", Role: "reference_image", MIMEType: "image/png"}
	images := func(count int) []MediaReference {
		items := make([]MediaReference, 0, count)
		for index := 0; index < count; index++ {
			item := image
			item.Order = index + 1
			items = append(items, item)
		}
		return items
	}
	videos := func(count int) []MediaReference {
		items := make([]MediaReference, 0, count)
		for index := 0; index < count; index++ {
			items = append(items, MediaReference{URL: "https://cdn.example.org/clip.mp4", Kind: "video", Role: "reference_video"})
		}
		return items
	}
	audios := func(count int) []MediaReference {
		items := make([]MediaReference, 0, count)
		for index := 0; index < count; index++ {
			items = append(items, MediaReference{URL: "https://cdn.example.org/voice.mp3", Kind: "audio", Role: "reference_audio"})
		}
		return items
	}
	base := GenerationRequest{Model: "seedance-2.5-TE", Prompt: "旅人走出树林", Output: OutputOptions{Duration: 10, AspectRatio: "16:9", Resolution: "720P"}}
	for _, scenario := range []struct {
		name   string
		mutate func(*GenerationRequest)
	}{
		{"empty model", func(request *GenerationRequest) { request.Model = "  " }},
		{"empty prompt", func(request *GenerationRequest) { request.Prompt = "  " }},
		{"too many images", func(request *GenerationRequest) { request.Images = images(31) }},
		{"too many videos", func(request *GenerationRequest) { request.Videos = videos(11) }},
		{"too many audios", func(request *GenerationRequest) { request.Audios = audios(11) }},
		{"short duration", func(request *GenerationRequest) { request.Output.Duration = 4 }},
		{"long duration", func(request *GenerationRequest) { request.Output.Duration = 31 }},
		{"unknown resolution", func(request *GenerationRequest) { request.Output.Resolution = "2K" }},
		{"4k with 4:3", func(request *GenerationRequest) {
			request.Output.Resolution = "4K"
			request.Output.AspectRatio = "4:3"
		}},
		{"1080p with 21:9", func(request *GenerationRequest) {
			request.Output.Resolution = "1080P"
			request.Output.AspectRatio = "21:9"
		}},
		{"1080p lowercase with 4:3", func(request *GenerationRequest) {
			request.Output.Resolution = "1080p"
			request.Output.AspectRatio = "4:3"
		}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			request := base
			scenario.mutate(&request)
			_, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
			if err == nil {
				t.Fatal("accepted invalid request")
			}
		})
	}
	for _, accepted := range []GenerationRequest{
		{Model: "seedance-2.5-TE", Prompt: "旅人", Output: OutputOptions{Duration: 5, AspectRatio: "21:9", Resolution: "720P"}},
		{Model: "seedance-2.5-TE", Prompt: "旅人", Output: OutputOptions{Duration: 5, AspectRatio: "21:9", Resolution: "720p"}},
		{Model: "seedance-2.5-TE", Prompt: "旅人", Output: OutputOptions{Resolution: "720P"}},
		{Model: "seedance-2.5-TE", Prompt: "旅人", Images: images(30), Videos: videos(10), Audios: audios(10), Output: OutputOptions{Duration: 30, AspectRatio: "9:16", Resolution: "4K"}},
		// 非文档模型名不做拦截，交给上游决定是否可用。
		{Model: "seedance2.5", Prompt: "旅人", Output: OutputOptions{Duration: 8, AspectRatio: "16:9", Resolution: "1080P"}},
		{Model: "seedance-3.0", Prompt: "旅人", Output: OutputOptions{Resolution: "720P"}},
	} {
		request := accepted
		if _, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request}); err != nil {
			t.Fatalf("rejected valid request (%d images): %v", len(request.Images), err)
		}
	}
}

func TestCangyuanSeedanceAsyncLifecycle(t *testing.T) {
	adapter := officialPackageAdapter(t, "cangyuan-seedance-te.yingce-plugin", "cangyuan-seedance-te")
	if interval := adapter.Metadata().PollIntervalSeconds; interval != 5 {
		t.Fatalf("poll interval = %d seconds, want 5", interval)
	}
	for _, receipt := range []string{`{"id":"clip-1"}`, `{"task_id":"clip-1","status":"queued"}`, `{"data":{"id":"clip-1"}}`} {
		created, err := adapter.ParseCreate(t.Context(), []byte(receipt))
		if err != nil || created.TaskID != "clip-1" || created.Status != StatusPending {
			t.Fatalf("receipt %s: state = %+v, err = %v", receipt, created, err)
		}
	}
	poll := PollContext{TaskID: "clip-1"}
	spec, err := adapter.BuildPoll(t.Context(), poll)
	if err != nil || spec.Method != "GET" || spec.Path != "/v1/videos/clip-1" || spec.Auth.Type != "bearer" || spec.Auth.Field != "apiKey" {
		t.Fatalf("poll = %+v, err = %v", spec, err)
	}
	for _, payload := range []string{
		`{"status":"succeeded","video_url":"https://cdn.example.org/result.mp4"}`,
		`{"status":"completed","data":{"video_url":"https://cdn.example.org/result.mp4"}}`,
		`{"data":{"status":"succeeded","output":{"url":"https://cdn.example.org/result.mp4"}}}`,
	} {
		state, err := adapter.ParsePoll(t.Context(), poll, []byte(payload))
		if err != nil || state.TaskID != poll.TaskID || state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 {
			t.Fatalf("poll %s: state = %+v, err = %v", payload, state, err)
		}
		if video := state.Result.Videos[0]; video.URL != "https://cdn.example.org/result.mp4" || !video.Ephemeral {
			t.Fatalf("poll %s: result video = %+v", payload, video)
		}
	}
	state, err := adapter.ParsePoll(t.Context(), poll, []byte(`{"data":{"status":"failed"},"error":{"message":"内容不合规，已拦截"}}`))
	if err != nil || state.TaskID != poll.TaskID || state.Status != StatusFailed || !strings.Contains(state.Message, "内容不合规") {
		t.Fatalf("failed poll = %+v, err = %v", state, err)
	}
}
