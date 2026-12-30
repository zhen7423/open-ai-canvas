import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { ImageParameterFields } from "../src/components/image-parameter-fields";
import { imageParameterRequest, resolveImageParameters, type ImageParameter } from "../src/lib/image-parameters";
import { defaultImageCapabilityConfig } from "../src/lib/model-capabilities";
import { isMidjourneyModel, midjourneyPlan, midjourneyRatios, midjourneySummary, safeStyleReference } from "../src/lib/midjourney";
import { prepareBackendGenerationTask } from "../src/services/api/generation-task";
import { createModelChannel, defaultConfig, encodeChannelModel } from "../src/stores/use-config-store";

async function fixture(protocol: string) {
    const manifest = await Bun.file(new URL(`../../plugin-packages/${protocol}/manifest.json`, import.meta.url)).json();
    const fields: ImageParameter[] = manifest.contributes.providers[0].imageParameters;
    const image = resolveImageParameters({ ...defaultImageCapabilityConfig(protocol), midjourneyEnabled: true }, fields, "mj-fast", protocol);
    const channel = createModelChannel({
        id: "custom-mj-test",
        scope: "system",
        models: ["mj-fast"],
        modelCosts: [{ model: "mj-fast", capability: "image", protocol, capabilityConfig: { version: 1, image }, billingMode: "fixed_request", unitPriceMicrocredits: 1 }],
    });
    const model = encodeChannelModel(channel.id, "mj-fast");
    return { image, config: { ...defaultConfig, channels: [channel], model, imageModel: model, size: "16:9", imageResolution: "1k", count: "1", imageParameters: "{}" } };
}

for (const protocol of ["zfzone-midjourney", "anymodelx-midjourney"]) {
    describe(protocol, () => {
        test("实际协议声明和管理员限制共同决定可见参数", async () => {
            const { image, config } = await fixture(protocol);
            expect(isMidjourneyModel(config, config.model)).toBe(true);
            expect(imageParameterRequest(image, config)).not.toHaveProperty("mjQuality");
            const tiered = {
                ...image,
                size: {
                    ...image.size,
                    presets: [
                        { tier: "1k", ratio: "1:1", width: 1024, height: 1024, size: "1024x1024" },
                        { tier: "2k", ratio: "16:9", width: 2752, height: 1536, size: "2752x1536" },
                    ],
                },
            };
            expect(midjourneyRatios(tiered, "1k")).toEqual(["auto", "1:1"]);
            expect(midjourneyRatios(tiered, "2k")).toEqual(["auto", "16:9"]);
            for (const [version, hd, quality, exp] of [
                ["auto", true, false, true],
                ["8.1", true, false, true],
                ["8.2", true, false, true],
                ["9", true, false, false],
                ["7", false, true, true],
                ["niji 8", true, false, false],
                ["niji 7", false, false, false],
            ] as const) {
                const settings = { ...config, imageParameters: JSON.stringify({ version }) };
                const html = renderToStaticMarkup(<ImageParameterFields protocol={protocol} profile={image} referenceCount={0} config={settings} onChange={() => {}} />);
                expect(html.includes("2K 高清")).toBe(hd);
                expect(html.includes("渲染质量")).toBe(quality);
                expect(html.includes("实验美学")).toBe(exp);
                expect(html).not.toContain("垫图权重");
                expect(html).not.toContain("风格参考权重");
                expect(html).not.toContain("角色参考");
                expect(html).not.toContain("融图");
                expect(html).not.toContain("识图");
            }
            const limited = { ...image, parameters: image.parameters!.map((p) => (p.name === "version" ? { ...p, values: ["auto", "7"] } : p.name === "tile" ? { ...p, enabled: false } : p)) };
            const html = renderToStaticMarkup(<ImageParameterFields profile={limited} protocol={protocol} config={config} referenceCount={1} prompt="灯塔 --sref 345" onChange={() => {}} />);
            expect(html).toContain("垫图权重");
            expect(html).toContain("风格参考权重");
            expect(html).not.toContain("无缝贴图");
            expect(html).not.toContain("Niji 8");
            expect(renderToStaticMarkup(<ImageParameterFields profile={{ ...image, midjourneyEnabled: false }} protocol={protocol} config={config} onChange={() => {}} />)).not.toContain("面板追加参数");
        });
        test("手写版本决定实际提交参数；不改原文、不重拼后缀、不提交隐藏字段", async () => {
            const { image, config } = await fixture(protocol);
            const prompt = "茶杯。—ＶＥＲＳＩＯＮ　９ --aspect ２：３ --stylize 100";
            const input = { ...config, imageResolution: "2k", imageParameters: JSON.stringify({ version: "7", mjQuality: "0.5", imageWeight: 1, exp: 80, styleWeight: 150, styleVersion: "4", seed: 0, raw: true, stylize: 20 }) };
            expect(midjourneySummary(image, input, prompt)).toBe("V9 · 2:3 · 2K");
            const plan = midjourneyPlan(imageParameterRequest(image, input)!, prompt, 0);
            expect(plan.errors).toEqual([]);
            expect(plan.suffix).toBe("--hd --raw --seed 0");
            const task = await prepareBackendGenerationTask({ mode: "image", prompt, config: input });
            expect(task.prompt).toBe(prompt);
            const request = task.input as { config: { imageParameters: Record<string, unknown> }; prompt: string };
            expect(request.prompt).toBe(prompt);
            expect(request.config.imageParameters).toMatchObject({ seed: 0, raw: true, imageResolution: "2k", count: 1 });
            for (const name of ["exp", "mjQuality", "imageWeight", "styleWeight", "styleVersion"]) expect(request.config.imageParameters).not.toHaveProperty(name);
            await expect(prepareBackendGenerationTask({ mode: "image", prompt: "山 --v 7", config: input })).rejects.toThrow("1K");
            await expect(prepareBackendGenerationTask({ mode: "image", prompt: "山 --v 9 --q 1", config: input })).rejects.toThrow("--q");
        });
    });
}

test("参考依赖、零值与声明式拼接顺序", () => {
    const values = {
        version: "7",
        size: "3:2",
        imageResolution: "1k",
        raw: true,
        stylize: 0,
        chaos: 0,
        weird: 5,
        imageWeight: 1.2,
        styleReference: "123 456",
        styleWeight: 0,
        seed: 0,
        mjQuality: "0.25",
        tile: true,
        exp: 0,
        styleVersion: "6",
        profile: "abc",
        negativePrompt: "watermark",
    };
    const result = midjourneyPlan(values, "灯塔", 1);
    expect(result.errors).toEqual([]);
    expect(result.suffix).toBe("--v 7 --ar 3:2 --raw --s 0 --c 0 --w 5 --iw 1.2 --sref 123 456 --sw 0 --seed 0 --q 0.25 --tile --exp 0 --sv 6 --p abc --no watermark");
    const removed = midjourneyPlan({ ...values, styleReference: "" }, "灯塔", 0);
    expect(removed.suffix).not.toContain("--iw");
    expect(removed.suffix).not.toContain("--sw");
    expect(removed.suffix).not.toContain("--sv");
    expect(safeStyleReference("https://example.com/style.jpg 123")).toBe(true);
    expect(safeStyleReference("https://example.com/secret.jpg?sig=private")).toBe(false);
});

test("预览和提交拒绝不受支持的命令、重复项、计费冲突与长提示词", () => {
    for (const args of [
        "--v 7 --q 2",
        "--q 1",
        "--v 8.1 --quality 1",
        "--v 9 --exp 100",
        "--niji 7 --exp 0",
        "--v 9 --niji 8",
        "--s 0 --stylize 10",
        "--ar 0:1",
        "--ar 15:1",
        "--iw 1",
        "--sw 30",
        "--sv 6",
        "--v 5",
        "--style scenic",
        "--hd",
        "--draft",
        "--thinking",
        "--fast",
        "--r 2",
        "--oref img",
        "--cref img",
        "--video",
        "--stop 85",
        "--seed 4294967296",
        "{red,blue}",
    ])
        expect(midjourneyPlan({}, `山 ${args}`, 0).errors.length).toBeGreaterThan(0);
    expect(midjourneyPlan({ version: "9" }, "🌳".repeat(2997)).length).toBe(6000);
    expect(midjourneyPlan({ version: "9", tile: true }, "🌳".repeat(2997)).errors[0]).toContain("6000");
    expect(midjourneyPlan({ imageResolution: "2k" }, "天空 --ar 5:1").errors[0]).toContain("4:1");
    expect(midjourneyPlan({ imageResolution: "2k" }, "山 --sd").errors[0]).toContain("计费");
});
