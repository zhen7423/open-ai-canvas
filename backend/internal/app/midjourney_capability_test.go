package app

import (
	"encoding/json"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

func TestMidjourneyCapabilityRoundTrip(t *testing.T) {
	for _, id := range []string{"zfzone-midjourney", "anymodelx-midjourney", "openai-image"} {
		t.Run(id, func(t *testing.T) {
			profile := DefaultImageCapabilityConfig(id, "midjourney")
			if profile.MidjourneyEnabled {
				t.Fatal("MJ must be opt-in")
			}
			profile.Parameters = []protocol.ImageParameter{{Name: "version", Label: "MJ 版本", Type: "string", Binding: "providerOptions." + id + ".version", Values: []any{"auto", "7"}, Default: "auto"}}
			for _, enabled := range []bool{true, false} {
				profile.MidjourneyEnabled = enabled
				config, err := NormalizeModelCapabilityConfig("image", id, &ModelCapabilityConfig{Image: profile})
				if err != nil {
					t.Fatal(err)
				}
				data, err := json.Marshal(config)
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := normalizedChannelModelCapability(&model.ChannelModel{Capability: "image", Protocol: model.ChannelInterfaceType(id), CapabilityConfigJSON: string(data)})
				want := enabled && id != "openai-image"
				if err != nil || loaded == nil || loaded.Image == nil || loaded.Image.MidjourneyEnabled != want {
					t.Fatalf("round trip enabled=%v: %+v, %v", enabled, loaded, err)
				}
			}
		})
	}
}
