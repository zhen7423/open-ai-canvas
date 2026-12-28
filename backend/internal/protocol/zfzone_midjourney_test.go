package protocol

import (
	"context"
	"strings"
	"testing"
)

func TestZFZONECreate(t *testing.T) {
	a := officialPackageAdapter(t, "zfzone-midjourney.yingce-plugin", "zfzone-midjourney")
	for _, m := range []string{"mj-fast", "mj-relax"} {
		r := GenerationRequest{Capability: CapabilityImage, Model: m, Prompt: "landscape"}
		spec, err := a.BuildCreate(context.Background(), RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b := manifestTestBody(t, spec)
		if spec.Path != "/v1/midjourney/tasks" || len(b) != 3 || b["prompt"] != "landscape" || b["n"] != float64(1) || b["model"] != m {
			t.Fatalf("default: %#v", b)
		}
		r.Images = []MediaReference{{Order: 2, URL: "https://example.com/b.jpg"}, {Order: 1, URL: "https://example.com/a.png"}}
		r.ImageParameters = map[string]any{"size": "16:9", "imageResolution": "2k", "version": "niji 8", "seed": 0, "stylize": 250, "raw": true, "count": 1}
		spec, err = a.BuildCreate(context.Background(), RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b = manifestTestBody(t, spec)
		if len(b) != 4 || b["prompt"] != "landscape --niji 8 --ar 16:9 --hd --raw --s 250 --seed 0" || b["images"].([]any)[0] != "https://example.com/a.png" {
			t.Fatalf("references: %#v", b)
		}
		r.Prompt = "landscape --version 8.2 --aspect 3:2 --hd --raw --stylize 20 --seed 1"
		spec, err = a.BuildCreate(context.Background(), RequestContext{Request: r})
		if err != nil || manifestTestBody(t, spec)["prompt"] != r.Prompt {
			t.Fatalf("manual overrides: %#v, %v", spec, err)
		}
	}
}
func TestZFZONEReject(t *testing.T) {
	a := officialPackageAdapter(t, "zfzone-midjourney.yingce-plugin", "zfzone-midjourney")
	for _, r := range []GenerationRequest{
		{Model: "mj-fast", Prompt: "sky --hd", Resolution: "1k"},
		{Model: "mj-fast", Prompt: "sky --sd", Resolution: "2k"},
		{Model: "mj-fast", Prompt: "sky --v 7", Resolution: "2k"},
		{Model: "mj-fast", Prompt: "sky", ImageCount: 4},
		{Model: "mj-fast", Prompt: "sky", Images: make([]MediaReference, 5)},
		{Model: "mj-fast", Prompt: "sky", Images: []MediaReference{{Role: "mask", URL: "https://example.com/a.jpg"}}},
		{Model: "midjourney", Prompt: "sky"},
	} {
		if _, err := a.BuildCreate(context.Background(), RequestContext{Request: r}); err == nil {
			t.Errorf("accepted %#v", r)
		}
	}
}
func TestZFZONEPoll(t *testing.T) {
	ctx := context.Background()
	a := officialPackageAdapter(t, "zfzone-midjourney.yingce-plugin", "zfzone-midjourney")
	first, err := a.ParseCreate(ctx, []byte(`{"id":"job-1","status":"NOT_START","data":[]}`))
	if err != nil || first.TaskID != "job-1" || first.Status != StatusPending {
		t.Fatalf("create %#v %v", first, err)
	}
	q := PollContext{TaskID: "job-1"}
	poll, err := a.BuildPoll(ctx, q)
	if err != nil || poll.Path != "/v1/midjourney/tasks/job-1" {
		t.Fatalf("poll %#v %v", poll, err)
	}
	for _, status := range []string{"FAILURE", "REQUIRES_REVIEW"} {
		res, err := a.ParsePoll(ctx, q, []byte(`{"status":"`+status+`","error":"failed"}`))
		if err != nil || res.Status != StatusFailed || (status == "REQUIRES_REVIEW" && !strings.Contains(res.Message, status)) {
			t.Fatalf("failure %#v %v", res, err)
		}
	}
	res, err := a.ParsePoll(ctx, q, []byte(`{"status":"SUCCESS","data":[{"url":"https://example.com/1"},{"url":"https://example.com/2"},{"url":"https://example.com/3"},{"url":"https://example.com/4"}]}`))
	if err != nil || res.Status != StatusSucceeded || res.Result == nil || len(res.Result.Images) != 4 || !res.Result.Images[0].Ephemeral {
		t.Fatalf("success %#v %v", res, err)
	}
	res, err = a.ParsePoll(ctx, q, []byte(`{"status":"SUCCESS","data":[{"url":"https://example.com/grid"}]}`))
	if err != nil || res.Status != StatusFailed {
		t.Fatalf("grid %#v %v", res, err)
	}
}
