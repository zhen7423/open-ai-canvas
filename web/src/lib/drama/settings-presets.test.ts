import assert from "node:assert/strict";
import { test } from "node:test";

import type { DramaSettingsPreset } from "@/services/api/drama-settings-presets";
import { DEFAULT_DRAMA_PERSONALIZATION, resolveDramaPersonalization, type DramaPersonalization } from "./personalization";
import { DRAMA_PRESET_FILE_MAX_BYTES, parseDramaSettingsPresetFile, previewDramaSettingsPreset, serializeDramaSettingsPresetFile } from "./settings-presets";
import { DEFAULT_STORYBOARD } from "./storyboard";

const portable: Omit<DramaSettingsPreset, "id"> = {
    name: "对白驱动",
    createdAt: "2026-03-11T09:04:11.381721+08:00",
    updatedAt: "2026-04-11T09:04:11Z",
    settings: {
        language: "普通话",
        styleName: "写实",
        stylePrompt: "自然光",
        aspectRatio: "9:16",
        episodeMode: "chapter",
        chaptersPerEpisode: 2,
        episodeSeconds: 85,
        novelDialogueMode: "adapted",
        assets: { mode: "portrait", characterRatio: "3:4", characterPrompt: "{{角色名称}}，正面", scenePrompt: "{{场景设定}}", propResolution: "1.5k" },
        storyboard: { ...DEFAULT_STORYBOARD, cameraMotion: 2, dialogue: "custom", speechRate: 3.8 },
        scriptSkill: { skillId: "camera", skillName: "镜头", path: "references/shot-craft.md" },
        models: { text: { logicalModelId: "story-v1", label: "文本", priceLabel: "按量" }, image: {}, video: { channelId: "studio", modelKey: "video-v1", label: "视频" } },
        textThinking: { script: "deep" },
        worldNotes: "辽东，早春。",
        chibiInnerVoice: true,
        mediaMode: "manual",
        reviewMode: "every",
        concurrency: 2,
        referenceLimit: 0,
    },
    budgetMicrocredits: 35_000_001,
};

test("shareable JSON round-trips a typed snapshot without account, work or database fields", () => {
    const privateRow = { ...portable, id: "storage-id", userId: "private-account", projectId: "private-project", spentMicrocredits: 100 };
    const raw = serializeDramaSettingsPresetFile(privateRow);
    assert.deepEqual(JSON.parse(raw), { format: "yingce.drama-settings-preset", version: 1, ...portable });
    assert.deepEqual(parseDramaSettingsPresetFile(`\uFEFF${raw}`), portable);
});

test("import rejects wrong versions, unexpected project/provider data and malformed settings before applying", () => {
    const document = JSON.parse(serializeDramaSettingsPresetFile(portable));
    assert.throws(() => parseDramaSettingsPresetFile("{"), /JSON/);
    assert.throws(() => parseDramaSettingsPresetFile("剧".repeat(Math.ceil(DRAMA_PRESET_FILE_MAX_BYTES / 3))), /256 KiB/);
    for (const change of [
        { version: 2 },
        { format: "another-project" },
        { userId: "not-a-setting" },
        { name: "  " },
        { name: "剧".repeat(81) },
        { createdAt: 123 },
        { settings: [] },
        { settings: { ...portable.settings, language: undefined } },
        { settings: { ...portable.settings, storyboard: { ...portable.settings.storyboard, speechRate: 0 } } },
        { settings: { ...portable.settings, assets: { ...portable.settings.assets, scenePrompt: "{{未知变量}}" } } },
        { settings: { ...portable.settings, models: { ...portable.settings.models, text: { logicalModelId: "valid", personalChannel: true } } } },
        { settings: { ...portable.settings, models: { ...portable.settings.models, video: { channelId: "incomplete" } } } },
        { settings: { ...portable.settings, scriptSkill: { ...portable.settings.scriptSkill, path: "../other-package.md" } } },
        { settings: { ...portable.settings, worldNotes: null } },
        { settings: { ...portable.settings, chibiInnerVoice: "yes" } },
        { budgetMicrocredits: -1 },
        { budgetMicrocredits: Number.MAX_SAFE_INTEGER + 1 },
    ])
        assert.throws(() => parseDramaSettingsPresetFile(JSON.stringify({ ...document, ...change })), /方案/);
});

test("preview applies only editable differences, shows exact balances and never mutates its inputs", () => {
    const current = structuredClone(portable);
    const other = structuredClone(portable);
    Object.assign(other.settings, { aspectRatio: "16:9", styleName: "水墨", stylePrompt: "纸纹", language: "粤语", episodeMode: "auto", chaptersPerEpisode: undefined });
    other.settings.storyboard.cameraMotion = 1;
    other.settings.models.text.logicalModelId = "story-v2";
    delete other.settings.scriptSkill;
    other.budgetMicrocredits = 0;
    const preview = previewDramaSettingsPreset(current, other, { canEditGrouping: false });
    assert.deepEqual(preview.skipped, ["作品画幅", "视觉风格", "对白语言", "分集方式"]);
    assert.equal(preview.settings.aspectRatio, "9:16");
    assert.equal(preview.settings.language, "普通话");
    assert.equal(preview.settings.stylePrompt, "自然光");
    assert.equal(preview.settings.episodeMode, "chapter");
    assert.equal(preview.settings.chaptersPerEpisode, 2);
    assert.equal(preview.settings.scriptSkill, undefined);
    assert.equal(preview.settings.storyboard.cameraMotion, 1);
    assert.equal(preview.budgetMicrocredits, 0);
    const rows = preview.groups.flatMap((group) => group.changes);
    assert.equal(rows.length, 4);
    assert.deepEqual(
        rows.find((row) => row.label === "预算上限"),
        { label: "预算上限", before: "35.000001 积分", after: "不限预算" },
    );
    assert.match(rows.find((row) => row.label === "默认文字模型")!.after, /story-v2/);
    assert.deepEqual(current, portable);
    assert.equal(other.settings.episodeMode, "auto");
});

test("editable novel grouping transfers when defined, and older or identical presets keep the draft intact", () => {
    const next = structuredClone(portable);
    next.settings.chaptersPerEpisode = 3;
    const allowed = previewDramaSettingsPreset(portable, next, { canEditGrouping: true });
    assert.equal(allowed.settings.chaptersPerEpisode, 3);
    assert.deepEqual(allowed.skipped, []);
    assert.deepEqual(
        allowed.groups.flatMap((group) => group.changes),
        [{ label: "分集方式", before: "每 2 章一集", after: "每 3 章一集" }],
    );
    delete next.settings.episodeMode;
    delete next.settings.chaptersPerEpisode;
    assert.equal(previewDramaSettingsPreset(portable, next, { canEditGrouping: true }).settings, portable.settings);
    assert.deepEqual(previewDramaSettingsPreset(portable, portable, { canEditGrouping: false }).groups, []);
});

test("an older preset inherits the work's sound mode even when other settings change", () => {
    const current = structuredClone(portable);
    current.settings.soundMode = "silent";
    const imported = parseDramaSettingsPresetFile(serializeDramaSettingsPresetFile(portable));
    imported.settings.episodeSeconds = 90;
    const preview = previewDramaSettingsPreset(current, imported, { canEditGrouping: true });
    assert.equal(preview.settings.soundMode, "silent");
    assert.deepEqual(
        preview.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长"],
    );
    imported.settings.soundMode = "as_written";
    const explicit = previewDramaSettingsPreset(current, imported, { canEditGrouping: true });
    assert.equal(explicit.settings.soundMode, "as_written");
    assert.deepEqual(
        explicit.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长", "视频声音"],
    );
});

test("an older preset inherits the work's Q 版心声化身 switch, and an explicit value still applies", () => {
    const current = structuredClone(portable);
    current.settings.chibiInnerVoice = true;
    const older = structuredClone(portable);
    delete older.settings.chibiInnerVoice;
    older.settings.episodeSeconds = 90;
    const inherited = previewDramaSettingsPreset(current, older, { canEditGrouping: true });
    assert.equal(inherited.settings.chibiInnerVoice, true);
    assert.deepEqual(
        inherited.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长"],
    );
    older.settings.chibiInnerVoice = false;
    const explicit = previewDramaSettingsPreset(current, older, { canEditGrouping: true });
    assert.equal(explicit.settings.chibiInnerVoice, false);
    assert.deepEqual(
        explicit.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长", "心声呈现"],
    );
});

const fullPersonalization: DramaPersonalization = { innerVoiceMode: "visual", autoDesign: false, combatEnhance: true, thrillerAtmosphere: true, dialogueToneTag: false, insertSceneDouble: true };

test("personalization round-trips through the preset file and the preview lists every mode and switch", () => {
    const next = structuredClone(portable);
    next.settings.personalization = fullPersonalization;
    next.settings.chibiInnerVoice = false;
    const imported = parseDramaSettingsPresetFile(serializeDramaSettingsPresetFile(next));
    assert.deepEqual(imported.settings.personalization, fullPersonalization);
    const preview = previewDramaSettingsPreset(portable, imported, { canEditGrouping: true });
    assert.deepEqual(preview.settings.personalization, fullPersonalization);
    const rows = preview.groups.flatMap((group) => group.changes);
    assert.deepEqual(
        rows.map(({ label }) => label),
        ["心声呈现", "角色外观·声线自动设计补全", "打戏·动作戏增强", "惊悚悬疑氛围档", "台词语气标注", "插入场翻倍额度"],
    );
    assert.deepEqual(rows[0], { label: "心声呈现", before: "Q版同镜", after: "纯画面" });
    assert.deepEqual(rows[1], { label: "角色外观·声线自动设计补全", before: "启用", after: "关闭" });
    assert.deepEqual(rows[4], { label: "台词语气标注", before: "启用", after: "关闭" });
    assert.deepEqual(rows[5], { label: "插入场翻倍额度", before: "关闭", after: "启用" });
});

test("import rejects malformed personalization objects", () => {
    const document = JSON.parse(serializeDramaSettingsPresetFile(portable));
    for (const change of [
        { settings: { ...portable.settings, personalization: { ...fullPersonalization, innerVoiceMode: "loud" } } },
        { settings: { ...portable.settings, personalization: { ...fullPersonalization, autoDesign: "yes" } } },
        { settings: { ...portable.settings, personalization: { ...fullPersonalization, extraSwitch: true } } },
        { settings: { ...portable.settings, personalization: { innerVoiceMode: "chibi" } } },
        { settings: { ...portable.settings, personalization: [] } },
    ])
        assert.throws(() => parseDramaSettingsPresetFile(JSON.stringify({ ...document, ...change })), /方案/);
});

test("legacy chibiInnerVoice maps to the chibi mode, and an older preset never silently disables it", () => {
    assert.deepEqual(resolveDramaPersonalization({ chibiInnerVoice: true }), { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: "chibi" });
    assert.deepEqual(resolveDramaPersonalization({ chibiInnerVoice: false }), DEFAULT_DRAMA_PERSONALIZATION);
    // 旧方案只带 Q 版布尔：套用后落成 chibi 档位，而不是默认 closed。
    const older = structuredClone(portable);
    older.settings.episodeSeconds = 90;
    const applied = previewDramaSettingsPreset({ ...portable, settings: { ...portable.settings, chibiInnerVoice: undefined } }, older, { canEditGrouping: true });
    assert.deepEqual(applied.settings.personalization, { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: "chibi" });
    // 两边都没有任何心声记录：沿用作品当前值，不产生个性化差异行。
    const bare = structuredClone(portable);
    delete bare.settings.chibiInnerVoice;
    const kept = previewDramaSettingsPreset(bare, { ...bare, settings: { ...bare.settings, episodeSeconds: 90 } }, { canEditGrouping: true });
    assert.equal(kept.settings.personalization, undefined);
    assert.deepEqual(
        kept.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长"],
    );
});

test("missing personalization falls back to the account default, then the skill default; explicit values win", () => {
    const account: DramaPersonalization = { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: "visual", combatEnhance: true };
    assert.deepEqual(resolveDramaPersonalization({}, account), account);
    assert.deepEqual(resolveDramaPersonalization({}), DEFAULT_DRAMA_PERSONALIZATION);
    assert.deepEqual(resolveDramaPersonalization({ personalization: fullPersonalization }, account), fullPersonalization);
    assert.deepEqual(resolveDramaPersonalization({ chibiInnerVoice: true }, account), { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: "chibi" });
});

test("an explicit personalization preset overrides the work, and an older preset keeps the work's recorded modes", () => {
    const current = structuredClone(portable);
    current.settings.personalization = { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: "closed" };
    current.settings.chibiInnerVoice = false;
    const incoming = structuredClone(portable);
    incoming.settings.personalization = fullPersonalization;
    const overridden = previewDramaSettingsPreset(current, incoming, { canEditGrouping: true });
    assert.deepEqual(overridden.settings.personalization, fullPersonalization);
    // 旧方案没有 personalization（哪怕带旧 Q 版布尔）：保留作品已记录的档位。
    const older = structuredClone(portable);
    older.settings.episodeSeconds = 90;
    const kept = previewDramaSettingsPreset(current, older, { canEditGrouping: true });
    assert.deepEqual(kept.settings.personalization, current.settings.personalization);
    assert.deepEqual(
        kept.groups.flatMap((group) => group.changes.map(({ label }) => label)),
        ["单集时长"],
    );
});
