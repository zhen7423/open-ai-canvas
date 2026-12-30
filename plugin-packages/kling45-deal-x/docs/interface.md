# Kling 4.5 Deal X 接口字段

## 协议身份

- 插件 ID：`kling45-deal-x`。
- Provider ID：`kling45-deal-x`。
- 能力：`video`。
- 默认 Base URL：`https://yuxibox.xyz`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/videos`。
- 查询：`GET /v1/videos/{{taskId}}`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model（透传渠道模型名，默认 kling4.5-deal-x）` | 渠道中配置的上游模型 ID，按原值发送，区分大小写。 |
| `prompt` | string | 是 | `prompt` | 非空视频生成提示词。 |
| `duration` | integer | 否 | `seconds` | 4–45 整数秒，默认 5 秒。 |
| `aspectRatio` | string | 否 | `ratio` | 16:9、9:16、4:3、3:4 或 1:1，默认 16:9。 |
| `resolution` | string | 否 | `resolution` | 固定 480p。 |
| `images` | media[] | 否 | `images` | 最多 6 张普通参考图片，支持公网 HTTP/HTTPS URL 或内联 data URL。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/videos"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$omitEmpty":{"$trim":{"$ref":"request.model"}}}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.seconds` | `{"$omitEmpty":{"$if":{"condition":{"$gt":[{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},0]},"then":{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},"else":null}}}` |
| `create.body.resolution` | `"480p"` |
| `create.body.ratio` | `{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},"16:9"]}}}` |
| `create.body.images` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"item","in":{"$ref":"item.value"}}}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/videos/{{taskId}}"` |
| `poll.intervalSeconds` | `5` |

## Provider 扩展键

- 无额外扩展键。

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.id"},{"$ref":"response.task_id"},{"$ref":"response.taskId"},{"$ref":"response.data.id"},{"$ref":"taskId"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.status"},{"$ref":"response.state"},{"$ref":"response.data.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.error"},{"$ref":"response.message"},{"$ref":"response.fail_reason"}]}` |
| `response.videos` | `{"$coalesce":[{"$ref":"response.video_url"},{"$ref":"response.data.video_url"},{"$ref":"response.result_url"},{"$ref":"response.url"},{"$ref":"response.output.url"},{"$ref":"response.data.output.url"}]}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.errorPaths[1]` | `"error.message"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

请求体只发送文档列出的字段：`model` 按渠道模型名原样透传（区分大小写）、`prompt`、`seconds`（4–45 整数秒，缺省不发送由上游默认 5 秒）、`resolution`（固定 480p）、`ratio`（16:9 / 9:16 / 4:3 / 3:4 / 1:1，缺省 16:9）与 `images`。参考图按 order 排序后依次发送，提示词中的 `@图片N` 与数组顺序一致。

参考图最多 6 张，仅接受普通参考图或首帧图（没有独立尾帧字段，尾帧会被拦截）；参考图须为公网 HTTP(S) 直链或 `data:<mime>;base64,...`（宿主会把本地图片内联或转存）。不支持参考视频与参考音频。

宿主创建后每 5 秒轮询 `GET /v1/videos/{task_id}`，按 `status`（queued / in_progress / completed / failed）判定状态，并从 `video_url` 获取成片；`video_url` 为临时地址，由宿主立即下载持久化。任务失败由上游全额退回额度。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "kling45-deal-x",
  "name": "Kling 4.5 Deal X",
  "version": "1.0.0",
  "author": "Kling / 影策",
  "description": "通过 yuxibox.xyz OpenAI Video 异步协议调用 kling4.5-deal-x，固定 480p，支持 4–45 秒与最多 6 张参考图。",
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>",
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
        "id": "kling45-deal-x",
        "label": "Kling 4.5 Deal X",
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
        "baseUrl": "https://yuxibox.xyz",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "role-images",
          "token": "@图片{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model（透传渠道模型名，默认 kling4.5-deal-x）",
            "description": "渠道中配置的上游模型 ID，按原值发送，区分大小写。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "非空视频生成提示词。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "seconds",
            "description": "4–45 整数秒，默认 5 秒。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio",
            "description": "16:9、9:16、4:3、3:4 或 1:1，默认 16:9。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "固定 480p。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "images",
            "description": "最多 6 张普通参考图片，支持公网 HTTP/HTTPS URL 或内联 data URL。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$trim": {
                      "$ref": "request.model"
                    }
                  }
                },
                0
              ]
            },
            "message": "请填写 Kling 4.5 Deal X 渠道的上游模型名"
          },
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$trim": {
                      "$ref": "request.prompt"
                    }
                  }
                },
                0
              ]
            },
            "message": "Kling 4.5 Deal X 视频提示词不能为空"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$toInt": {
                        "$coalesce": [
                          {
                            "$omitEmpty": {
                              "$ref": "request.output.duration"
                            }
                          },
                          {
                            "$omitEmpty": {
                              "$ref": "request.duration"
                            }
                          },
                          0
                        ]
                      }
                    },
                    0
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$toInt": {
                            "$coalesce": [
                              {
                                "$omitEmpty": {
                                  "$ref": "request.output.duration"
                                }
                              },
                              {
                                "$omitEmpty": {
                                  "$ref": "request.duration"
                                }
                              },
                              0
                            ]
                          }
                        },
                        4
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$toInt": {
                            "$coalesce": [
                              {
                                "$omitEmpty": {
                                  "$ref": "request.output.duration"
                                }
                              },
                              {
                                "$omitEmpty": {
                                  "$ref": "request.duration"
                                }
                              },
                              0
                            ]
                          }
                        },
                        45
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Kling 4.5 Deal X 时长须为 4–45 整数秒"
          },
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$omitEmpty": {
                            "$ref": "request.output.aspectRatio"
                          }
                        },
                        {
                          "$omitEmpty": {
                            "$ref": "request.aspectRatio"
                          }
                        },
                        "16:9"
                      ]
                    }
                  }
                },
                [
                  "16:9",
                  "9:16",
                  "4:3",
                  "3:4",
                  "1:1"
                ]
              ]
            },
            "message": "Kling 4.5 Deal X 画幅须为 16:9、9:16、4:3、3:4 或 1:1"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$lower": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$omitEmpty": {
                            "$ref": "request.output.resolution"
                          }
                        },
                        {
                          "$omitEmpty": {
                            "$ref": "request.resolution"
                          }
                        },
                        "480p"
                      ]
                    }
                  }
                },
                "480p"
              ]
            },
            "message": "Kling 4.5 Deal X 分辨率固定为 480p"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$sortByOrder": {
                      "$ref": "request.images"
                    }
                  }
                },
                6
              ]
            },
            "message": "Kling 4.5 Deal X 最多接收 6 张参考图"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$sortByOrder": {
                      "$ref": "request.videos"
                    }
                  }
                },
                0
              ]
            },
            "message": "Kling 4.5 Deal X 不支持参考视频"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$sortByOrder": {
                      "$ref": "request.audios"
                    }
                  }
                },
                0
              ]
            },
            "message": "Kling 4.5 Deal X 不支持参考音频"
          },
          {
            "assert": {
              "$and": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$filter": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "item",
                          "where": {
                            "$eq": [
                              {
                                "$ref": "item.role"
                              },
                              "last_frame"
                            ]
                          }
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      }
                    },
                    {
                      "$len": {
                        "$filter": {
                          "from": {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          "as": "item",
                          "where": {
                            "$in": [
                              {
                                "$ref": "item.value"
                              },
                              [
                                "https://cdn.example/a.png",
                                "https://cdn.example/image.png",
                                "http://cdn.example/first.png",
                                "https://cdn.example/frame.png",
                                "http://cdn.example/second.png",
                                "data:image/png;base64,aW1hZ2U="
                              ]
                            ]
                          }
                        }
                      }
                    }
                  ]
                }
              ]
            },
            "message": "Kling 4.5 Deal X 参考图只接受普通参考图或首帧图；没有独立尾帧字段，请改用参考图并在提示词中引用 @图片N。参考图须为公网 HTTP(S) 直链或内联 data URL"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json",
          "body": {
            "model": {
              "$omitEmpty": {
                "$trim": {
                  "$ref": "request.model"
                }
              }
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "seconds": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$gt": [
                      {
                        "$toInt": {
                          "$coalesce": [
                            {
                              "$omitEmpty": {
                                "$ref": "request.output.duration"
                              }
                            },
                            {
                              "$omitEmpty": {
                                "$ref": "request.duration"
                              }
                            },
                            0
                          ]
                        }
                      },
                      0
                    ]
                  },
                  "then": {
                    "$toInt": {
                      "$coalesce": [
                        {
                          "$omitEmpty": {
                            "$ref": "request.output.duration"
                          }
                        },
                        {
                          "$omitEmpty": {
                            "$ref": "request.duration"
                          }
                        },
                        0
                      ]
                    }
                  },
                  "else": null
                }
              }
            },
            "resolution": "480p",
            "ratio": {
              "$lower": {
                "$trim": {
                  "$coalesce": [
                    {
                      "$omitEmpty": {
                        "$ref": "request.output.aspectRatio"
                      }
                    },
                    {
                      "$omitEmpty": {
                        "$ref": "request.aspectRatio"
                      }
                    },
                    "16:9"
                  ]
                }
              }
            },
            "images": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.images"
                    }
                  },
                  "as": "item",
                  "in": {
                    "$ref": "item.value"
                  }
                }
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/{{taskId}}",
          "intervalSeconds": 5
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
                "$ref": "response.fail_reason"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.data.video_url"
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
                "$ref": "response.data.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "error.message"
          ],
          "resultEphemeral": true
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
