import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { ModelCapabilityEditor } from "../src/components/model-capability-editor";
import { defaultImageCapabilityConfig, modelCapabilityConfigFor, normalizeModelCapabilityConfig } from "../src/lib/model-capabilities";
import type { ImageParameter } from "../src/lib/image-parameters";

const parameters: ImageParameter[] = [{ name: "version", label: "MJ 版本", type: "string", values: ["auto", "7"], default: "auto", binding: "providerOptions.zfzone-midjourney.version" }];

describe("Midjourney 专属面板开关", () => {
    test("仅两条已声明参数的图片协议显示开关，默认关闭", () => {
        for (const protocol of ["zfzone-midjourney", "anymodelx-midjourney"]) {
            const image = defaultImageCapabilityConfig(protocol, "mj-fast");
            expect(image.midjourneyEnabled).toBeFalsy();
            expect(image.maxOutputs).toBe(1);
            expect(image.references.maxImages).toBe(4);
            expect(image.resolution.values).toEqual(["1k", "2k"]);
            const fields = parameters.map((field) => ({ ...field, binding: `providerOptions.${protocol}.version` }));
            for (const section of ["protocol", "all"] as const) {
                const html = renderToStaticMarkup(<ModelCapabilityEditor capability="image" protocol={protocol} section={section} value={{ version: 1, image }} imageParameters={fields} />);
                expect(html).toContain("Midjourney 专属面板");
            }
        }
        expect(renderToStaticMarkup(<ModelCapabilityEditor capability="image" model="midjourney" protocol="openai-image" imageParameters={parameters} />)).not.toContain("Midjourney 专属面板");
        expect(renderToStaticMarkup(<ModelCapabilityEditor capability="image" protocol="zfzone-midjourney" />)).not.toContain("Midjourney 专属面板");
    });

    test("同名模型分渠道读取，不从名称或非布尔配置推断", () => {
        const model = "mj-fast";
        const protocol = "zfzone-midjourney";
        const image = { ...defaultImageCapabilityConfig(protocol, model), parameters };
        const channels = [true, false].map((midjourneyEnabled, index) => ({
            id: String(index),
            models: [model],
            modelCosts: [{ model, protocol, capabilityConfig: { version: 1, image: { ...image, midjourneyEnabled } } }],
        }));
        expect(modelCapabilityConfigFor({ channels }, "0::mj-fast").image?.midjourneyEnabled).toBe(true);
        expect(modelCapabilityConfigFor({ channels }, "1::mj-fast").image?.midjourneyEnabled).toBeFalsy();
        expect(normalizeModelCapabilityConfig({ version: 1, image: { ...image, midjourneyEnabled: JSON.parse('"true"') } }).image?.midjourneyEnabled).toBeFalsy();
    });
});
