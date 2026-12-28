package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/protocol"
)

func TestMidjourneyImagineAdmissionAndWorker(t *testing.T) {
	for _, id := range []string{"zfzone-midjourney", "anymodelx-midjourney"} {
		t.Run(id, func(t *testing.T) {
			profile := &ImageCapabilityConfig{MaxOutputs: 1, Size: ImageSizeConfig{Parameter: "none"}, Parameters: []protocol.ImageParameter{
				{Name: "version", Type: "string", Default: "auto"}, {Name: "mjQuality", Type: "string"}, {Name: "imageResolution", Type: "string", Default: "1k"},
			}}
			input := canvasGenerationInput{Mode: "image", Prompt: "茶杯。—ＶＥＲＳＩＯＮ　７ --aspect １６：９", Config: providerConfig{
				InterfaceType: id, ImageParameters: map[string]any{"version": "9", "mjQuality": "0.25"}, CapabilityConfig: &ModelCapabilityConfig{Image: profile},
			}}
			raw := map[string]any{"config": map[string]any{}}
			if err := validateImageTaskWithResolvedSize(raw, &input, profile); err != nil {
				t.Fatal(err)
			}
			if err := validateResolvedImageCapability(&input); err != nil {
				t.Fatal(err)
			}
			if got := protocolRequestFromInput(input).Prompt; got != "茶杯。 --version 7 --aspect 16:9" {
				t.Fatalf("outbound prompt = %q", got)
			}
			input.Prompt = "sky --v 9"
			if err := validateImageTaskWithResolvedSize(raw, &input, profile); err == nil {
				t.Fatal("admission accepted V9 quality")
			}
			if err := validateResolvedImageCapability(&input); err == nil {
				t.Fatal("worker accepted V9 quality")
			}
			input.Config.InterfaceType = "cangyuan-midjourney-v7"
			input.Prompt = "sky —ＨＤ"
			if err := validateImageTask(profile, input); err != nil || protocolRequestFromInput(input).Prompt != input.Prompt {
				t.Fatalf("unrelated adapter affected: %v", err)
			}
		})
	}
}

func TestMidjourneyImagineCombinations(t *testing.T) {
	for _, tc := range []struct {
		prompt, tier string
		fields       map[string]any
		invalid      bool
	}{
		{"sky --v 9 --hd --ar 1:4 --raw --style raw", "2k", nil, false},
		{"sky --style raw --sref https://example.com/a.png 123 --sw 0 --sv 4 --seed 4294967295", "1k", nil, false},
		{"sky --niji 8 --hd", "2K", map[string]any{"version": "7"}, false},
		{"sky --v 8.1 --exp 0 --ar 14:1 --profile x-1", "1k", nil, false},
		{"sky --v 7 --quality 0.5 --s 0", "1k", map[string]any{"stylize": 50, "tile": true, "exp": 100}, false},
		{"sky --sref random", "1k", map[string]any{"styleVersion": "6", "styleWeight": 0}, false},
		{"sky --v 7", "2k", nil, true},
		{"sky --niji 7", "2k", nil, true},
		{"sky --sd", "2k", nil, true},
		{"sky --hd --sd", "2k", nil, true},
		{"sky --ar 5:1", "2k", nil, true},
		{"sky --ar 1:15", "1k", nil, true},
		{"sky --q 1", "1k", nil, true},
		{"sky --v 7 --quality 2", "1k", nil, true},
		{"sky --niji 8", "1k", map[string]any{"exp": 0}, true},
		{"sky", "1k", map[string]any{"styleWeight": 100}, true},
		{"sky", "1k", map[string]any{"styleReference": "https://localhost/style.png"}, true},
		{"sky", "1k", map[string]any{"profile": "abc --thinking"}, true},
		{"sky", "1k", map[string]any{"negativePrompt": "text—ＨＤ"}, true},
		{"sky", "1k", map[string]any{"imageWeight": 0}, true},
	} {
		err := validateMidjourneyImagine(canvasGenerationInput{Prompt: tc.prompt, Config: providerConfig{ImageResolution: tc.tier, ImageParameters: tc.fields}})
		if (err != nil) != tc.invalid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	for _, suffix := range []string{" --v 9 --niji 8", " --v 6", " --HD", "— ＨＤ", "－-ＴＨＩＮＫＩＮＧ 0", " --draft", " --turbo", " --fast", " --relax", " --repeat 3", " --r 2", " --video", " --cref x", " --cw 3", " --oref x", " --ow 55", " --stop 10", " {red,blue}", "::2", " --ar 2:0", " --aspect 1:1 --ar 1:1", " --sv 4", " --sref file:///a.png", " --sref https://a.example.com/a?sig=secret", " --s 1 --stylize 2", " --seed 4294967296", " --exp 101"} {
		if err := validateMidjourneyImagine(canvasGenerationInput{Prompt: "sky" + suffix}); err == nil {
			t.Errorf("accepted %q", suffix)
		}
	}
}

func TestMidjourneyImagineLimits(t *testing.T) {
	input := canvasGenerationInput{Prompt: strings.Repeat("🌳", 2997), Config: providerConfig{ImageParameters: map[string]any{"version": "9"}}}
	if err := validateMidjourneyImagine(input); err != nil {
		t.Fatal(err)
	}
	input.Config.ImageParameters["tile"] = true
	if err := validateMidjourneyImagine(input); err == nil {
		t.Fatal("ignored V9 suffix length")
	}
	input.Config = providerConfig{}
	input.Prompt = strings.Repeat("x", 9993)
	if err := validateMidjourneyImagine(input); err == nil {
		t.Fatal("ignored implicit --v 8.2")
	}
	input.Prompt = "--ar 3:2"
	if err := validateMidjourneyImagine(input); err == nil {
		t.Fatal("accepted empty description")
	}
	input.Prompt = "sky --iw 1.2"
	input.ReferenceImages = []providerMedia{{Bytes: 1024, MimeType: "image/png"}}
	if err := validateMidjourneyImagine(input); err != nil {
		t.Fatal(err)
	}
	input.ReferenceImages = []providerMedia{{Bytes: 3 << 20}, {Bytes: 3 << 20}}
	if err := validateMidjourneyImagine(input); err == nil {
		t.Fatal("ignored base64 prefixes")
	}
	input.ReferenceImages = make([]providerMedia, 5)
	if err := validateMidjourneyImagine(input); err == nil {
		t.Fatal("accepted five references")
	}
	for _, name := range []string{"imageWeight", "styleWeight", "styleVersion", "mjQuality", "exp"} {
		profile := &ImageCapabilityConfig{Parameters: []protocol.ImageParameter{{Name: name, Default: 0}}}
		if err := validateMJDefaults(profile); err == nil {
			t.Errorf("accepted conditional default %s", name)
		}
	}
}
