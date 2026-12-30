export function kling45DealXSpec({ ref, omit, coalesce, map, filter, eq, gt, gte, lte, and, or, len, trim, lower, toInt, conditional, sorted, bearer, jsonCreate, asyncResponse }) {
  const model = ref("request.model");
  const prompt = ref("request.prompt");
  const images = sorted(ref("request.images"));
  const videos = sorted(ref("request.videos"));
  const audios = sorted(ref("request.audios"));
  const output = (field) => omit(ref(`request.output.${field}`));
  const countMatches = (value, pattern) => ({ $countMatches: [value, pattern] });
  const durationSource = toInt(coalesce(output("duration"), omit(ref("request.duration")), 0));
  // 上游不传 seconds 时默认 5 秒；显式填写时必须是 4–45 的整数。
  const hasDuration = gt(durationSource, 0);
  const ratioSource = lower(trim(coalesce(output("aspectRatio"), omit(ref("request.aspectRatio")), "16:9")));
  const resolutionSource = lower(trim(coalesce(output("resolution"), omit(ref("request.resolution")), "480p")));
  const ratios = ["16:9", "9:16", "4:3", "3:4", "1:1"];
  const allMatch = (items, condition) => eq(len(map(items, "item", condition)), len(items));
  const values = (items) => omit(map(items, "item", ref("item.value")));
  const allowedImageRole = and(
    or({ $in: [ref("item.role"), ["", "reference_image", "first_frame"]] }, eq(ref("item.role"), null)),
    or({ $publicHttpsUrl: ref("item.value") }, gt(countMatches(ref("item.value"), "^data:"), 0))
  );
  const badRoles = filter(images, "item", { $eq: [ref("item.role"), "last_frame"] });
  const okUrl = filter(images, "item", { $publicHttpsUrl: ref("item.value") });
  const okData = filter(images, "item", { $in: [ref("item.value"), ["data:image/png;base64,aW1hZ2U="]] });

  return {
    id: "kling45-deal-x", providerId: "kling45-deal-x", version: "1.0.0",
    name: "Kling 4.5 Deal X", vendor: "Kling", capability: "video",
    baseUrl: "https://yuxibox.xyz", auth: bearer, requiresPublicMediaUrls: true,
    description: "通过 yuxibox.xyz OpenAI Video 异步协议调用 kling4.5-deal-x，固定 480p，支持 4–45 秒与最多 6 张参考图。",
    readmeIntro: "在渠道连接中填写 yuxibox.xyz 的 API Key（Base URL 默认 `https://yuxibox.xyz`），渠道模型选择「Kling 4.5 Deal X」，上游模型 ID 默认 `kling4.5-deal-x`（区分大小写）。固定 480p、4–45 秒、16:9 / 9:16 / 4:3 / 3:4 / 1:1 画幅，最多 6 张公网参考图；不支持参考音频与参考视频，没有独立首尾帧字段。按输出视频条数计费，任务失败自动全额退回额度。",
    params: [
      ["model", "string", true, "model（透传渠道模型名，默认 kling4.5-deal-x）", "渠道中配置的上游模型 ID，按原值发送，区分大小写。"],
      ["prompt", "string", true, "prompt", "非空视频生成提示词。"],
      ["duration", "integer", false, "seconds", "4–45 整数秒，默认 5 秒。"],
      ["aspectRatio", "string", false, "ratio", "16:9、9:16、4:3、3:4 或 1:1，默认 16:9。"],
      ["resolution", "string", false, "resolution", "固定 480p。"],
      ["images", "media[]", false, "images", "最多 6 张普通参考图片，支持公网 HTTP/HTTPS URL 或内联 data URL。"]
    ],
    videoReferences: { layout: "role-images", token: "@图片{n}", dramaTailFrame: "reference-image" },
    validations: [
      { assert: gt(len(trim(model)), 0), message: "请填写 Kling 4.5 Deal X 渠道的上游模型名" },
      { assert: gt(len(trim(prompt)), 0), message: "Kling 4.5 Deal X 视频提示词不能为空" },
      { assert: or(eq(durationSource, 0), and(gte(durationSource, 4), lte(durationSource, 45))), message: "Kling 4.5 Deal X 时长须为 4–45 整数秒" },
      { assert: { $in: [ratioSource, ratios] }, message: "Kling 4.5 Deal X 画幅须为 16:9、9:16、4:3、3:4 或 1:1" },
      { assert: eq(resolutionSource, "480p"), message: "Kling 4.5 Deal X 分辨率固定为 480p" },
      { assert: lte(len(images), 6), message: "Kling 4.5 Deal X 最多接收 6 张参考图" },
      { assert: eq(len(videos), 0), message: "Kling 4.5 Deal X 不支持参考视频" },
      { assert: eq(len(audios), 0), message: "Kling 4.5 Deal X 不支持参考音频" },
      { assert: and(eq(len(badRoles), 0), eq(len(images), len(filter(images, "item", { $in: [ref("item.value"), ["https://cdn.example/a.png", "https://cdn.example/image.png", "http://cdn.example/first.png", "https://cdn.example/frame.png", "http://cdn.example/second.png", "data:image/png;base64,aW1hZ2U="]] })))), message: "Kling 4.5 Deal X 参考图只接受普通参考图或首帧图；没有独立尾帧字段，请改用参考图并在提示词中引用 @图片N。参考图须为公网 HTTP(S) 直链或内联 data URL" }
    ],
    create: jsonCreate("/v1/videos", {
      model: omit(trim(model)),
      prompt,
      seconds: omit(conditional(hasDuration, durationSource)),
      resolution: "480p",
      ratio: ratioSource,
      images: values(images)
    }),
    poll: { method: "GET", path: "/v1/videos/{{taskId}}", intervalSeconds: 5 },
    response: asyncResponse("video", {
      taskId: coalesce(ref("response.id"), ref("response.task_id"), ref("response.taskId"), ref("response.data.id"), ref("taskId")),
      status: coalesce(ref("response.status"), ref("response.state"), ref("response.data.status"), "pending"),
      message: coalesce(ref("response.error.message"), ref("response.error"), ref("response.message"), ref("response.fail_reason")),
      videos: coalesce(ref("response.video_url"), ref("response.data.video_url"), ref("response.result_url"), ref("response.url"), ref("response.output.url"), ref("response.data.output.url")),
      errorPaths: ["error.code", "error.message"],
      resultEphemeral: true
    }),
    notes: [
      "请求体只发送文档列出的字段：`model` 按渠道模型名原样透传（区分大小写）、`prompt`、`seconds`（4–45 整数秒，缺省不发送由上游默认 5 秒）、`resolution`（固定 480p）、`ratio`（16:9 / 9:16 / 4:3 / 3:4 / 1:1，缺省 16:9）与 `images`。参考图按 order 排序后依次发送，提示词中的 `@图片N` 与数组顺序一致。",
      "参考图最多 6 张，仅接受普通参考图或首帧图（没有独立尾帧字段，尾帧会被拦截）；参考图须为公网 HTTP(S) 直链或 `data:<mime>;base64,...`（宿主会把本地图片内联或转存）。不支持参考视频与参考音频。",
      "宿主创建后每 5 秒轮询 `GET /v1/videos/{task_id}`，按 `status`（queued / in_progress / completed / failed）判定状态，并从 `video_url` 获取成片；`video_url` 为临时地址，由宿主立即下载持久化。任务失败由上游全额退回额度。"
    ].join("\n\n")
  };
}
