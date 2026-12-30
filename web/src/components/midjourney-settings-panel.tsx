import { Input, InputNumber } from "antd";
import copy from "copy-to-clipboard";
import { Check, Copy, Dices, RotateCcw, Shuffle } from "lucide-react";
import { useState, type CSSProperties, type ReactNode } from "react";
import { Switch } from "@/components/ui/base/switch";
import { imageParameterAccepts, imageParameterRequest, parseImageParameters, type ImageParameter, type ImageParameterValue } from "@/lib/image-parameters";
import { midjourneyPlan, midjourneyRatios, mjCapabilities, mjQualities, mjVersionLabel, mjVersions, safeStyleReference } from "@/lib/midjourney";
import type { ImageSettings } from "@/lib/media-settings";
import type { ImageCapabilityConfig } from "@/lib/model-capabilities";
import type { CanvasTheme } from "@/lib/canvas-theme";
import "./midjourney-settings-panel.css";

interface Props {
    profile: ImageCapabilityConfig;
    config: ImageSettings;
    prompt?: string;
    referenceCount?: number;
    showCount: boolean;
    showSize: boolean;
    showQuality: boolean;
    countLimit?: number;
    theme?: CanvasTheme;
    onChange: (key: keyof ImageSettings, value: string) => void;
}

function panelThemeStyle(theme: CanvasTheme): CSSProperties {
    return {
        "--mj-surface": theme.canvas.background,
        "--mj-surface-subtle": theme.node.fill,
        "--mj-control-bg": theme.toolbar.itemHover,
        "--mj-control-hover": theme.toolbar.activeBg,
        "--mj-selected-bg": theme.toolbar.activeBg,
        "--mj-ink": theme.node.text,
        "--mj-ink-muted": theme.node.muted,
        "--mj-ink-soft": theme.node.faint,
        "--mj-border": theme.node.stroke,
        "--mj-border-strong": theme.node.edge,
        "--mj-accent": theme.accent.primary,
        "--mj-danger": theme.accent.danger,
    } as CSSProperties;
}

function ratioIcon(value: string) {
    const [w, h] = value.split(":").map(Number);
    if (!(w > 0 && h > 0)) return null;
    const long = 11;
    const width = Math.max(4, long * Math.min(1, w / h));
    const height = Math.max(4, long * Math.min(1, h / w));
    return (
        <span className="mj-ratio-box" aria-hidden="true">
            <span className="mj-ratio-rect" style={{ width, height }} />
        </span>
    );
}

function Choices({
    label,
    values,
    selected,
    onSelect,
    format = String,
    ratio = false,
    layout = "wrap",
}: {
    label: string;
    values: string[];
    selected?: string;
    onSelect: (value: string) => void;
    format?: (value: string) => string;
    ratio?: boolean;
    layout?: "wrap" | "ratio-grid" | "equal";
}) {
    const className = layout === "wrap" ? "mj-choices" : layout === "ratio-grid" ? "mj-choices is-ratio-grid" : "mj-choices is-equal";
    return (
        <div role="group" aria-label={label} className={className}>
            {values.map((value) => (
                <button key={value} type="button" className="mj-chip" aria-pressed={selected === value} onClick={() => onSelect(value)}>
                    {ratio && ratioIcon(value)}
                    <span>{format(value)}</span>
                </button>
            ))}
        </div>
    );
}

function StyleReferenceInput({ field, value, change }: { field: ImageParameter; value: string; change: (v: string) => void }) {
    // Never put a pasted, potentially signed URL in persisted creation preferences.
    const [draft, setDraft] = useState<string>();
    const invalid = draft !== undefined && !!draft.trim() && !safeStyleReference(draft);
    return (
        <div className="mj-field">
            <div className="mj-input-row">
                <Input
                    aria-label="风格参考"
                    allowClear
                    size="small"
                    maxLength={field.maxLength}
                    value={draft ?? value}
                    placeholder="数字风格码或公开 HTTPS 图片直链"
                    status={invalid ? "error" : undefined}
                    onChange={(event) => {
                        const next = event.target.value;
                        setDraft(next);
                        if (!next.trim() || safeStyleReference(next)) change(next.trim());
                    }}
                    onBlur={() => {
                        if (!invalid) setDraft(undefined);
                    }}
                />
                <button
                    type="button"
                    className="mj-ghost-btn"
                    aria-pressed={value === "random"}
                    onClick={() => {
                        setDraft(undefined);
                        change(value === "random" ? "" : "random");
                    }}
                >
                    <Shuffle size={13} />
                    随机
                </button>
            </div>
            {invalid && (
                <div role="alert" className="mj-error-text">
                    未应用此输入。请使用风格码或无查询参数、无授权信息的公开 HTTPS 直链。
                </div>
            )}
        </div>
    );
}

export function MidjourneySettingsPanel({ profile, config, prompt, referenceCount, showCount, showSize, showQuality, countLimit, theme, onChange }: Props) {
    const [copied, setCopied] = useState("");
    const [copyFailed, setCopyFailed] = useState(false);
    const [resetKey, setResetKey] = useState(0);
    const parameters = parseImageParameters(config.imageParameters);
    const { caps, manual, hidden, values, errors, suffix, length } = midjourneyPlan(imageParameterRequest(profile, config) ?? {}, prompt, referenceCount);
    const fields = new Map(profile.parameters?.filter((field) => field.enabled !== false && !hidden.has(field.name)).map((field) => [field.name, field]));
    function changeResolution(tier: string) {
        const choices = midjourneyRatios(profile, tier);
        if (choices.length && !choices.includes(String(values.size))) onChange("size", choices[0]);
        onChange("imageResolution", tier);
    }
    function change(name: string, value?: ImageParameterValue) {
        const next = { ...parameters };
        if (value === undefined || value === "") delete next[name];
        else next[name] = value;
        if (name === "styleReference" && !value) {
            delete next.styleWeight;
            delete next.styleVersion;
        }
        if (name === "version") {
            const target = mjCapabilities(String(value));
            if (!target.quality) delete next.mjQuality;
            if (!target.exp) delete next.exp;
            if (!target.hd && values.imageResolution === "2k" && resolutions.includes("1k")) changeResolution("1k");
        }
        onChange("imageParameters", JSON.stringify(next));
    }
    const supports = (name: string, choices: string[]) =>
        choices.filter((value) => {
            const field = fields.get(name);
            return !!field && imageParameterAccepts(field, value);
        });
    const resolutions = supports("imageResolution", caps.hd ? ["1k", "2k"] : ["1k"]).filter((tier) => !fields.has("size") || midjourneyRatios(profile, tier).length > 0);
    const ratios = midjourneyRatios(profile, String(values.imageResolution ?? "1k"));
    const versions = supports("version", mjVersions).filter((v) => !profile.resolution.supported || resolutions.includes("1k") || mjCapabilities(v).hd);
    const maxGroups = Math.min(15, countLimit ?? profile.maxOutputs);
    const groups = Math.max(1, Math.min(maxGroups, Number(config.count) || 1));

    function manualPill(field: ImageParameter, hand: string) {
        return (
            <div className="mj-manual-pill" title={field.description}>
                <span>提示词指定</span>
                <span className="mj-manual-pill-val">{field.name === "version" ? mjVersionLabel(hand) : field.name === "styleReference" && !safeStyleReference(hand) ? "请检查链接" : hand}</span>
            </div>
        );
    }

    function fieldHead(field: ImageParameter, flag: string, right?: ReactNode) {
        return (
            <div className="mj-slider-head">
                <span className="mj-field-label" title={field.description}>
                    {field.label}
                </span>
                <code className="mj-flag">{flag}</code>
                {right}
            </div>
        );
    }

    function control(name: string, label: string, flag: string, render: (field: ImageParameter) => ReactNode) {
        const field = fields.get(name);
        if (!field) return null;
        const hand = manual.get(name);
        return (
            <div key={name} className="mj-field">
                <div className="mj-field-head">
                    <span className="mj-field-label" title={field.description}>
                        {label}
                    </span>
                    <code className="mj-flag">{flag}</code>
                </div>
                {hand !== undefined ? manualPill(field, hand) : render(field)}
            </div>
        );
    }

    function numeric(name: string, flag: string) {
        const field = fields.get(name);
        if (!field) return null;
        const hand = manual.get(name);
        if (hand !== undefined) {
            return (
                <div key={name} className="mj-slider-card">
                    {fieldHead(field, flag)}
                    {manualPill(field, hand)}
                </div>
            );
        }
        const min = field.min ?? 0;
        const max = field.max ?? 100;
        const current = typeof values[name] === "number" ? (values[name] as number) : undefined;
        const pct = current === undefined ? 0 : Math.max(0, Math.min(100, ((current - min) / (max - min || 1)) * 100));
        return (
            <div key={name} className="mj-slider-card">
                {fieldHead(
                    field,
                    flag,
                    <div className="mj-slider-num">
                        {current !== undefined && (
                            <button type="button" className="mj-icon-btn is-ghost" aria-label={`重置${field.label}`} onClick={() => change(name)}>
                                <RotateCcw size={11} />
                            </button>
                        )}
                        <InputNumber
                            aria-label={field.label}
                            size="small"
                            controls={false}
                            placeholder="默认"
                            value={current ?? null}
                            min={min}
                            max={max}
                            step={field.step ?? 1}
                            precision={field.type === "integer" ? 0 : undefined}
                            onChange={(v) => change(name, typeof v === "number" ? v : undefined)}
                        />
                    </div>,
                )}
                <div className="mj-slider-wrap">
                    <input
                        aria-label={`${field.label}滑块`}
                        className={`mj-slider${current === undefined ? " is-unset" : ""}`}
                        type="range"
                        min={min}
                        max={max}
                        step={field.step ?? 1}
                        value={current ?? min}
                        style={{ "--mj-slider-pct": `${pct}%` } as CSSProperties}
                        onChange={(event) => change(name, event.currentTarget.valueAsNumber)}
                    />
                </div>
            </div>
        );
    }

    function text(name: string, label: string, flag: string, placeholder: string) {
        return control(name, label, flag, (field) =>
            field.values?.length ? (
                <Choices label={label} values={field.values.map(String)} selected={String(values[name] ?? "")} onSelect={(v) => change(name, values[name] === v ? undefined : v)} />
            ) : (
                <Input size="small" allowClear aria-label={label} placeholder={placeholder} maxLength={field.maxLength} value={String(values[name] ?? "")} onChange={(event) => change(name, event.target.value)} />
            ),
        );
    }

    function switchRow(name: string) {
        const field = fields.get(name);
        if (!field) return null;
        const hand = manual.get(name);
        if (hand !== undefined) {
            return (
                <div key={name} className="mj-field">
                    <div className="mj-slider-head">
                        <span className="mj-field-label">{field.label}</span>
                        <code className="mj-flag">--{name}</code>
                    </div>
                    {manualPill(field, hand)}
                </div>
            );
        }
        return (
            <div key={name} className="mj-switch-row" title={field.description}>
                <span className="mj-field-label">{field.label}</span>
                <code className="mj-flag">--{name}</code>
                <span className="mj-switch-control">
                    <Switch size="sm" aria-label={field.label} checked={values[name] === true} onChange={(checked) => change(name, checked)} />
                </span>
            </div>
        );
    }

    const reset = () => {
        setResetKey((k) => k + 1);
        setCopied("");
        setCopyFailed(false);
        if (showSize && fields.has("size")) onChange("size", profile.size.default);
        if (fields.has("imageResolution")) onChange("imageResolution", profile.resolution.default);
        onChange("imageParameters", "{}");
    };
    const hasMeta = (showSize && fields.has("imageResolution") && (caps.hd || values.imageResolution === "2k")) || (showCount && maxGroups > 1 && fields.has("count")) || (showQuality && fields.has("mjQuality"));
    const hasStyle = fields.has("styleReference") || fields.has("profile") || fields.has("imageWeight");

    return (
        <section aria-label="Midjourney 生图参数" data-canvas-no-zoom data-canvas-wheel-scroll className="mj-panel" style={theme ? panelThemeStyle(theme) : undefined} onPointerDown={(e) => e.stopPropagation()}>
            <div className="mj-panel-header">
                <h3 className="mj-panel-title">Midjourney</h3>
                <span className="mj-panel-badge">{mjVersionLabel(caps.version)} · 每组 4 张</span>
                <button type="button" className="mj-ghost-btn" style={{ marginLeft: "auto" }} onClick={reset}>
                    <RotateCcw size={12} />
                    重置参数
                </button>
            </div>

            {control("version", "版本", "--v / --niji", () => (
                <Choices layout="wrap" label="MJ 版本" values={versions} selected={String(values.version ?? "auto")} onSelect={(value) => change("version", value)} format={mjVersionLabel} />
            ))}

            {showSize &&
                control("size", "画幅", "--ar", () => (
                    <Choices layout="ratio-grid" label="画幅比例" ratio values={ratios} selected={String(values.size ?? "auto")} onSelect={(value) => onChange("size", value)} format={(v) => (v === "auto" ? "自动" : v)} />
                ))}

            {hasMeta && (
                <div className="mj-meta-row">
                    {showSize &&
                        control("imageResolution", "输出分辨率", "--hd", () => (
                            <Choices layout="equal" label="输出分辨率" values={resolutions} selected={String(values.imageResolution)} format={(v) => (v === "2k" ? "2K 高清" : "1K 标准")} onSelect={changeResolution} />
                        ))}
                    {showCount && maxGroups > 1 && fields.has("count") && (
                        <div className="mj-field">
                            <div className="mj-field-head">
                                <span className="mj-field-label">生成组数</span>
                                <span className="mj-field-hint">共 {groups * 4} 张</span>
                            </div>
                            <InputNumber
                                size="small"
                                style={{ width: "100%" }}
                                aria-label="生成组数"
                                min={1}
                                max={maxGroups}
                                value={groups}
                                precision={0}
                                onChange={(n) => {
                                    if (n !== null) onChange("count", String(n));
                                }}
                            />
                        </div>
                    )}
                    {showQuality && control("mjQuality", "渲染质量", "--q", () => <Choices layout="equal" label="渲染质量" values={supports("mjQuality", mjQualities)} selected={String(values.mjQuality ?? "1")} onSelect={(v) => change("mjQuality", v)} />)}
                </div>
            )}

            <div className="mj-section">
                <div className="mj-grid-2">
                    {numeric("stylize", "--s")}
                    {numeric("chaos", "--c")}
                    {numeric("weird", "--w")}
                    {numeric("exp", "--exp")}
                </div>
                <div className="mj-grid-2">
                    {switchRow("raw")}
                    {switchRow("tile")}
                </div>
                <div className="mj-grid-2">
                    {control("seed", "固定种子", "--seed", (field) => (
                        <div className="mj-input-row">
                            <InputNumber
                                size="small"
                                style={{ width: "100%" }}
                                aria-label="固定种子"
                                placeholder="每次随机"
                                controls={false}
                                min={field.min}
                                max={field.max}
                                precision={0}
                                value={typeof values.seed === "number" ? values.seed : null}
                                onChange={(v) => change("seed", v ?? undefined)}
                            />
                            <button
                                className="mj-icon-btn"
                                type="button"
                                title="随机生成并固定种子"
                                aria-label="随机生成并固定种子"
                                onClick={() => change("seed", (field.min ?? 0) + Math.floor(Math.random() * ((field.max ?? 4294967295) - (field.min ?? 0) + 1)))}
                            >
                                <Dices size={14} />
                            </button>
                            {values.seed !== undefined && (
                                <button className="mj-icon-btn" type="button" aria-label="清空固定种子" title="清空固定种子" onClick={() => change("seed")}>
                                    <RotateCcw size={12} />
                                </button>
                            )}
                        </div>
                    ))}
                    {text("negativePrompt", "排除元素", "--no", "文字、水印、模糊")}
                </div>
            </div>

            {hasStyle && (
                <div className="mj-section">
                    {control("styleReference", "风格参考", "--sref", (field) => (
                        <StyleReferenceInput key={resetKey} field={field} value={String(values.styleReference ?? "")} change={(v) => change("styleReference", v)} />
                    ))}
                    <div className="mj-grid-2">
                        {numeric("styleWeight", "--sw")}
                        {text("styleVersion", "风格参考版本", "--sv", "使用模型默认算法")}
                        {numeric("imageWeight", "--iw")}
                        {text("profile", "个性化代码", "--p", "已有的个性化或情绪板代码")}
                    </div>
                </div>
            )}

            <div className="mj-preview-bar">
                <div className="mj-preview-card">
                    <div className="mj-preview-head">
                        <span className="mj-preview-title">面板追加参数</span>
                        <span className="mj-preview-count">
                            {length} / {caps.maxLength}
                        </span>
                        {suffix && !errors.length && (
                            <button
                                type="button"
                                className="mj-ghost-btn"
                                onClick={async () => {
                                    const success = await copy(suffix).catch(() => false);
                                    setCopied(success ? suffix : "");
                                    setCopyFailed(!success);
                                }}
                            >
                                {copied === suffix ? <Check size={12} /> : <Copy size={12} />}
                                {copied === suffix ? "已复制" : copyFailed ? "请手动复制" : "复制"}
                            </button>
                        )}
                    </div>
                    {errors.length ? (
                        <div role="alert" className="mj-error-text">
                            {errors[0]}
                        </div>
                    ) : (
                        <code className={`mj-preview-code${suffix ? "" : " is-empty"}`}>{suffix || (manual.size ? "沿用提示词参数" : "使用渠道默认设置")}</code>
                    )}
                </div>
            </div>
        </section>
    );
}
