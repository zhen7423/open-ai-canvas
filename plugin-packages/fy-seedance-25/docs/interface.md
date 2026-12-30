# ZFZONE VIDEO 接口字段

## 协议身份

- 插件 ID：`fy-seedance-25`。
- Provider ID：`fy-seedance-25`。
- 能力：`video`。
- 默认 Base URL：`https://8ip8.com`。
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
| `model` | string | 是 | `model` | 按渠道配置透传模型 ID，例如 king-4.5-preview-x。 |
| `prompt` | string | 是 | `prompt` | 提示词原样透传，内容和长度由上游判断。 |
| `duration` | integer | 否 | `seconds` | 整数秒，原样透传，不做上下限校验。Preview-X 未指定时默认 45；Seedance 未指定时不发送，由上游决定。 |
| `aspectRatio` | string | 否 | `aspect_ratio / ratio` | Preview-X 默认 16:9，自动画幅为 adaptive；其他值原样透传。Seedance 使用 ratio。 |
| `resolution` | string | 否 | `resolution` | 原样透传；Preview-X 默认 480p，Seedance 默认 720p，可用档位由上游判断。 |
| `images` | media[] | 否 | `images` | 按顺序透传；数量和内容由上游判断。 |
| `videos` | media[] | 否 | `video_refs` | 按顺序透传；数量、大小和时长由上游判断。 |
| `audios` | media[] | 否 | `audio_refs` | 按顺序透传；数量、大小和时长由上游判断。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/videos"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$trim":{"$ref":"request.model"}}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.resolution` | `{"$switch":{"cases":[{"when":{"$in":[{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.resolution"}},{"$omitEmpty":{"$ref":"request.resolution"}},{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":"480p","else":"720p"}}]}}},["2k","1440p"]]},"then":"2K"},{"when":{"$in":[{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.resolution"}},{"$omitEmpty":{"$ref":"request.resolution"}},{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":"480p","else":"720p"}}]}}},["4k","2160p"]]},"then":"4K"}],"default":{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.resolution"}},{"$omitEmpty":{"$ref":"request.resolution"}},{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":"480p","else":"720p"}}]}}}}}` |
| `create.body.seconds` | `{"$omitEmpty":{"$if":{"condition":{"$gt":[{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},0]},"then":{"$toInt":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.duration"}},{"$omitEmpty":{"$ref":"request.duration"}},0]}},"else":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":45,"else":null}}}}}` |
| `create.body.ratio` | `{"$omitEmpty":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":null,"else":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},""]}}},["","auto","adaptive"]]},"then":"auto","else":{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},""]}}}}}}}}` |
| `create.body.aspect_ratio` | `{"$omitEmpty":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.model"}}},["king-4.5-preview-x","kling-4.5-preview-x","nn-kling-4.5-preview-x"]]},"then":{"$if":{"condition":{"$eq":[{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},"16:9"]}}},"auto"]},"then":"adaptive","else":{"$lower":{"$trim":{"$coalesce":[{"$omitEmpty":{"$ref":"request.output.aspectRatio"}},{"$omitEmpty":{"$ref":"request.aspectRatio"}},"16:9"]}}}}},"else":null}}}` |
| `create.body.images` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"item","in":{"$ref":"item.value"}}}}` |
| `create.body.video_refs` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.videos"}},"as":"item","in":{"$ref":"item.value"}}}}` |
| `create.body.audio_refs` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.audios"}},"as":"item","in":{"$ref":"item.value"}}}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/videos/{{taskId}}"` |
| `poll.intervalSeconds` | `5` |
| `result.method` | `"GET"` |
| `result.path` | `"/v1/videos/{{taskId}}/content"` |
| `result.headers.Accept` | `"video/mp4"` |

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

Preview-X 未指定时长时发送 45。模型 ID 与网关分组中配置的名称保持一致，例如 king-4.5-preview-x。请求发送 model、prompt、resolution、seconds、aspect_ratio，以及有内容时的 images、video_refs、audio_refs；提示词长度、时长、分辨率、画幅、参考素材数量与角色均由上游判断，本地不做限制。未指定分辨率时为 480p，未指定画幅时为 16:9（自动画幅为 adaptive）。按分辨率分档的按条价格需在渠道模型中配置。

Seedance 请求体发送：`model` 按渠道模型名原样透传（区分大小写），`prompt`、`resolution`（2k/1440p 会转换为 2K，4k/2160p 会转换为 4K，其余原样发送）、`seconds`（整数秒，未填时省略，由上游决定）、`ratio`（未填或 auto/adaptive 时发送 auto），以及 `images` / `video_refs` / `audio_refs` 三组参考素材。素材按 order 排序后依次发送，提示词中的 `@图片N` / `@视频N` / `@音频N` 与各自数组顺序一致。

参考素材的类型、数量、大小、时长、角色组合和规格均不做本地校验，由上游判断；宿主只要求素材是公网 HTTPS 直链或内联 data URL（本地素材会按宿主规则内联或转存）。

宿主创建后每 5 秒轮询 `GET /v1/videos/{task_id}`，按 `status`（queued / in_progress / completed / failed）判定状态，并从 `video_url` 获取成片；`video_url` 缺失时回退到 `GET /v1/videos/{task_id}/content` 拉取 MP4 文件流。任务失败由上游全额退回额度。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "fy-seedance-25",
  "name": "ZFZONE VIDEO",
  "version": "1.3.0",
  "author": "ZFZONE / 影策",
  "description": "ZFZONE VIDEO 支持 Seedance 2.5 多模态生成与 Kling 4.5 Preview-X 视频生成。",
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
        "id": "fy-seedance-25",
        "label": "ZFZONE VIDEO",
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
        "baseUrl": "https://8ip8.com",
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
            "mapping": "model",
            "description": "按渠道配置透传模型 ID，例如 king-4.5-preview-x。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "提示词原样透传，内容和长度由上游判断。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "seconds",
            "description": "整数秒，原样透传，不做上下限校验。Preview-X 未指定时默认 45；Seedance 未指定时不发送，由上游决定。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio / ratio",
            "description": "Preview-X 默认 16:9，自动画幅为 adaptive；其他值原样透传。Seedance 使用 ratio。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "原样透传；Preview-X 默认 480p，Seedance 默认 720p，可用档位由上游判断。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "images",
            "description": "按顺序透传；数量和内容由上游判断。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "video_refs",
            "description": "按顺序透传；数量、大小和时长由上游判断。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "audio_refs",
            "description": "按顺序透传；数量、大小和时长由上游判断。"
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
            "message": "请填写 ZFZONE VIDEO 渠道的上游模型名"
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
            "message": "请填写视频提示词"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$concatArrays": [
                          {
                            "$sortByOrder": {
                              "$ref": "request.images"
                            }
                          },
                          {
                            "$sortByOrder": {
                              "$ref": "request.videos"
                            }
                          },
                          {
                            "$sortByOrder": {
                              "$ref": "request.audios"
                            }
                          }
                        ]
                      },
                      "as": "item",
                      "where": {
                        "$or": [
                          {
                            "$publicHttpsUrl": {
                              "$ref": "item.value"
                            }
                          },
                          {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$ref": "item.value"
                                  },
                                  "^data:"
                                ]
                              },
                              0
                            ]
                          }
                        ]
                      }
                    }
                  }
                },
                {
                  "$len": {
                    "$concatArrays": [
                      {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      {
                        "$sortByOrder": {
                          "$ref": "request.videos"
                        }
                      },
                      {
                        "$sortByOrder": {
                          "$ref": "request.audios"
                        }
                      }
                    ]
                  }
                }
              ]
            },
            "message": "FY Seedance 参考素材须使用公网 HTTPS 直链或内联 data URL"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos",
          "contentType": "application/json",
          "body": {
            "model": {
              "$trim": {
                "$ref": "request.model"
              }
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "resolution": {
              "$switch": {
                "cases": [
                  {
                    "when": {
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
                                  "$if": {
                                    "condition": {
                                      "$in": [
                                        {
                                          "$lower": {
                                            "$trim": {
                                              "$ref": "request.model"
                                            }
                                          }
                                        },
                                        [
                                          "king-4.5-preview-x",
                                          "kling-4.5-preview-x",
                                          "nn-kling-4.5-preview-x"
                                        ]
                                      ]
                                    },
                                    "then": "480p",
                                    "else": "720p"
                                  }
                                }
                              ]
                            }
                          }
                        },
                        [
                          "2k",
                          "1440p"
                        ]
                      ]
                    },
                    "then": "2K"
                  },
                  {
                    "when": {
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
                                  "$if": {
                                    "condition": {
                                      "$in": [
                                        {
                                          "$lower": {
                                            "$trim": {
                                              "$ref": "request.model"
                                            }
                                          }
                                        },
                                        [
                                          "king-4.5-preview-x",
                                          "kling-4.5-preview-x",
                                          "nn-kling-4.5-preview-x"
                                        ]
                                      ]
                                    },
                                    "then": "480p",
                                    "else": "720p"
                                  }
                                }
                              ]
                            }
                          }
                        },
                        [
                          "4k",
                          "2160p"
                        ]
                      ]
                    },
                    "then": "4K"
                  }
                ],
                "default": {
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
                          "$if": {
                            "condition": {
                              "$in": [
                                {
                                  "$lower": {
                                    "$trim": {
                                      "$ref": "request.model"
                                    }
                                  }
                                },
                                [
                                  "king-4.5-preview-x",
                                  "kling-4.5-preview-x",
                                  "nn-kling-4.5-preview-x"
                                ]
                              ]
                            },
                            "then": "480p",
                            "else": "720p"
                          }
                        }
                      ]
                    }
                  }
                }
              }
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
                  "else": {
                    "$if": {
                      "condition": {
                        "$in": [
                          {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.model"
                              }
                            }
                          },
                          [
                            "king-4.5-preview-x",
                            "kling-4.5-preview-x",
                            "nn-kling-4.5-preview-x"
                          ]
                        ]
                      },
                      "then": 45,
                      "else": null
                    }
                  }
                }
              }
            },
            "ratio": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$in": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      [
                        "king-4.5-preview-x",
                        "kling-4.5-preview-x",
                        "nn-kling-4.5-preview-x"
                      ]
                    ]
                  },
                  "then": null,
                  "else": {
                    "$if": {
                      "condition": {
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
                                  ""
                                ]
                              }
                            }
                          },
                          [
                            "",
                            "auto",
                            "adaptive"
                          ]
                        ]
                      },
                      "then": "auto",
                      "else": {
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
                              ""
                            ]
                          }
                        }
                      }
                    }
                  }
                }
              }
            },
            "aspect_ratio": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$in": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.model"
                          }
                        }
                      },
                      [
                        "king-4.5-preview-x",
                        "kling-4.5-preview-x",
                        "nn-kling-4.5-preview-x"
                      ]
                    ]
                  },
                  "then": {
                    "$if": {
                      "condition": {
                        "$eq": [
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
                          "auto"
                        ]
                      },
                      "then": "adaptive",
                      "else": {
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
                      }
                    }
                  },
                  "else": null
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
            },
            "video_refs": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.videos"
                    }
                  },
                  "as": "item",
                  "in": {
                    "$ref": "item.value"
                  }
                }
              }
            },
            "audio_refs": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.audios"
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
