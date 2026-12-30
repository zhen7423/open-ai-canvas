import { imageParameterAccepts, imageParameterRequest, isMidjourneyProtocol, type ImageParameterValue } from "./image-parameters";
import { imageSizePresets } from "./image-size-presets";
import { modelCapabilityConfigFor, type ImageCapabilityConfig } from "./model-capabilities";
import type { ImageSettings } from "./media-settings";
import { resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";

// Only the two Imagine contracts below share these fields. Other MJ gateways use
// different encodings (including size-only and per-image reference slots).
export function supportsMidjourneyPanel(profile: ImageCapabilityConfig, protocol?: string) {
    const version = profile.parameters?.find((field) => field.name === "version" && field.enabled !== false);
    const id = protocol || version?.binding?.split(".")[1];
    return !!version && isMidjourneyProtocol(id);
}

export function isMidjourneyPanel(profile: ImageCapabilityConfig, protocol?: string) {
    return profile.midjourneyEnabled === true && supportsMidjourneyPanel(profile, protocol);
}

export function isMidjourneyModel(config: AiConfig, model: string) {
    const profile = modelCapabilityConfigFor(config, model).image;
    return !!profile && isMidjourneyPanel(profile, resolveModelRequestConfig(config, model).interfaceType);
}

export const mjVersions = ["auto", "9", "8.2", "8.1", "7", "niji 8", "niji 7"];
export const mjQualities = ["0.25", "0.5", "1"];
export function mjVersionLabel(version: string) {
    if (version === "auto") return "自动";
    return version.startsWith("niji ") ? version.replace("niji", "Niji") : `V${version}`;
}

export function mjCapabilities(version: string) {
    const effective = version === "auto" ? "8.2" : version;
    return {
        version: effective,
        hd: ["9", "8.2", "8.1", "niji 8"].includes(effective),
        quality: effective === "7",
        exp: ["7", "8.1", "8.2"].includes(effective),
        maxLength: effective === "9" ? 6000 : 10000,
    };
}

// Profile.size may be a union from a display group; the current model's
// definition and per-tier presets still bound the controls we can offer.
export function midjourneyRatios(profile: ImageCapabilityConfig, tier: string) {
    const size = profile.parameters?.find((field) => field.name === "size" && field.enabled !== false);
    if (!size) return [];
    const presets = imageSizePresets(profile);
    const limit = tier === "2k" ? 4 : 14;
    return profile.size.values.filter((value) => {
        if (!imageParameterAccepts(size, value)) return false;
        if (value === "auto") return true;
        if (presets.length && !presets.some((p) => p.ratio === value && (!profile.resolution.supported || p.tier === tier))) return false;
        const [w, h] = value.split(":").map(Number);
        return w > 0 && h > 0 && Math.max(w, h) <= limit * Math.min(w, h);
    });
}

type Parameters = Record<string, ImageParameterValue>;
// Keep preview order in sync with the declarative plugins. The plugin is the
// only writer of the actual suffix: do not rewrite the user's editor text.
const switches = {
    version: "v",
    size: "ar",
    imageResolution: "hd",
    raw: "raw",
    stylize: "s",
    chaos: "c",
    weird: "w",
    imageWeight: "iw",
    styleReference: "sref",
    styleWeight: "sw",
    seed: "seed",
    mjQuality: "q",
    tile: "tile",
    exp: "exp",
    styleVersion: "sv",
    profile: "p",
    negativePrompt: "no",
} as const;
const keys = new Map<string, string>(Object.entries(switches).map(([name, flag]) => [flag, name]));
for (const [flag, name] of Object.entries({ version: "version", niji: "version", aspect: "size", sd: "imageResolution", stylize: "stylize", chaos: "chaos", weird: "weird", quality: "mjQuality", profile: "profile", style: "raw" })) keys.set(flag, name);

function manualParameters(prompt: string) {
    const matches = [...prompt.matchAll(/(?<![-‐‑‒–—―−﹘﹣－])(?:[-‐‑‒–—―−﹘﹣－]{2,}|[‐‑‒–—―−﹘﹣－])\s*([a-zA-ZＡ-Ｚａ-ｚ]+)/gu)];
    const manual = new Map<string, string>();
    const errors: string[] = [];
    let normalized = prompt.slice(0, matches[0]?.index).trim();
    for (const [i, match] of matches.entries()) {
        const flag = match[1].normalize("NFKC").toLowerCase();
        const name = keys.get(flag);
        const original = prompt.slice(match.index! + match[0].length, matches[i + 1]?.index).trim();
        const value = ["sref", "p", "profile", "no"].includes(flag) ? original : original.replace(/[！-～]/gu, (c) => String.fromCharCode(c.charCodeAt(0) - 0xfee0));
        normalized += ` --${flag}${value ? ` ${value}` : ""}`;
        if (!name || (flag === "style" && value.toLowerCase() !== "raw")) {
            errors.push(`当前生图线路不支持 --${flag}，请从提示词移除。`);
            continue;
        }
        if (["raw", "tile", "sd", "hd"].includes(flag) && value) errors.push(`--${flag} 后面不能再写参数值。`);
        if (name === "version" && flag !== "niji" && value.startsWith("niji")) errors.push("动漫版本请使用 --niji 7 或 --niji 8。");
        if (manual.has(name)) {
            if (name === "raw" && manual.get(name) !== flag) continue;
            errors.push(name === "version" ? "提示词只能指定一个 MJ 或 Niji 版本。" : `提示词中的 --${flag} 重复或冲突。`);
        }
        if (name === "raw" || name === "tile" || name === "imageResolution") manual.set(name, flag);
        else if (!value) errors.push(`请为 --${flag} 填写参数值。`);
        else manual.set(name, flag === "niji" ? `niji ${value}` : name === "size" ? value.replaceAll("：", ":") : value);
    }
    if (matches.length && !prompt.slice(0, matches[0].index).trim()) errors.push("请在 MJ 参数前填写画面描述。");
    if (/[{｛][^{}｛｝]*[,，][^{}｛｝]*[}｝]/u.test(prompt)) errors.push("不支持花括号排列，请每次提交一条描述。");
    if (prompt.includes("::")) errors.push("当前版本不支持多段加权。");
    return { manual, errors, normalized };
}

export function safeStyleReference(value: string) {
    return value
        .trim()
        .split(/\s+/)
        .every((token) => {
            if (/^(?:\d+|random)$/.test(token)) return true;
            try {
                const url = new URL(token);
                return url.protocol === "https:" && !url.username && !url.password && !url.port && !/[?#]/.test(token) && url.hostname.includes(".") && !/^(?:127\.|10\.|192\.168\.|169\.254\.|172\.(?:1[6-9]|2\d|3[01])\.)/.test(url.hostname);
            } catch {
                return false;
            }
        });
}

export function midjourneySummary(profile: ImageCapabilityConfig, config: ImageSettings, prompt = "") {
    const { manual } = manualParameters(prompt);
    const values = imageParameterRequest(profile, config) || {};
    const capability = mjCapabilities(manual.get("version") ?? String(values.version ?? "auto"));
    const size = manual.get("size") || values.size;
    return [mjVersionLabel(capability.version), size && size !== "auto" ? size : "自动", capability.hd && values.imageResolution === "2k" ? "2K" : ""].filter(Boolean).join(" · ");
}

function suffixFor(values: Parameters, manual: Map<string, string>) {
    const suffix: string[] = [];
    for (const [name, flag] of Object.entries(switches)) {
        const value = values[name];
        if (value === undefined || value === false || value === "" || manual.has(name)) continue;
        if ((name === "version" || name === "size") && value === "auto") continue;
        if (name === "imageResolution") {
            if (value === "2k") suffix.push("--hd");
        } else if (name === "version" && String(value).startsWith("niji ")) suffix.push(`--${value}`);
        else suffix.push(value === true ? `--${flag}` : `--${flag} ${value}`);
    }
    return suffix.join(" ");
}

// Derive both the visible controls and the outgoing typed parameters from the
// effective version. A pasted --v must also suppress stale, now hidden controls.
export function midjourneyPlan(input: Parameters, prompt = "", referenceCount?: number) {
    const { manual, errors, normalized } = manualParameters(prompt);
    const values = { ...input };
    const version = manual.get("version") ?? String(values.version ?? "auto");
    const caps = mjCapabilities(version);
    const style = (manual.get("styleReference") ?? String(values.styleReference ?? "")).trim();
    const hidden = new Set<string>();
    if (!caps.exp) hidden.add("exp");
    if (!caps.quality) hidden.add("mjQuality");
    if (!style) {
        hidden.add("styleWeight");
        hidden.add("styleVersion");
    }
    if (referenceCount === 0) hidden.add("imageWeight");
    for (const name of hidden) {
        delete values[name];
        if (manual.has(name)) {
            const flag = switches[name as keyof typeof switches];
            if (name === "imageWeight") errors.push("使用 --iw 前请添加构图参考图。");
            else if (name === "styleWeight" || name === "styleVersion") errors.push(`使用 --${flag} 前请添加 --sref 风格参考。`);
            else errors.push(`${mjVersionLabel(caps.version)} 不支持 --${flag}，请从提示词移除。`);
        }
    }
    if (!mjVersions.includes(version) || manual.get("version") === "auto") errors.push("当前线路不支持这个 MJ 版本。");
    if (referenceCount !== undefined && referenceCount > 4) errors.push("MJ 生图最多使用 4 张构图参考图。");
    const hd = values.imageResolution === "2k";
    const resolution = manual.get("imageResolution");
    if (!caps.hd && (hd || resolution)) errors.push(`${mjVersionLabel(caps.version)} 仅支持标准画质，请选择 1K 并移除 --hd / --sd。`);
    else if (resolution && (resolution === "hd") !== hd) errors.push("手写画质与计费档位不同，请调整分辨率或移除 --hd / --sd。");
    const quality = manual.get("mjQuality") ?? values.mjQuality;
    if (caps.quality && quality !== undefined && !mjQualities.includes(String(quality))) errors.push("V7 仅支持 --q 0.25、0.5 或 1。");
    const ratio = manual.get("size") ?? values.size;
    if (ratio && (ratio !== "auto" || manual.has("size"))) {
        const [w, h] = String(ratio).split(":").map(Number);
        const max = hd ? 4 : 14;
        if (!/^\d+:\d+$/.test(String(ratio)) || !(w > 0 && h > 0 && w / h <= max && h / w <= max)) errors.push(`画幅需使用正整数比例，范围 1:${max} 至 ${max}:1。`);
    }
    if (style && !safeStyleReference(style)) errors.push("风格参考请使用数字码、random 或不含授权信息、查询参数和片段的公开 HTTPS 直链。");
    const sv = manual.get("styleVersion") ?? values.styleVersion;
    if (sv !== undefined && !/^\d{1,8}$/.test(String(sv))) errors.push("风格参考版本请填写数字。");
    const profile = manual.get("profile") ?? values.profile;
    if (profile && !/^[\w-]+(?:\s+[\w-]+)*$/.test(String(profile))) errors.push("个性化代码仅支持字母、数字、下划线和连字符，多组用空格分隔。");
    for (const [key, max] of Object.entries({ stylize: 1000, chaos: 100, weird: 3000, exp: 100, styleWeight: 1000, seed: 4294967295 })) {
        const value = manual.get(key);
        if (value !== undefined && (!/^\d+$/.test(value) || Number(value) > max)) errors.push(`--${switches[key as keyof typeof switches]} 需填写 0 至 ${max} 的整数。`);
    }
    if (/(?:--|[‐‑‒–—―−﹘﹣－]+)\s*[a-zＡ-Ｚａ-ｚ]/i.test(String(values.negativePrompt ?? ""))) errors.push("排除词中不能包含其他 MJ 命令。");
    const suffix = suffixFor(values, manual);
    const length = [normalized, suffix, !manual.has("version") && (!values.version || values.version === "auto") ? "--v 8.2" : ""].filter(Boolean).join(" ").length;
    if (length > caps.maxLength) errors.push(`${mjVersionLabel(caps.version)} 的画面描述和参数合计不得超过 ${caps.maxLength} 个 UTF-16 单元。`);
    return { caps, manual, hidden, values, errors, suffix, length };
}
