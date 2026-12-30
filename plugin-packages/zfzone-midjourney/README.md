# ZFZONE Midjourney

在影策导入此协议，渠道地址填 https://zfzone.xyz，使用 ZFZONE 的网关令牌。新建 mj-fast、mj-relax 两个图片模型，均绑定 zfzone-midjourney。mj-fast 或 mj-relax，速度由模型决定。每次提交一组，保存四张独立图片。请按次配置两个模型各自的 imageResolution 分档价格，1k 标准，2k 原生高清。不要配置按输出张数计费。

后端从生成的 `zfzone-midjourney.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

完整接口见 [docs/interface.md](docs/interface.md)。
