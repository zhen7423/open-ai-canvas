import { Input, InputNumber } from "antd";
import copy from "copy-to-clipboard";
import { Check, Copy, Dices, RotateCcw, Shuffle } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Switch } from "@/components/ui/base/switch";
import { imageParameterAccepts, imageParameterRequest, parseImageParameters, type ImageParameter, type ImageParameterValue } from "@/lib/image-parameters";
import { midjourneyPlan, midjourneyRatios, mjCapabilities, mjQualities, mjVersionLabel, mjVersions, safeStyleReference } from "@/lib/midjourney";
import type { ImageSettings } from "@/lib/media-settings";
import type { ImageCapabilityConfig } from "@/lib/model-capabilities";

interface Props {
    profile: ImageCapabilityConfig;
    config: ImageSettings;
    prompt?: string;
    referenceCount?: number;
    showCount: boolean;
    showSize: boolean;
    showQuality: boolean;
    countLimit?: number;
    onChange: (key: keyof ImageSettings, value: string) => void;
}

const action = "inline-flex shrink-0 items-center justify-center gap-1 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 disabled:opacity-50";
const columns = "grid grid-cols-[repeat(auto-fit,minmax(min(100%,11rem),1fr))] gap-x-5 gap-y-3";
const option =
    "inline-flex min-h-7 items-center justify-center gap-1.5 rounded-md border border-border px-2 py-1 text-xs tabular-nums hover:bg-muted aria-pressed:border-[var(--control-selected-fg)] aria-pressed:bg-[var(--control-selected-bg)] aria-pressed:text-[var(--control-selected-fg)] focus-visible:ring-2";

function Choices({ label, values, selected, onSelect, format = String, ratio = false }: { label: string; values: string[]; selected?: string; onSelect: (value: string) => void; format?: (value: string) => string; ratio?: boolean }) {
    return (
        <div role="group" aria-label={label} className="flex flex-wrap gap-1.5">
            {values.map((value) => {
                const [w, h] = value.split(":").map(Number);
                return (
                    <button key={value} type="button" className={option} aria-pressed={selected === value} onClick={() => onSelect(value)}>
                        {ratio && w > 0 && h > 0 && <span aria-hidden="true" className="inline-block rounded-sm border border-current" style={{ width: 14 * Math.min(1, w / h), height: 14 * Math.min(1, h / w) }} />}
                        {format(value)}
                    </button>
                );
            })}
        </div>
    );
}

function NumericControl({ field, value, change, reset }: { field: ImageParameter; value?: ImageParameterValue; change: (v: number | undefined) => void; reset: () => void }) {
    const min = field.min ?? 0,
        max = field.max ?? 100;
    const current = typeof value === "number" ? value : undefined;
    return (
        <div className="min-w-0 space-y-1">
            <div className="flex items-center gap-1">
                <span className="mr-auto text-xs font-medium">{field.label}</span>
                {current !== undefined && (
                    <button type="button" className={action} aria-label={`重置${field.label}`} onClick={reset}>
                        <RotateCcw size={12} />
                    </button>
                )}
                <InputNumber
                    aria-label={field.label}
                    style={{ width: "5rem" }}
                    size="small"
                    placeholder="默认"
                    value={current ?? null}
                    min={min}
                    max={max}
                    step={field.step ?? 1}
                    precision={field.type === "integer" ? 0 : undefined}
                    onChange={(v) => change(v ?? undefined)}
                />
            </div>
            <input
                aria-label={`${field.label}滑块`}
                className="block h-4 w-full cursor-pointer accent-[var(--control-selected-fg)] focus-visible:ring-2"
                type="range"
                min={min}
                max={max}
                step={field.step ?? 1}
                value={current ?? min}
                onChange={(event) => change(event.currentTarget.valueAsNumber)}
            />
        </div>
    );
}

function StyleReferenceInput({ field, value, change }: { field: ImageParameter; value: string; change: (v: string) => void }) {
    // Never put a pasted, potentially signed URL in persisted creation preferences.
    const [draft, setDraft] = useState<string>();
    const invalid = draft !== undefined && !!draft.trim() && !safeStyleReference(draft);
    return (
        <div className="space-y-1">
            <div className="flex items-center gap-1.5">
                <Input
                    aria-label="风格参考"
                    allowClear
                    size="small"
                    maxLength={field.maxLength}
                    value={draft ?? value}
                    placeholder="数字风格码或公开 HTTPS 图片直链，空格分隔"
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
                    aria-pressed={value === "random"}
                    className={option}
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
                <div role="alert" className="text-xs text-destructive">
                    未应用此输入。请使用风格码或无查询参数、无授权信息的公开 HTTPS 直链。
                </div>
            )}
        </div>
    );
}

export function MidjourneySettingsPanel({ profile, config, prompt, referenceCount, showCount, showSize, showQuality, countLimit, onChange }: Props) {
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
    function control(name: string, label: string, flag: string, render: (field: ImageParameter) => ReactNode) {
        const field = fields.get(name);
        if (!field) return null;
        const hand = manual.get(name);
        return (
            <div key={name} className="min-w-0 space-y-1.5">
                <div className="flex flex-wrap items-center gap-1.5 font-medium">
                    {label}
                    <code className="font-mono font-normal text-muted-foreground">{flag}</code>
                </div>
                {hand !== undefined ? (
                    <div className="flex items-center gap-2 text-muted-foreground">
                        <span className="shrink-0">提示词指定</span>
                        <span className="truncate font-mono text-foreground">{name === "version" ? mjVersionLabel(hand) : name === "styleReference" && !safeStyleReference(hand) ? "请检查链接" : hand}</span>
                    </div>
                ) : (
                    render(field)
                )}
            </div>
        );
    }
    function numeric(name: string, flag: string) {
        const field = fields.get(name);
        if (!field) return null;
        if (manual.has(name)) return control(name, field.label, flag, () => null);
        return <NumericControl field={field} key={name} value={values[name]} reset={() => change(name)} change={(v) => change(name, v)} />;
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
    const reset = () => {
        setResetKey((k) => k + 1);
        if (showSize && fields.has("size")) onChange("size", profile.size.default);
        if (fields.has("imageResolution")) onChange("imageResolution", profile.resolution.default);
        onChange("imageParameters", "{}");
    };
    return (
        <section aria-label="Midjourney 生图参数" data-canvas-no-zoom data-canvas-wheel-scroll className="min-w-0 space-y-3 text-xs text-foreground" onPointerDown={(e) => e.stopPropagation()}>
            <div className="flex items-center gap-2">
                <h3 className="text-sm font-semibold">Midjourney</h3>
                <span className="text-muted-foreground">{mjVersionLabel(caps.version)} · 每组 4 张</span>
                <button type="button" className={`${action} ml-auto`} onClick={reset}>
                    <RotateCcw size={13} />
                    重置参数
                </button>
            </div>
            {control("version", "版本", "--v / --niji", () => (
                <Choices label="MJ 版本" values={versions} selected={String(values.version ?? "auto")} onSelect={(value) => change("version", value)} format={mjVersionLabel} />
            ))}
            {showSize && control("size", "画幅", "--ar", () => <Choices label="画幅比例" ratio values={ratios} selected={String(values.size ?? "auto")} onSelect={(value) => onChange("size", value)} format={(v) => (v === "auto" ? "自动" : v)} />)}
            <div className={columns}>
                {showSize && fields.has("imageResolution") && (caps.hd || values.imageResolution === "2k") && (
                    <div className="space-y-1.5">
                        <div className="font-medium">输出分辨率</div>
                        <Choices label="输出分辨率" values={resolutions} selected={String(values.imageResolution)} format={(v) => (v === "2k" ? "2K 高清" : "1K 标准")} onSelect={changeResolution} />
                    </div>
                )}
                {showQuality && control("mjQuality", "渲染质量", "--q", () => <Choices label="渲染质量" values={supports("mjQuality", mjQualities)} selected={String(values.mjQuality ?? "1")} onSelect={(v) => change("mjQuality", v)} />)}
                {showCount && maxGroups > 1 && fields.has("count") && (
                    <div className="flex items-center justify-between gap-2">
                        <span>生成组数 · 共 {groups * 4} 张</span>
                        <InputNumber
                            size="small"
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
            </div>
            <div className={`${columns} border-t border-border pt-3`}>
                {numeric("stylize", "--s")}
                {numeric("chaos", "--c")}
                {numeric("weird", "--w")}
                {numeric("exp", "--exp")}
                {["raw", "tile"].map((name) => {
                    const field = fields.get(name);
                    if (!field) return null;
                    return (
                        <div key={name} className="flex items-center gap-2">
                            <span className="font-medium">{field.label}</span>
                            <code className="mr-auto text-muted-foreground">--{name}</code>
                            {manual.has(name) ? <span className="text-muted-foreground">提示词指定</span> : <Switch size="sm" aria-label={field.label} checked={values[name] === true} onChange={(checked) => change(name, checked)} />}
                        </div>
                    );
                })}
                {control("seed", "固定种子", "--seed", (field) => (
                    <div className="flex items-center gap-1">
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
                        <button className={action} type="button" title="随机生成并固定种子" aria-label="随机生成并固定种子" onClick={() => change("seed", (field.min ?? 0) + Math.floor(Math.random() * ((field.max ?? 4294967295) - (field.min ?? 0) + 1)))}>
                            <Dices size={16} />
                        </button>
                        {values.seed !== undefined && (
                            <button className={action} type="button" aria-label="清空固定种子" onClick={() => change("seed")}>
                                <RotateCcw size={13} />
                            </button>
                        )}
                    </div>
                ))}
                {text("negativePrompt", "排除元素", "--no", "文字、水印、模糊")}
            </div>
            {(fields.has("styleReference") || fields.has("profile") || fields.has("imageWeight")) && (
                <div className="space-y-3 border-t border-border pt-3">
                    {control("styleReference", "风格参考", "--sref", (field) => (
                        <StyleReferenceInput key={resetKey} field={field} value={String(values.styleReference ?? "")} change={(v) => change("styleReference", v)} />
                    ))}
                    <div className={columns}>
                        {numeric("styleWeight", "--sw")}
                        {text("styleVersion", "风格参考版本", "--sv", "使用模型默认算法")}
                        {numeric("imageWeight", "--iw")}
                        {text("profile", "个性化代码", "--p", "已有的个性化或情绪板代码")}
                    </div>
                </div>
            )}
            <div className="sticky bottom-0 space-y-1.5 rounded-lg border border-border bg-popover p-2.5 text-popover-foreground">
                <div className="flex items-center gap-2">
                    <span className="font-medium">面板追加参数</span>
                    <span className="mr-auto font-mono text-muted-foreground tabular-nums">
                        {length} / {caps.maxLength}
                    </span>
                    {suffix && !errors.length && (
                        <button
                            type="button"
                            className={action}
                            onClick={async () => {
                                const success = await copy(suffix).catch(() => false);
                                setCopied(success ? suffix : "");
                                setCopyFailed(!success);
                            }}
                        >
                            {copied === suffix ? <Check size={13} /> : <Copy size={13} />}
                            {copied === suffix ? "已复制" : copyFailed ? "请手动复制" : "复制"}
                        </button>
                    )}
                </div>
                {errors.length ? (
                    <div role="alert" className="leading-relaxed text-destructive">
                        {errors[0]}
                    </div>
                ) : (
                    <code className="block max-h-20 overflow-y-auto font-mono leading-relaxed break-all select-text">{suffix || (manual.size ? "沿用提示词参数" : "使用渠道默认设置")}</code>
                )}
            </div>
        </section>
    );
}
