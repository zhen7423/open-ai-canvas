# Kling 4.5 Deal X

在渠道连接中填写 yuxibox.xyz 的 API Key（Base URL 默认 `https://yuxibox.xyz`），渠道模型选择「Kling 4.5 Deal X」，上游模型 ID 默认 `kling4.5-deal-x`（区分大小写）。固定 480p、4–45 秒、16:9 / 9:16 / 4:3 / 3:4 / 1:1 画幅，最多 6 张公网参考图；不支持参考音频与参考视频，没有独立首尾帧字段。按输出视频条数计费，任务失败自动全额退回额度。

后端从生成的 `kling45-deal-x.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

完整接口见 [docs/interface.md](docs/interface.md)。
