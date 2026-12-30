export function fySeedanceSpec({ ref, omit, coalesce, addNumbers, map, filter, eq, gt, gte, lte, and, or, len, trim, lower, toInt, conditional, sorted, bearer, jsonCreate, asyncResponse }) {
  const model = ref("request.model");
  // Preview aliases select capabilities only. The gateway routes by the configured model ID.
  const preview = { $in: [lower(trim(model)), ["king-4.5-preview-x", "kling-4.5-preview-x", "nn-kling-4.5-preview-x"]] };
  const prompt = ref("request.prompt");
  const images = sorted(ref("request.images"));
  const videos = sorted(ref("request.videos"));
  const audios = sorted(ref("request.audios"));
  const media = { $concatArrays: [images, videos, audios] };
  const output = (field) => omit(ref(`request.output.${field}`));
  const durationSource = toInt(coalesce(output("duration"), omit(ref("request.duration")), 0));
  // Seedance keeps its original defaults. Preview-X explicitly requests 45 seconds.
  const hasDuration = gt(durationSource, 0);
  const previewRatio = lower(trim(coalesce(output("aspectRatio"), omit(ref("request.aspectRatio")), "16:9")));
  const ratioSource = lower(trim(coalesce(output("aspectRatio"), omit(ref("request.aspectRatio")), "")));
  const ratio = conditional({ $in: [ratioSource, ["", "auto", "adaptive"]] }, "auto", ratioSource);
  const resolutionSource = lower(trim(coalesce(output("resolution"), omit(ref("request.resolution")), conditional(preview, "480p", "720p"))));
  const resolution = {
    $switch: {
      cases: [
        { when: { $in: [resolutionSource, ["2k", "1440p"]] }, then: "2K" },
        { when: { $in: [resolutionSource, ["4k", "2160p"]] }, then: "4K" }
      ],
      default: resolutionSource
    }
  };
  const allMatch = (items, condition) => eq(len(filter(items, "item", condition)), len(items));
  const values = (items) => omit(map(items, "item", ref("item.value")));
  const reachable = or({ $publicHttpsUrl: ref("item.value") }, gt({ $countMatches: [ref("item.value"), "^data:"] }, 0));

  return {
    id: "fy-seedance-25", providerId: "fy-seedance-25", version: "1.3.0",
    name: "ZFZONE VIDEO", vendor: "ZFZONE", capability: "video",
    baseUrl: "https://8ip8.com", auth: bearer, requiresPublicMediaUrls: true,
    description: "ZFZONE VIDEO 支持 Seedance 2.5 多模态生成与 Kling 4.5 Preview-X 视频生成。",
    readmeIntro: "原 FY Seedance 2.5 满血协议原位升级，保留 fy-seedance-25 标识及原渠道。使用 ZFZONE 网关时，渠道地址填 https://zfzone.xyz，使用对应网关令牌。Preview-X 上游模型 ID 填 king-4.5-preview-x，默认 45 秒、480p、16:9；分辨率、时长、画幅、提示词长度与参考素材数量均由上游判断，本地不做白名单限制。按分辨率分档按条计费。Seedance 保留原模型名和多模态参考能力。切换模型时重新应用对应模型预设。",
    params: [
      ["model", "string", true, "model", "按渠道配置透传模型 ID，例如 king-4.5-preview-x。"],
      ["prompt", "string", true, "prompt", "提示词原样透传，内容和长度由上游判断。"],
      ["duration", "integer", false, "seconds", "整数秒，原样透传，不做上下限校验。Preview-X 未指定时默认 45；Seedance 未指定时不发送，由上游决定。"],
      ["aspectRatio", "string", false, "aspect_ratio / ratio", "Preview-X 默认 16:9，自动画幅为 adaptive；其他值原样透传。Seedance 使用 ratio。"],
      ["resolution", "string", false, "resolution", "原样透传；Preview-X 默认 480p，Seedance 默认 720p，可用档位由上游判断。"],
      ["images", "media[]", false, "images", "按顺序透传；数量和内容由上游判断。"],
      ["videos", "media[]", false, "video_refs", "按顺序透传；数量、大小和时长由上游判断。"],
      ["audios", "media[]", false, "audio_refs", "按顺序透传；数量、大小和时长由上游判断。"]
    ],
    videoReferences: { layout: "role-images", token: "@图片{n}", dramaTailFrame: "reference-image" },
    validations: [
      { assert: gt(len(trim(model)), 0), message: "请填写 ZFZONE VIDEO 渠道的上游模型名" },
      { assert: gt(len(trim(prompt)), 0), message: "请填写视频提示词" },
      { assert: allMatch(media, reachable), message: "FY Seedance 参考素材须使用公网 HTTPS 直链或内联 data URL" }
    ],
    create: jsonCreate("/v1/videos", {
      model: trim(model),
      prompt,
      resolution,
      seconds: omit(conditional(hasDuration, durationSource, conditional(preview, 45))),
      ratio: omit(conditional(preview, null, ratio)),
      aspect_ratio: omit(conditional(preview, conditional(eq(previewRatio, "auto"), "adaptive", previewRatio))),
      images: values(images),
      video_refs: values(videos),
      audio_refs: values(audios)
    }),
    poll: { method: "GET", path: "/v1/videos/{{taskId}}", intervalSeconds: 5 },
    result: { method: "GET", path: "/v1/videos/{{taskId}}/content", headers: { Accept: "video/mp4" } },
    response: asyncResponse("video", {
      taskId: coalesce(ref("response.id"), ref("response.task_id"), ref("response.taskId"), ref("response.data.id"), ref("taskId")),
      status: coalesce(ref("response.status"), ref("response.state"), ref("response.data.status"), "pending"),
      message: coalesce(ref("response.error.message"), ref("response.error"), ref("response.message"), ref("response.fail_reason")),
      videos: coalesce(ref("response.video_url"), ref("response.data.video_url"), ref("response.result_url"), ref("response.url"), ref("response.output.url"), ref("response.data.output.url")),
      errorPaths: ["error.code", "error.message"],
      resultEphemeral: true
    }),
    notes: [
      "Preview-X 未指定时长时发送 45。模型 ID 与网关分组中配置的名称保持一致，例如 king-4.5-preview-x。请求发送 model、prompt、resolution、seconds、aspect_ratio，以及有内容时的 images、video_refs、audio_refs；提示词长度、时长、分辨率、画幅、参考素材数量与角色均由上游判断，本地不做限制。未指定分辨率时为 480p，未指定画幅时为 16:9（自动画幅为 adaptive）。按分辨率分档的按条价格需在渠道模型中配置。",
      "Seedance 请求体发送：`model` 按渠道模型名原样透传（区分大小写），`prompt`、`resolution`（2k/1440p 会转换为 2K，4k/2160p 会转换为 4K，其余原样发送）、`seconds`（整数秒，未填时省略，由上游决定）、`ratio`（未填或 auto/adaptive 时发送 auto），以及 `images` / `video_refs` / `audio_refs` 三组参考素材。素材按 order 排序后依次发送，提示词中的 `@图片N` / `@视频N` / `@音频N` 与各自数组顺序一致。",
      "参考素材的类型、数量、大小、时长、角色组合和规格均不做本地校验，由上游判断；宿主只要求素材是公网 HTTPS 直链或内联 data URL（本地素材会按宿主规则内联或转存）。",
      "宿主创建后每 5 秒轮询 `GET /v1/videos/{task_id}`，按 `status`（queued / in_progress / completed / failed）判定状态，并从 `video_url` 获取成片；`video_url` 缺失时回退到 `GET /v1/videos/{task_id}/content` 拉取 MP4 文件流。任务失败由上游全额退回额度。"
    ].join("\n\n")
  };
}
