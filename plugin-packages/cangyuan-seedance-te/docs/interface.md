# 沧元 Seedance 2.5 TE 接口字段

## 协议身份

- 插件 ID：`cangyuan-seedance-te`。
- Provider ID：`cangyuan-seedance-te`。
- 能力：`video`。
- 默认 Base URL：`https://direct-api.cangyuansuanli.cn`。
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
| `model` | string | 是 | `model（透传渠道模型名，默认 seedance-2.5-TE）` | 渠道中确认的上游模型 ID，插件按请求原样发送；宿主会把模型 ID 统一转小写，请使用上游可接受的小写形式。 |
| `prompt` | string | 是 | `prompt` | 视频提示词。 |
| `aspectRatio` | string | 否 | `aspect_ratio` | 本次生成的画幅，1080P 与 4K 只允许 1:1 / 16:9 / 9:16。 |
| `duration` | integer | 否 | `duration` | 本次生成的时长（秒），5–30。 |
| `resolution` | string | 否 | `resolution` | 本次生成的分辨率：720P / 1080P / 4K。 |
| `images` | media[] | 否 | `reference_image_urls` | 参考图公网 HTTPS 直链，按顺序编号，最多 30 张。 |
| `videos` | media[] | 否 | `reference_videos` | 参考视频公网 HTTPS 直链，最多 10 段。 |
| `audios` | media[] | 否 | `reference_audios` | 参考音频公网 HTTPS 直链，最多 10 段。 |
| `providerOptions` | object | 否 | `同上字段的可选覆盖` | 插件命名空间内的厂商扩展字段。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/videos"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$omitEmpty":{"$lower":{"$trim":{"$ref":"request.model"}}}}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.aspect_ratio` | `{"$omitEmpty":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},{"$omitEmpty":{"$ref":"request.extra.aspect_ratio"}},""]}}` |
| `create.body.duration` | `{"$if":{"condition":{"$gt":[{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},0]},"then":{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},"else":null}}` |
| `create.body.resolution` | `{"$omitEmpty":{"$upper":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.resolution"}},{"$omitEmpty":{"$ref":"request.resolution"}},{"$omitEmpty":{"$ref":"request.extra.resolution"}},"720P"]}}}}` |
| `create.body.reference_image_urls` | `{"$if":{"condition":{"$gt":[{"$len":{"$sortByOrder":{"$ref":"request.images"}}},0]},"then":{"$map":{"from":{"$sortByOrder":{"$sortByOrder":{"$ref":"request.images"}}},"as":"item","in":{"$ref":"item.url"}}},"else":null}}` |
| `create.body.reference_videos` | `{"$if":{"condition":{"$gt":[{"$len":{"$sortByOrder":{"$ref":"request.videos"}}},0]},"then":{"$map":{"from":{"$sortByOrder":{"$sortByOrder":{"$ref":"request.videos"}}},"as":"item","in":{"$ref":"item.url"}}},"else":null}}` |
| `create.body.reference_audios` | `{"$if":{"condition":{"$gt":[{"$len":{"$sortByOrder":{"$ref":"request.audios"}}},0]},"then":{"$map":{"from":{"$sortByOrder":{"$sortByOrder":{"$ref":"request.audios"}}},"as":"item","in":{"$ref":"item.url"}}},"else":null}}` |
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
| `response.message` | `{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.message"},{"$ref":"response.fail_reason"}]}` |
| `response.videos` | `{"$coalesce":[{"$ref":"response.video_url"},{"$ref":"response.data.video_url"},{"$ref":"response.result_url"},{"$ref":"response.output.url"},{"$ref":"response.data.output.url"}]}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.errorPaths[1]` | `"error.message"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

创建只发送文档列出的字段：model 透传渠道里配置的上游模型名（宿主已把模型 ID 转小写，留空即不发送），可选 aspect_ratio、duration、resolution，以及 reference_image_urls / reference_videos / reference_audios 三组公网 HTTPS 直链。参考素材按 order 排序后依次发送，提示词里的「参考图N」与图片顺序一致。插件不会发送上游未列出的字段，也不接首尾帧：1080P 与 4K 仅接受 1:1、16:9、9:16；720P 放宽到 21:9、4:3、3:4 等推荐画幅。上游对血腥、色情等违规内容拦截严格。宿主创建后每 5 秒轮询 `GET /v1/videos/{task_id}` 并根据 data.status 判定成功、失败或继续等待。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "cangyuan-seedance-te",
  "name": "沧元 Seedance 2.5 TE",
  "version": "1.1.0",
  "author": "沧元算力 / 影策",
  "description": "通过沧元算力 /v1/videos 接口按条生成 Seedance 视频，支持模型名透传、5–30 秒与 720P/1080P/4K 多档分辨率。",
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
        "id": "cangyuan-seedance-te",
        "label": "沧元 Seedance 2.5 TE",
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
        "baseUrl": "https://direct-api.cangyuansuanli.cn",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "legacy-reference-image-urls",
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model（透传渠道模型名，默认 seedance-2.5-TE）",
            "description": "渠道中确认的上游模型 ID，插件按请求原样发送；宿主会把模型 ID 统一转小写，请使用上游可接受的小写形式。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频提示词。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio",
            "description": "本次生成的画幅，1080P 与 4K 只允许 1:1 / 16:9 / 9:16。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "本次生成的时长（秒），5–30。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "本次生成的分辨率：720P / 1080P / 4K。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "reference_image_urls",
            "description": "参考图公网 HTTPS 直链，按顺序编号，最多 30 张。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "reference_videos",
            "description": "参考视频公网 HTTPS 直链，最多 10 段。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "reference_audios",
            "description": "参考音频公网 HTTPS 直链，最多 10 段。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "同上字段的可选覆盖",
            "description": "插件命名空间内的厂商扩展字段。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$lower": {
                      "$trim": {
                        "$ref": "request.model"
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "请填写沧元 Seedance 渠道的上游模型名"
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
            "message": "请填写沧元 Seedance 视频提示词"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "$media"
                      },
                      "as": "item",
                      "where": {
                        "$in": [
                          {
                            "$ref": "item.role"
                          },
                          [
                            "reference_image",
                            "reference_video",
                            "reference_audio",
                            "reference_voice"
                          ]
                        ]
                      }
                    }
                  }
                },
                {
                  "$len": {
                    "$ref": "$media"
                  }
                }
              ]
            },
            "message": "沧元 Seedance 只接受参考图 / 参考视频 / 参考音频，不支持首帧或尾帧"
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
                30
              ]
            },
            "message": "沧元 Seedance 最多接收 30 张参考图"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$sortByOrder": {
                      "$ref": "request.videos"
                    }
                  }
                },
                10
              ]
            },
            "message": "沧元 Seedance 最多接收 10 段参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$sortByOrder": {
                      "$ref": "request.audios"
                    }
                  }
                },
                10
              ]
            },
            "message": "沧元 Seedance 最多接收 10 段参考音频"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "$media"
                      },
                      "as": "item",
                      "where": {
                        "$publicHttpsUrl": {
                          "$ref": "item.url"
                        }
                      }
                    }
                  }
                },
                {
                  "$len": {
                    "$ref": "$media"
                  }
                }
              ]
            },
            "message": "沧元参考素材须使用公网 HTTPS 文件直链"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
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
                  }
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
                        5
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
                        30
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "沧元 Seedance 时长须在 5–30 秒之间"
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
                            "$ref": "request.output.resolution"
                          }
                        },
                        {
                          "$omitEmpty": {
                            "$ref": "request.resolution"
                          }
                        },
                        {
                          "$omitEmpty": {
                            "$ref": "request.extra.resolution"
                          }
                        },
                        "720P"
                      ]
                    }
                  }
                },
                [
                  "720p",
                  "1080p",
                  "4k"
                ]
              ]
            },
            "message": "沧元 Seedance 分辨率只支持 720P / 1080P / 4K"
          },
          {
            "assert": {
              "$or": [
                {
                  "$in": [
                    {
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
                        {
                          "$omitEmpty": {
                            "$ref": "request.extra.aspect_ratio"
                          }
                        },
                        ""
                      ]
                    },
                    [
                      ""
                    ]
                  ]
                },
                {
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
                            {
                              "$omitEmpty": {
                                "$ref": "request.extra.resolution"
                              }
                            },
                            "720P"
                          ]
                        }
                      }
                    },
                    "720p"
                  ]
                },
                {
                  "$in": [
                    {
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
                        {
                          "$omitEmpty": {
                            "$ref": "request.extra.aspect_ratio"
                          }
                        },
                        ""
                      ]
                    },
                    [
                      "1:1",
                      "16:9",
                      "9:16"
                    ]
                  ]
                }
              ]
            },
            "message": "沧元 Seedance 的 1080P 与 4K 只允许 1:1 / 16:9 / 9:16 画幅"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json",
          "body": {
            "model": {
              "$omitEmpty": {
                "$lower": {
                  "$trim": {
                    "$ref": "request.model"
                  }
                }
              }
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "aspect_ratio": {
              "$omitEmpty": {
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
                  {
                    "$omitEmpty": {
                      "$ref": "request.extra.aspect_ratio"
                    }
                  },
                  ""
                ]
              }
            },
            "duration": {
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
            },
            "resolution": {
              "$omitEmpty": {
                "$upper": {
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
                      {
                        "$omitEmpty": {
                          "$ref": "request.extra.resolution"
                        }
                      },
                      "720P"
                    ]
                  }
                }
              }
            },
            "reference_image_urls": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$len": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      }
                    },
                    0
                  ]
                },
                "then": {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      }
                    },
                    "as": "item",
                    "in": {
                      "$ref": "item.url"
                    }
                  }
                },
                "else": null
              }
            },
            "reference_videos": {
              "$if": {
                "condition": {
                  "$gt": [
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
                "then": {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$sortByOrder": {
                          "$ref": "request.videos"
                        }
                      }
                    },
                    "as": "item",
                    "in": {
                      "$ref": "item.url"
                    }
                  }
                },
                "else": null
              }
            },
            "reference_audios": {
              "$if": {
                "condition": {
                  "$gt": [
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
                "then": {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$sortByOrder": {
                          "$ref": "request.audios"
                        }
                      }
                    },
                    "as": "item",
                    "in": {
                      "$ref": "item.url"
                    }
                  }
                },
                "else": null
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
