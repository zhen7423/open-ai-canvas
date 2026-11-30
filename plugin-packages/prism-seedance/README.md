# 棱镜 Seedance 视频

该独立视频协议插件对接棱镜（`https://api.seed-4k.com`）的 Seedance 系列视频生成任务 API，创建任务后轮询取结果。

在渠道配置中选择「棱镜 Seedance 视频」，填写棱镜 API Key（`sk-...`）。创建使用 `POST /v1/videos`，查询使用 `GET /v1/videos/{id}`，成品下载使用 `GET /v1/videos/{id}/content`，取消使用 `POST /v1/videos/{id}/cancel`。

支持模型：`seedance2.0`、`seedance2.0mini`、`seedance2.0fast`、`seedance2.5`、`seedance2.5flash`、`seedance2.5-buff`、`seedance2.5-deff`、`seedance2.5-fuli`。

接口细节见 [docs/interface.md](docs/interface.md)。
