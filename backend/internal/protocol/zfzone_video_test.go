package protocol

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestZFZONEVideoPreviewDefaults(t *testing.T) {
	a := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	for _, m := range []string{"NN-kling-4.5-preview-x", "king-4.5-preview-x", "kling-4.5-preview-x", "nn-kling-4.5-preview-x"} {
		r := GenerationRequest{Capability: CapabilityVideo, Model: m, Prompt: "motion"}
		spec, err := a.BuildCreate(context.Background(), RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b := manifestTestBody(t, spec)
		want := map[string]any{"model": m, "prompt": "motion", "seconds": float64(45), "resolution": "480p", "aspect_ratio": "16:9"}
		if spec.Path != "/v1/videos" || !reflect.DeepEqual(b, want) {
			t.Fatalf("defaults %s: %#v", m, b)
		}
	}
}
func TestZFZONEVideoPreviewImages(t *testing.T) {
	a := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	r := GenerationRequest{Capability: CapabilityVideo, Model: "king-4.5-preview-x", Prompt: "motion", Duration: 45, Resolution: "1080p", AspectRatio: "auto"}
	for _, n := range []int{3, 4, 30, 31, 45, 90} {
		r.Duration = n
		r.Images = []MediaReference{{Role: "reference_image", URL: "https://cdn.example/b.jpg", Order: 2}, {Role: "first_frame", URL: "https://cdn.example/a.png", Order: 1}}
		spec, err := a.BuildCreate(context.Background(), RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b := manifestTestBody(t, spec)
		if len(b) != 6 || b["model"] != r.Model || b["seconds"] != float64(n) || b["resolution"] != "1080p" || b["aspect_ratio"] != "adaptive" || !reflect.DeepEqual(b["images"], []any{"https://cdn.example/a.png", "https://cdn.example/b.jpg"}) {
			t.Fatalf("request %#v", b)
		}
	}
}
func TestZFZONEVideoPreviewPassesOptionsToUpstream(t *testing.T) {
	a := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	images := func(count int) []MediaReference {
		items := make([]MediaReference, count)
		for index := range items {
			items[index] = MediaReference{Kind: "image", URL: "https://cdn.example/a.png"}
		}
		return items
	}
	for _, test := range []struct {
		name   string
		change func(*GenerationRequest)
	}{
		{"negative duration", func(r *GenerationRequest) { r.Duration = -1 }},
		{"resolution 720p", func(r *GenerationRequest) { r.Resolution = "720p" }},
		{"resolution 4k", func(r *GenerationRequest) { r.Resolution = "4k" }},
		{"ratio 2:3", func(r *GenerationRequest) { r.AspectRatio = "2:3" }},
		{"long prompt", func(r *GenerationRequest) { r.Prompt = strings.Repeat("图", 10001) }},
		{"7 images", func(r *GenerationRequest) { r.Images = images(7) }},
		{"video reference", func(r *GenerationRequest) { r.Videos = []MediaReference{{Kind: "video", URL: "https://cdn.example/a.mp4"}} }},
		{"audio reference", func(r *GenerationRequest) { r.Audios = []MediaReference{{Kind: "audio", URL: "https://cdn.example/a.mp3"}} }},
		{"last frame", func(r *GenerationRequest) {
			r.Images = []MediaReference{{Kind: "image", Role: "last_frame", URL: "https://cdn.example/a.png"}}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := GenerationRequest{Capability: CapabilityVideo, Model: "NN-kling-4.5-preview-x", Prompt: "a clip"}
			test.change(&r)
			if _, err := a.BuildCreate(context.Background(), RequestContext{Request: r}); err != nil {
				t.Fatalf("BuildCreate() error=%v", err)
			}
		})
	}
}
func TestZFZONEVideoPreviewRejectsUnreachableMedia(t *testing.T) {
	a := officialPackageAdapter(t, "fy-seedance-25.yingce-plugin", "fy-seedance-25")
	for _, r := range []GenerationRequest{
		{Images: []MediaReference{{Kind: "image", URL: "http://cdn.example/a.png"}}},
		{Videos: []MediaReference{{Kind: "video", URL: "file:///tmp/a.mp4"}}},
		{Audios: []MediaReference{{Kind: "audio", URL: "http://127.0.0.1/a.mp3"}}},
	} {
		r.Model = "NN-kling-4.5-preview-x"
		r.Prompt = "a clip"
		if _, err := a.BuildCreate(context.Background(), RequestContext{Request: r}); err == nil {
			t.Errorf("accepted unreachable media images=%v videos=%v audios=%v", r.Images, r.Videos, r.Audios)
		}
	}
}
