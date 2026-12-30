/**
 * 短剧个性化开关：账号「偏好设置 · 短剧个性化」存默认，新建作品继承、作品内可覆盖。
 * 字段与后端 production.Personalization 的 JSON 完全一致（innerVoiceMode/autoDesign/combatEnhance/
 * thrillerAtmosphere/dialogueToneTag/insertSceneDouble）。默认值保持现有技能行为逐字不变：
 * 心声闭嘴画外音、受限设计补全开、语气标注开；惊悚悬疑氛围档默认开（该档只作用于恐怖/悬疑场面，
 * 对对话戏无副作用；E14 回退教训：默认关导致灵异集丢失慢静悬置节拍），其余增强默认关。
 */
export type DramaInnerVoiceMode = "chibi" | "closed" | "visual";

export type DramaPersonalization = {
    /** 心声呈现：chibi Q版同镜开口；closed 闭嘴画外音（默认）；visual 纯画面不保留出声心声。 */
    innerVoiceMode: DramaInnerVoiceMode;
    /** 角色外观·声线自动设计补全：原文未写时受限补全（默认开）；关闭则留空忠于原文。 */
    autoDesign: boolean;
    /** 打戏·动作戏增强：动作/打斗场面默认采用打戏专精负载护栏与四拍节奏。 */
    combatEnhance: boolean;
    /** 惊悚悬疑氛围档：恐怖/悬疑场面默认采用慢静悬置＋每镜异常锚点的惊悚节拍（默认开）。 */
    thrillerAtmosphere: boolean;
    /** 台词语气标注：分镜 action 带「画面词｜语气词」两段式（默认开）；关闭只写画面动作。 */
    dialogueToneTag: boolean;
    /** 插入场翻倍额度：回忆/闪回/梦境等插入场时长额度翻倍。 */
    insertSceneDouble: boolean;
};

export const DEFAULT_DRAMA_PERSONALIZATION: DramaPersonalization = {
    innerVoiceMode: "closed",
    autoDesign: true,
    combatEnhance: false,
    thrillerAtmosphere: true,
    dialogueToneTag: true,
    insertSceneDouble: false,
};

const INNER_VOICE_MODES: readonly DramaInnerVoiceMode[] = ["chibi", "closed", "visual"];

/** 合并默认并校验枚举/布尔，容忍旧快照缺字段或脏值。 */
export function normalizeDramaPersonalization(value?: Partial<DramaPersonalization> | null): DramaPersonalization {
    const source = value ?? {};
    const bool = (input: unknown, fallback: boolean) => (typeof input === "boolean" ? input : fallback);
    return {
        innerVoiceMode: INNER_VOICE_MODES.includes(source.innerVoiceMode as DramaInnerVoiceMode) ? (source.innerVoiceMode as DramaInnerVoiceMode) : DEFAULT_DRAMA_PERSONALIZATION.innerVoiceMode,
        autoDesign: bool(source.autoDesign, DEFAULT_DRAMA_PERSONALIZATION.autoDesign),
        combatEnhance: bool(source.combatEnhance, DEFAULT_DRAMA_PERSONALIZATION.combatEnhance),
        thrillerAtmosphere: bool(source.thrillerAtmosphere, DEFAULT_DRAMA_PERSONALIZATION.thrillerAtmosphere),
        dialogueToneTag: bool(source.dialogueToneTag, DEFAULT_DRAMA_PERSONALIZATION.dialogueToneTag),
        insertSceneDouble: bool(source.insertSceneDouble, DEFAULT_DRAMA_PERSONALIZATION.insertSceneDouble),
    };
}

/** 旧作品只有 chibiInnerVoice 布尔时映射成心声档位，其余取默认。 */
export function personalizationFromLegacy(chibiInnerVoice?: boolean): DramaPersonalization {
    return { ...DEFAULT_DRAMA_PERSONALIZATION, innerVoiceMode: chibiInnerVoice ? "chibi" : "closed" };
}

/** 作品个性化：优先用已记录的 personalization；缺省回退旧 Q 版字段，再回退账号默认。 */
export function resolveDramaPersonalization(settings: { personalization?: Partial<DramaPersonalization> | null; chibiInnerVoice?: boolean }, accountDefault?: DramaPersonalization): DramaPersonalization {
    if (settings.personalization) return normalizeDramaPersonalization(settings.personalization);
    if (typeof settings.chibiInnerVoice === "boolean") return personalizationFromLegacy(settings.chibiInnerVoice);
    return normalizeDramaPersonalization(accountDefault);
}

export const INNER_VOICE_MODE_LABEL: Record<DramaInnerVoiceMode, { title: string; detail: string }> = {
    closed: { title: "闭嘴画外音", detail: "心理信息保留为出声心声，画面全程闭嘴＋可见反应（默认）" },
    chibi: { title: "Q版同镜", detail: "为主要角色各建一条“角色名·Q版”条目，心声由 Q 版小人出镜开口说" },
    visual: { title: "纯画面", detail: "不保留出声心声，心理信息改由对手台词或可见动作承接" },
};

/** 五个布尔开关的文案：作品级个性化卡与新建页共用（硬编码中文，与现有 drama 字段一致）。 */
export const PERSONALIZATION_SWITCH_LABEL: Array<{ key: Exclude<keyof DramaPersonalization, "innerVoiceMode">; title: string; detail: string }> = [
    { key: "autoDesign", title: "角色外观·声线自动设计补全", detail: "原文未写外貌/声线时按身份受限补全；关闭则留空，严格忠于原文" },
    { key: "combatEnhance", title: "打戏·动作戏增强", detail: "动作/打斗场面默认采用打戏专精负载护栏与四拍节奏，适合武打/玄幻题材" },
    { key: "thrillerAtmosphere", title: "惊悚悬疑氛围档", detail: "恐怖/悬疑场面默认采用慢镜静止留白＋每镜异常锚点的惊悚节拍" },
    { key: "dialogueToneTag", title: "台词语气标注", detail: "分镜动作带「画面词｜语气词」两段式；关闭得到干净画面描述" },
    { key: "insertSceneDouble", title: "插入场翻倍额度", detail: "回忆/闪回/梦境等插入场时长额度翻倍，适合插叙较多的短剧" },
];
