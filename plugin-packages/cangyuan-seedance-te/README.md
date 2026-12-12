# 沧元 Seedance 2.5 TE

在渠道里选择「沧元 Seedance 2.5 TE」，填写沧元算力 API Key，并把渠道模型填成上游真实模型名（默认 `seedance-2.5-TE`，其他模型名同样会原样透传，不做白名单校验）。按条计费，文档参考价：720P ¥3.8、1080P ¥14.8、4K ¥19.8，时长 5–30 秒。参考素材只接受参考图 / 参考视频 / 参考音频，不支持首尾帧；1080P 与 4K 一般只允许 1:1、16:9、9:16。成人向提示词会被上游直接拒绝，请在提示词侧规避。

后端从生成的 `cangyuan-seedance-te.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

完整接口见 [docs/interface.md](docs/interface.md)。
