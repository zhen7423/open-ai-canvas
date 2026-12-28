package protocol

import (
	"context"
	"testing"
)

func TestAnyModelXNative(t *testing.T) {
	a := officialPackageAdapter(t, "anymodelx-midjourney.yingce-plugin", "anymodelx-midjourney")
	ctx := context.Background()
	for model, mode := range map[string]string{"mj-fast": "fast", "mj-relax": "relax", "midjourney": "relax"} {
		r := GenerationRequest{Capability: CapabilityImage, Model: model, Prompt: "sky"}
		spec, err := a.BuildCreate(ctx, RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b := manifestTestBody(t, spec)
		if spec.Path != "/v1/midjourney/tasks" || len(b) != 3 || b["prompt"] != "sky" || b["model"] != "midjourney" || b["mode"] != mode {
			t.Fatalf("%s: %#v", model, b)
		}
		r.Images = []MediaReference{{Order: 2, URL: "https://example.com/b.png"}, {Order: 1, URL: "https://example.com/a.png"}}
		spec, err = a.BuildCreate(ctx, RequestContext{Request: r})
		if err != nil {
			t.Fatal(err)
		}
		b = manifestTestBody(t, spec)
		if len(b) != 4 || b["base64Array"].([]any)[0] != "https://example.com/a.png" {
			t.Fatalf("unexpected reference mapping: %#v", b)
		}
	}
	poll, err := a.BuildPoll(ctx, PollContext{TaskID: "job-42"})
	if err != nil || poll.Path != "/v1/midjourney/tasks/job-42" || len(poll.Query["split"]) != 1 || poll.Query["split"][0] != "1" {
		t.Fatalf("native split poll %#v %v", poll, err)
	}
}

func TestAnyModelXImagineParameters(t *testing.T) {
	for _, id := range []string{"zfzone-midjourney", "anymodelx-midjourney"} {
		t.Run(id, func(t *testing.T) {
			a := officialPackageAdapter(t, id+".yingce-plugin", id)
			check := func(prompt string, opts map[string]any, want string) {
				t.Helper()
				r := GenerationRequest{Capability: CapabilityImage, Model: "mj-fast", Prompt: prompt, ImageParameters: opts}
				spec, err := a.BuildCreate(context.Background(), RequestContext{Request: r})
				if want == "" {
					if err == nil {
						t.Fatalf("accepted %s %#v", prompt, opts)
					}
					return
				}
				if err != nil {
					t.Fatalf("%s: %v", prompt, err)
				}
				if got := manifestTestBody(t, spec)["prompt"]; got != want {
					t.Fatalf("got %q want %q", got, want)
				}
			}
			check("sky", map[string]any{"version": "9", "imageResolution": "2k"}, "sky --v 9 --hd")
			check("sky --version 9", map[string]any{"version": "7", "imageResolution": "2k"}, "sky --version 9 --hd")
			opts := map[string]any{"version": "7", "mjQuality": "0.5", "tile": true, "exp": 0, "styleReference": "345", "styleVersion": "4", "profile": "alpha", "negativePrompt": "text"}
			check("sky", opts, "sky --v 7 --sref 345 --q 0.5 --tile --exp 0 --sv 4 --p alpha --no text")
			manual := "sky --version 7 --quality 0.25 --tile --exp 80 --sref 123 --sv 6 --profile beta --no water"
			check(manual, opts, manual)
			check("sky", map[string]any{"tile": false, "exp": 100}, "sky --exp 100")
			for _, p := range []string{"--v 9 --draft", "--thinking 1", "--v 7 --q 2", "--v 7 --q 1.5", "--v 6.1", "{red,blue}", "--quality 1", "--niji 8 --exp 2", "--oref x", "--stop 20", "--fast"} {
				check("sky "+p, nil, "")
			}
			check("sky", map[string]any{"profile": "abc --thinking"}, "")
			check("sky", map[string]any{"version": "9", "exp": 1}, "")
			check("sky", map[string]any{"version": "8.2", "mjQuality": "1"}, "")
		})
	}
}
