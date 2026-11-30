<!-- 本文件由人工维护；构建时会自动在末尾追加「Manifest 完整接口定义」契约块，请勿手写该块。 -->
# 棱镜 Seedance 视频 接口

## 协议身份

- 插件 ID / Provider ID：`prism-seedance`
- 默认 Base URL：`https://api.seed-4k.com`
- 鉴权：`Authorization: Bearer <apiKey>`
- 创建：`POST /v1/videos`
- 查询：`GET /v1/videos/{id}`
- 下载：`GET /v1/videos/{id}/content`
- 取消：`POST /v1/videos/{id}/cancel`
- 排队：`GET /api/queue/status/{trace_id}`（创建请求尚未返回完整 JSON 时可查询名次）

渠道配置只需填写 `apiKey`（API Key，`sk-` 开头）。每次创建都会自动带上唯一的 `X-Trace-Id`，由宿主按任务生成，不需要手动填写。

## 创建请求

插件以 JSON 发送以下字段，`model` 与 `prompt` 必填：

| 参数 | 上游字段 | 说明 |
| --- | --- | --- |
| `model` | `model` | 公开模型 ID，例如 `seedance2.5`、`seedance2.5flash`、`seedance2.5-buff`、`seedance2.0`、`seedance2.0mini`、`seedance2.0fast`、`seedance2.5-deff`、`seedance2.5-fuli`。 |
| `prompt` | `prompt` | 视频提示词。 |
| `duration` | `duration_seconds` | 输出时长（秒）。不传时使用上游该模型的默认时长。 |
| `aspectRatio` | `aspect_ratio` | 画幅比例：`16:9`、`9:16`、`1:1`、`4:3`、`3:4`、`21:9`。 |
| `resolution` | `resolution` | 输出分辨率：`480p`、`720p`、`1080p`、`4k`，按模型支持范围填写。 |
| `fps` | `fps` | 帧率，可填 `24fps`、`60fps` 或数字；不传即 24fps。 |
| `referenceType` | `reference_type` | 参考类型，默认 `omni`（全能参考）；仅 `seedance2.0mini` 支持 `first_last`。 |
| `line` | `line` | 线路，`agent_plan` 或 `standard`；默认 `agent_plan`。 |
| `providerOptions` | 扩展 | 专属扩展字段，见下文。 |

`duration` 大于 0 时以整数 `duration_seconds` 发送，为 0 或未设置时省略该字段，交由上游按模型默认值处理。`aspectRatio`、`resolution`、`fps` 为空时字段整体省略，避免向上游发送空串。

## 参考素材（images / videos / audios）

`images`、`videos`、`audios` 分别映射到 `reference_media` 数组中的 `image`、`video`、`audio` 项，每项结构为 `{ "type": "image|video|audio", "url": <公网 URL 或 data URL>, "order": <从 1 开始的序号> }`。

序号按图片、视频、音频的顺序全局连续编号；纯文字生成时 `reference_media` 整体省略。参考素材通过公网 URL 或 data URL 发送，请优先使用可被上游访问的 HTTPS 地址。

各模型参考素材上限（图片 / 视频 / 音频，总素材数）：

- `seedance2.5`、`seedance2.5-buff`、`seedance2.5-deff`、`seedance2.5-fuli`：30 / 10 / 10，合计 50
- `seedance2.5flash`：10 / 5 / 5，合计 20
- `seedance2.0`：9 / 3 / 3（Standard 合计 15）
- `seedance2.0mini`、`seedance2.0fast`：Agent 合计 12

## 线路（line）与档位

`line` 默认 `agent_plan`；`seedance2.0`、`seedance2.0mini`、`seedance2.5` 也可选择 `standard`。`seedance2.0fast`、`seedance2.5flash`、`seedance2.5-buff`、`seedance2.5-deff`、`seedance2.5-fuli` 仅支持 Agent 线路。

- 时长：`seedance2.0` / `seedance2.0mini` / `seedance2.0fast` 为 4–15 秒（默认 4）；`seedance2.5`、`seedance2.5flash`、`seedance2.5-buff`、`seedance2.5-deff` 为 4–30 秒（默认 20）；`seedance2.5-fuli` 为 4–30 秒（默认 5）。
- 分辨率：`seedance2.5-buff` 只支持 480p / 720p / 1080p（不含 4k）；`seedance2.5-deff` 支持 720p / 1080p / 4k；`seedance2.5-fuli` 仅 720p。
- 帧率：720p / 1080p 在 Agent 线路可选 24 / 48 / 60 / 120 / 240fps；480p 与 4k 仅 24fps；Standard 线路仅 24fps。

## 扩展（providerOptions）

- `providerOptions` 下可覆盖 `line`、`referenceType`、`fps`，也可通过 `body` 或 `extra_body` 追加原始请求字段；扩展对象与标准字段合并，扩展对象中的同名字段优先。

## 轮询、下载与取消

创建响应中的 `id` 是后续查询使用的任务 ID；创建只有在响应无 error 且包含 `id` 时才算成功，读取完整响应体后再解析。创建等待容量时可查询 `GET /api/queue/status/{trace_id}` 取得名次，`queue_position=1` 表示第一位，不要重复提交。创建成功后建议每 15–30 秒查询一次 `GET /v1/videos/{id}`，直到状态为 `completed`；高帧率与长时长任务应放宽总超时到约 60 分钟。完成后可携带同一 API Key 请求 `GET /v1/videos/{id}/content` 下载 `video/mp4` 成品；任务未完成时可调用 `POST /v1/videos/{id}/cancel` 取消。

## 响应

插件把上游状态映射为平台统一状态：`queued` 视为排队，`running` / `processing` 视为处理中，`succeeded` / `completed` 视为成功，`failed` / `expired` 视为失败，`cancelled` 视为取消。成功时优先从查询响应的 `video_url`、`content.video_url`、`output.url` 等字段读取成品地址，其次走 `/content` 二进制下载。错误信息从 `error.code`、`error.message`、`detail` 等字段读取；未完成前请勿重复提交。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "prism-seedance",
  "name": "棱镜 Seedance 视频",
  "version": "1.0.1",
  "author": "棱镜 / 影策",
  "description": "棱镜（api.seed-4k.com）Seedance 系列视频生成任务协议，创建任务后轮询取结果。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "prism-seedance",
        "label": "棱镜 Seedance 视频",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://api.seed-4k.com",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "reference-media",
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "公开模型 ID，例如 seedance2.5、seedance2.5flash、seedance2.0 等。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频提示词。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration_seconds",
            "description": "输出时长（秒）；不传时使用上游该模型的默认时长。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio",
            "description": "画幅比例：16:9、9:16、1:1、4:3、3:4 或 21:9。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "输出分辨率：480p、720p、1080p 或 4k，按模型支持范围填写。"
          },
          {
            "name": "fps",
            "type": "string",
            "required": false,
            "mapping": "fps",
            "description": "帧率，可填 24fps、60fps 或数字；仅 Agent 线路且 720p/1080p 支持高帧率。"
          },
          {
            "name": "referenceType",
            "type": "string",
            "required": false,
            "mapping": "reference_type",
            "description": "参考类型，默认 omni（全能参考）；仅 seedance2.0mini 支持 first_last。"
          },
          {
            "name": "line",
            "type": "string",
            "required": false,
            "mapping": "line",
            "description": "线路，agent_plan 或 standard；默认 agent_plan，仅 seedance2.0、seedance2.0mini、seedance2.5 可选 standard。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "reference_media[image]",
            "description": "参考图片；按 order 组装为 reference_media 的 image 项。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "reference_media[video]",
            "description": "参考视频；组装为 reference_media 的 video 项。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "reference_media[audio]",
            "description": "参考音频；组装为 reference_media 的 audio 项。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "棱镜专属扩展字段，可覆盖 line、reference_type、fps，或通过 body/extra_body 追加请求字段。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json",
          "headers": {
            "X-Trace-Id": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "line": {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.prism-seedance.line"
                    },
                    "agent_plan"
                  ]
                },
                "prompt": {
                  "$ref": "request.prompt"
                },
                "reference_type": {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.prism-seedance.referenceType"
                    },
                    "omni"
                  ]
                },
                "duration_seconds": {
                  "$if": {
                    "condition": {
                      "$gt": [
                        {
                          "$ref": "request.duration"
                        },
                        0
                      ]
                    },
                    "then": {
                      "$toInt": {
                        "$ref": "request.duration"
                      }
                    },
                    "else": null
                  }
                },
                "aspect_ratio": {
                  "$omitEmpty": {
                    "$ref": "request.aspectRatio"
                  }
                },
                "resolution": {
                  "$omitEmpty": {
                    "$ref": "request.resolution"
                  }
                },
                "fps": {
                  "$omitEmpty": {
                    "$ref": "request.providerOptions.prism-seedance.fps"
                  }
                },
                "reference_media": {
                  "$omitEmpty": {
                    "$concatArrays": [
                      {
                        "$map": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "media",
                          "in": {
                            "type": "image",
                            "url": {
                              "$ref": "media.value"
                            },
                            "order": {
                              "$add": [
                                {
                                  "$ref": "mediaIndex"
                                },
                                1
                              ]
                            }
                          }
                        }
                      },
                      {
                        "$map": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.videos"
                            }
                          },
                          "as": "media",
                          "in": {
                            "type": "video",
                            "url": {
                              "$ref": "media.value"
                            },
                            "order": {
                              "$add": [
                                {
                                  "$ref": "mediaIndex"
                                },
                                {
                                  "$len": {
                                    "$ref": "request.images"
                                  }
                                },
                                1
                              ]
                            }
                          }
                        }
                      },
                      {
                        "$map": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.audios"
                            }
                          },
                          "as": "media",
                          "in": {
                            "type": "audio",
                            "url": {
                              "$ref": "media.value"
                            },
                            "order": {
                              "$add": [
                                {
                                  "$ref": "mediaIndex"
                                },
                                {
                                  "$len": {
                                    "$ref": "request.images"
                                  }
                                },
                                {
                                  "$len": {
                                    "$ref": "request.videos"
                                  }
                                },
                                1
                              ]
                            }
                          }
                        }
                      }
                    ]
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.prism-seedance.body"
                  },
                  {
                    "$ref": "request.providerOptions.prism-seedance.extra_body"
                  },
                  {}
                ]
              }
            ]
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}",
          "contentType": "application/json"
        },
        "cancel": {
          "method": "POST",
          "path": "/v1/videos/{{taskId}}/cancel",
          "contentType": "application/json"
        },
        "result": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}/content",
          "headers": {
            "Accept": "video/mp4"
          }
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.taskId"
              },
              {
                "$ref": "response.data.id"
              },
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.status"
              },
              {
                "$ref": "response.state"
              },
              {
                "$ref": "response.task_status"
              },
              {
                "$ref": "response.data.status"
              },
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.error"
              },
              {
                "$ref": "response.message"
              },
              {
                "$ref": "response.msg"
              },
              {
                "$ref": "response.fail_reason"
              },
              {
                "$ref": "response.detail"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.content.video_url"
              },
              {
                "$ref": "response.metadata.url"
              },
              {
                "$ref": "response.videoUrl"
              },
              {
                "$ref": "response.result_url"
              },
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.output.url"
              },
              {
                "$ref": "response.output.video_url"
              },
              {
                "$ref": "response.result.video_url"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.data.url"
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "error.message",
            "detail"
          ],
          "messagePaths": [
            "error.message",
            "error",
            "message",
            "msg",
            "fail_reason",
            "detail"
          ],
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
