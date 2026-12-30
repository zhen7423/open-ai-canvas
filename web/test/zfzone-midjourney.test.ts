import assert from "node:assert/strict";
import test from "node:test";
import { defaultModelCapabilityConfig } from "../src/lib/model-capabilities.ts";

for (const model of ["mj-fast", "mj-relax"]) {
    test("ZFZONE " + model + " offers one group and two price tiers", () => {
        const image = defaultModelCapabilityConfig("zfzone-midjourney", model).image!;
        assert.equal(image.references.maxImages, 4);
        assert.equal(image.references.maskSupported, false);
        assert.equal(image.maxOutputs, 1);
        assert.equal(image.resolution.default, "1k");
        assert.deepEqual(image.resolution.values, ["1k", "2k"]);
        assert.equal(image.quality.supported, false);
        assert.equal(image.size.default, "auto");
        assert.ok(image.size.values.includes("16:9"));
    });
}
