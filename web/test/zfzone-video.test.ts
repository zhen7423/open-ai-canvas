import assert from "node:assert/strict";
import test from "node:test";
import { officialVideoCapabilityPreset } from "../src/lib/model-capabilities.ts";

for (const model of ["NN-kling-4.5-preview-x", "king-4.5-preview-x", "kling-4.5-preview-x", "nn-kling-4.5-preview-x"]) {
    test(model + " selects the 45 second ZFZONE VIDEO profile", () => {
        const video = officialVideoCapabilityPreset("fy-seedance-25", model)!;
        assert.deepEqual(video.duration, { selection: "range", min: 4, max: 45, step: 1, default: 45 });
        assert.deepEqual(video.resolutions, ["480p", "1080p"]);
        assert.equal(video.references.maxImages, 6);
        assert.equal(video.references.maxVideos, 0);
        assert.equal(video.references.maxAudios, 0);
    });
}

test("Seedance retains its own limits", () => {
    const video = officialVideoCapabilityPreset("fy-seedance-25", "Seedance-2.5-MXTH")!;
    assert.equal(video.duration.max, 30);
    assert.equal(video.references.maxVideos, 10);
    assert.equal(video.defaultResolution, "720p");
});
