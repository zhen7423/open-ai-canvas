# AnyModelX Midjourney 接口字段

## 协议身份

- 插件 ID：`anymodelx-midjourney`。
- Provider ID：`anymodelx-midjourney`。
- 能力：`image`。
- 默认 Base URL：`https://anymodelx.com`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/midjourney/tasks`。
- 查询：`GET /v1/midjourney/tasks/{{taskId}}`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model + mode` | mj-fast 对应 fast，mj-relax 或 midjourney 对应 relax。出站 model 固定 midjourney。 |
| `prompt` | string | 是 | `prompt` | 手写同名提示词参数优先。可直接使用 --tile、--exp、--sv 等版本支持的开关。 |
| `images` | media[] | 否 | `base64Array` | 最多四张，按顺序发送公网 HTTPS 地址或图片 Data URL，编码合计不超过 8 MiB。 |
| `aspectRatio` | string | 否 | `prompt --ar` | 自动时不追加画幅。 |
| `resolution` | string | 否 | `prompt --hd` | 默认 1k。选择 2k 自动添加 --hd，支持 V9、V8.1、V8.2 和 Niji 8。 |
| `imageCount` | integer | 否 | `不发送` | 固定一次提交。 |
| `providerOptions` | object | 否 | `prompt` | 版本、风格化、差异度、怪异度、原始风格、参考权重、种子、V7 渲染质量、平铺、实验美学、风格版本、个性化代码和排除词。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/midjourney/tasks"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `"midjourney"` |
| `create.body.mode` | `{"$if":{"condition":{"$eq":[{"$ref":"request.model"},"mj-fast"]},"then":"fast","else":"relax"}}` |
| `create.body.prompt` | `{"$concat":[{"$trim":{"$ref":"request.prompt"}},{"$if":{"condition":{"$and":[{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v\|version\|niji)\\b"]},0]}},{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.version"}}}},0]},{"$ne":[{"$ref":"request.providerOptions.anymodelx-midjourney.version"},"auto"]}]},"then":{"$if":{"condition":{"$in":[{"$ref":"request.providerOptions.anymodelx-midjourney.version"},["niji 7","niji 8"]]},"then":{"$concat":[" --",{"$ref":"request.providerOptions.anymodelx-midjourney.version"}]},"else":{"$concat":[" --v ",{"$ref":"request.providerOptions.anymodelx-midjourney.version"}]}}},"else":null}},{"$if":{"condition":{"$and":[{"$ne":[{"$coalesce":[{"$ref":"request.aspectRatio"},"auto"]},"auto"]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:ar\|aspect)\\b"]},0]}}]},"then":{"$concat":[" --ar ",{"$coalesce":[{"$ref":"request.aspectRatio"},"auto"]}]},"else":null}},{"$if":{"condition":{"$and":[{"$eq":[{"$lower":{"$coalesce":[{"$ref":"request.resolution"},"1k"]}},"2k"]},{"$eq":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hsｈＨｓＳ][dｄＤ](?:[^a-z0-9_]\|$)"]},0]}]},"then":" --hd","else":null}},{"$if":{"condition":{"$and":[{"$eq":[{"$ref":"request.providerOptions.anymodelx-midjourney.raw"},true]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:raw\|style\\s+raw)\\b"]},0]}}]},"then":" --raw","else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.stylize"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:s\|stylize)\\b"]},0]}}]},"then":{"$concat":[" --s ",{"$ref":"request.providerOptions.anymodelx-midjourney.stylize"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.chaos"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:c\|chaos)\\b"]},0]}}]},"then":{"$concat":[" --c ",{"$ref":"request.providerOptions.anymodelx-midjourney.chaos"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.weird"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:w\|weird)\\b"]},0]}}]},"then":{"$concat":[" --w ",{"$ref":"request.providerOptions.anymodelx-midjourney.weird"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.imageWeight"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:iw)\\b"]},0]}}]},"then":{"$concat":[" --iw ",{"$ref":"request.providerOptions.anymodelx-midjourney.imageWeight"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.styleReference"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sref)\\b"]},0]}}]},"then":{"$concat":[" --sref ",{"$ref":"request.providerOptions.anymodelx-midjourney.styleReference"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.styleWeight"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sw)\\b"]},0]}}]},"then":{"$concat":[" --sw ",{"$ref":"request.providerOptions.anymodelx-midjourney.styleWeight"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.seed"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:seed)\\b"]},0]}}]},"then":{"$concat":[" --seed ",{"$ref":"request.providerOptions.anymodelx-midjourney.seed"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.mjQuality"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:q\|quality)\\b"]},0]}}]},"then":{"$concat":[" --q ",{"$ref":"request.providerOptions.anymodelx-midjourney.mjQuality"}]},"else":null}},{"$if":{"condition":{"$and":[{"$eq":[{"$ref":"request.providerOptions.anymodelx-midjourney.tile"},true]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:tile)\\b"]},0]}}]},"then":" --tile","else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.exp"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:exp)\\b"]},0]}}]},"then":{"$concat":[" --exp ",{"$ref":"request.providerOptions.anymodelx-midjourney.exp"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.styleVersion"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sv)\\b"]},0]}}]},"then":{"$concat":[" --sv ",{"$ref":"request.providerOptions.anymodelx-midjourney.styleVersion"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.profile"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:p\|profile)\\b"]},0]}}]},"then":{"$concat":[" --p ",{"$ref":"request.providerOptions.anymodelx-midjourney.profile"}]},"else":null}},{"$if":{"condition":{"$and":[{"$gt":[{"$len":{"$trim":{"$toString":{"$ref":"request.providerOptions.anymodelx-midjourney.negativePrompt"}}}},0]},{"$not":{"$gt":[{"$countMatches":[{"$trim":{"$ref":"request.prompt"}},"(?i)(?:-{2,}\|[‐‑‒–—―−﹘﹣－]+)\\s*(?:no)\\b"]},0]}}]},"then":{"$concat":[" --no ",{"$ref":"request.providerOptions.anymodelx-midjourney.negativePrompt"}]},"else":null}}]}` |
| `create.body.base64Array` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"item","in":{"$ref":"item.value"}}}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/midjourney/tasks/{{taskId}}"` |
| `poll.query.split` | `"1"` |

## Provider 扩展键

- `providerOptions.anymodelx-midjourney.chaos`
- `providerOptions.anymodelx-midjourney.exp`
- `providerOptions.anymodelx-midjourney.imageWeight`
- `providerOptions.anymodelx-midjourney.mjQuality`
- `providerOptions.anymodelx-midjourney.negativePrompt`
- `providerOptions.anymodelx-midjourney.profile`
- `providerOptions.anymodelx-midjourney.raw`
- `providerOptions.anymodelx-midjourney.seed`
- `providerOptions.anymodelx-midjourney.styleReference`
- `providerOptions.anymodelx-midjourney.styleVersion`
- `providerOptions.anymodelx-midjourney.styleWeight`
- `providerOptions.anymodelx-midjourney.stylize`
- `providerOptions.anymodelx-midjourney.tile`
- `providerOptions.anymodelx-midjourney.version`
- `providerOptions.anymodelx-midjourney.weird`

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.id"},{"$ref":"taskId"}]}` |
| `response.status` | `{"$if":{"condition":{"$or":[{"$eq":[{"$upper":{"$ref":"response.status"}},"REQUIRES_REVIEW"]},{"$and":[{"$eq":[{"$upper":{"$ref":"response.status"}},"SUCCESS"]},{"$not":{"$and":[{"$eq":[{"$len":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}}},4]},{"$eq":[{"$len":{"$filter":{"from":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}},"as":"url","where":{"$gt":[{"$countMatches":[{"$ref":"url"},"^https?://[^/\\s]+"]},0]}}}},4]}]}}]}]},"then":"failed","else":{"$if":{"condition":{"$eq":[{"$upper":{"$ref":"response.status"}},"NOT_START"]},"then":"pending","else":{"$upper":{"$ref":"response.status"}}}}}}` |
| `response.images` | `{"$if":{"condition":{"$and":[{"$eq":[{"$upper":{"$ref":"response.status"}},"SUCCESS"]},{"$and":[{"$eq":[{"$len":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}}},4]},{"$eq":[{"$len":{"$filter":{"from":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}},"as":"url","where":{"$gt":[{"$countMatches":[{"$ref":"url"},"^https?://[^/\\s]+"]},0]}}}},4]}]}]},"then":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}},"else":null}}` |
| `response.message` | `{"$if":{"condition":{"$eq":[{"$upper":{"$ref":"response.status"}},"REQUIRES_REVIEW"]},"then":"REQUIRES_REVIEW：请保留任务号核对原单，不要重复提交。","else":{"$if":{"condition":{"$and":[{"$eq":[{"$upper":{"$ref":"response.status"}},"SUCCESS"]},{"$not":{"$and":[{"$eq":[{"$len":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}}},4]},{"$eq":[{"$len":{"$filter":{"from":{"$map":{"from":{"$ref":"response.data"},"as":"entry","in":{"$ref":"entry.url"}}},"as":"url","where":{"$gt":[{"$countMatches":[{"$ref":"url"},"^https?://[^/\\s]+"]},0]}}}},4]}]}}]},"then":"返回的四张图片不完整，请核对原任务。","else":{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.error"},{"$ref":"response.message"}]}}}}}` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

提交 POST /v1/midjourney/tasks 后读取 id，由影策定时 GET /v1/midjourney/tasks/{id}?split=1。SUCCESS 读取 data[].url。FAILURE、REQUIRES_REVIEW 停止查询，保留原单。V9 支持标准和高清，含参数最多 6000 个 UTF-16 单元。提示词已写版本、画幅或风格参数时优先使用手写值。手写画质必须与面板一致。仅 V7 可设 --q 0.25、0.5、1；--exp 仅适用于 V7、V8.x。不开放 --thinking、--draft、融图、识图或续作。接口文档：https://anymodelx.com/docs/midjourney

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "anymodelx-midjourney",
  "name": "AnyModelX Midjourney",
  "version": "1.0.0",
  "author": "AnyModelX / 影策",
  "description": "AnyModelX Midjourney 文生图与垫图，Fast / Relax 两种速度，标准或原生高清，每次返回四张独立图片。",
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
        "id": "anymodelx-midjourney",
        "label": "AnyModelX Midjourney",
        "capabilities": [
          "image"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://anymodelx.com",
        "requiresPublicMediaUrls": false,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "size",
            "label": "画幅比例",
            "type": "string",
            "binding": "aspectRatio",
            "encoding": "ratio",
            "values": [
              "auto",
              "1:1",
              "3:2",
              "2:3",
              "4:3",
              "3:4",
              "4:5",
              "5:4",
              "16:9",
              "9:16",
              "21:9",
              "9:21",
              "2:1",
              "1:2"
            ],
            "default": "auto"
          },
          {
            "name": "imageResolution",
            "label": "分辨率",
            "type": "string",
            "binding": "resolution",
            "values": [
              "1k",
              "2k"
            ],
            "default": "1k",
            "pricing": true
          },
          {
            "name": "count",
            "label": "生成组数",
            "type": "integer",
            "binding": "imageCount",
            "min": 1,
            "max": 1,
            "default": 1
          },
          {
            "name": "version",
            "label": "MJ 版本",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.version",
            "values": [
              "auto",
              "8.2",
              "8.1",
              "9",
              "7",
              "niji 8",
              "niji 7"
            ],
            "default": "auto"
          },
          {
            "name": "raw",
            "label": "原始风格",
            "type": "boolean",
            "binding": "providerOptions.anymodelx-midjourney.raw",
            "default": false
          },
          {
            "name": "stylize",
            "label": "风格化",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.stylize",
            "min": 0,
            "max": 1000
          },
          {
            "name": "chaos",
            "label": "差异度",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.chaos",
            "min": 0,
            "max": 100
          },
          {
            "name": "weird",
            "label": "怪异度",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.weird",
            "min": 0,
            "max": 3000
          },
          {
            "name": "imageWeight",
            "label": "垫图权重",
            "type": "number",
            "binding": "providerOptions.anymodelx-midjourney.imageWeight",
            "min": 0,
            "max": 3,
            "step": 0.1
          },
          {
            "name": "styleReference",
            "label": "风格参考图 URL 或风格码",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.styleReference",
            "maxLength": 2048
          },
          {
            "name": "styleWeight",
            "label": "风格参考权重",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.styleWeight",
            "min": 0,
            "max": 1000
          },
          {
            "name": "seed",
            "label": "随机种子",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.seed",
            "min": 0,
            "max": 4294967295
          },
          {
            "name": "mjQuality",
            "label": "V7 渲染质量",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.mjQuality",
            "values": [
              "0.25",
              "0.5",
              "1"
            ]
          },
          {
            "name": "tile",
            "label": "无缝贴图",
            "type": "boolean",
            "binding": "providerOptions.anymodelx-midjourney.tile"
          },
          {
            "name": "exp",
            "label": "实验美学",
            "type": "integer",
            "binding": "providerOptions.anymodelx-midjourney.exp",
            "min": 0,
            "max": 100
          },
          {
            "name": "styleVersion",
            "label": "风格参考版本",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.styleVersion",
            "maxLength": 8
          },
          {
            "name": "profile",
            "label": "个性化代码",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.profile",
            "maxLength": 256
          },
          {
            "name": "negativePrompt",
            "label": "排除元素",
            "type": "string",
            "binding": "providerOptions.anymodelx-midjourney.negativePrompt",
            "maxLength": 1024
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model + mode",
            "description": "mj-fast 对应 fast，mj-relax 或 midjourney 对应 relax。出站 model 固定 midjourney。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "手写同名提示词参数优先。可直接使用 --tile、--exp、--sv 等版本支持的开关。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "base64Array",
            "description": "最多四张，按顺序发送公网 HTTPS 地址或图片 Data URL，编码合计不超过 8 MiB。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "prompt --ar",
            "description": "自动时不追加画幅。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "prompt --hd",
            "description": "默认 1k。选择 2k 自动添加 --hd，支持 V9、V8.1、V8.2 和 Niji 8。"
          },
          {
            "name": "imageCount",
            "type": "integer",
            "required": false,
            "mapping": "不发送",
            "description": "固定一次提交。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "prompt",
            "description": "版本、风格化、差异度、怪异度、原始风格、参考权重、种子、V7 渲染质量、平铺、实验美学、风格版本、个性化代码和排除词。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.model"
                },
                [
                  "mj-fast",
                  "mj-relax",
                  "midjourney"
                ]
              ]
            },
            "message": "请选择 mj-fast、mj-relax、midjourney。"
          },
          {
            "assert": {
              "$and": [
                {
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
                {
                  "$lte": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    10000
                  ]
                }
              ]
            },
            "message": "请填写不超过 10000 字符的提示词。"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.imageCount"
                    },
                    1
                  ]
                },
                [
                  0,
                  1
                ]
              ]
            },
            "message": "每次只能提交一组，返回四张独立图片。"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.aspectRatio"
                    },
                    "auto"
                  ]
                },
                [
                  "auto",
                  "1:1",
                  "3:2",
                  "2:3",
                  "4:3",
                  "3:4",
                  "4:5",
                  "5:4",
                  "16:9",
                  "9:16",
                  "21:9",
                  "9:21",
                  "2:1",
                  "1:2"
                ]
              ]
            },
            "message": "请选择支持的画幅比例，或使用自动并在提示词中写 --ar。"
          },
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$coalesce": [
                      {
                        "$ref": "request.resolution"
                      },
                      "1k"
                    ]
                  }
                },
                [
                  "1k",
                  "2k"
                ]
              ]
            },
            "message": "分辨率仅支持 1K 或 2K。"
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
                4
              ]
            },
            "message": "垫图最多四张。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      "as": "img",
                      "where": {
                        "$or": [
                          {
                            "$eq": [
                              {
                                "$ref": "img.role"
                              },
                              "mask"
                            ]
                          },
                          {
                            "$not": {
                              "$or": [
                                {
                                  "$publicHttpsUrl": {
                                    "$ref": "img.value"
                                  }
                                },
                                {
                                  "$gt": [
                                    {
                                      "$countMatches": [
                                        {
                                          "$ref": "img.value"
                                        },
                                        "^data:image/(png|jpeg|webp);base64,"
                                      ]
                                    },
                                    0
                                  ]
                                }
                              ]
                            }
                          }
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "请使用公网 HTTPS 图片或 PNG、JPEG、WebP Data URL，不支持蒙版。"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$sum": {
                    "$map": {
                      "from": {
                        "$sortByOrder": {
                          "$ref": "request.images"
                        }
                      },
                      "as": "img",
                      "in": {
                        "$len": {
                          "$ref": "img.value"
                        }
                      }
                    }
                  }
                },
                8388608
              ]
            },
            "message": "参考图编码合计不能超过 8 MiB。"
          },
          {
            "assert": {
              "$and": [
                {
                  "$lte": [
                    {
                      "$countMatches": [
                        {
                          "$trim": {
                            "$ref": "request.prompt"
                          }
                        },
                        "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hsｈＨｓＳ][dｄＤ](?:[^a-z0-9_]|$)"
                      ]
                    },
                    1
                  ]
                },
                {
                  "$or": [
                    {
                      "$eq": [
                        {
                          "$countMatches": [
                            {
                              "$trim": {
                                "$ref": "request.prompt"
                              }
                            },
                            "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hsｈＨｓＳ][dｄＤ](?:[^a-z0-9_]|$)"
                          ]
                        },
                        0
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$countMatches": [
                            {
                              "$trim": {
                                "$ref": "request.prompt"
                              }
                            },
                            "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hｈＨ][dｄＤ](?:[^a-z0-9_]|$)"
                          ]
                        },
                        {
                          "$if": {
                            "condition": {
                              "$eq": [
                                {
                                  "$lower": {
                                    "$coalesce": [
                                      {
                                        "$ref": "request.resolution"
                                      },
                                      "1k"
                                    ]
                                  }
                                },
                                "2k"
                              ]
                            },
                            "then": 1,
                            "else": 0
                          }
                        }
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "画质参数与分辨率冲突或重复。使用 --hd 请选 2K，使用 --sd 请选 1K。"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$countMatches": [
                    {
                      "$trim": {
                        "$ref": "request.prompt"
                      }
                    },
                    "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                  ]
                },
                1
              ]
            },
            "message": "请只选择一个 MJ 版本。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$gt": [
                      {
                        "$countMatches": [
                          {
                            "$trim": {
                              "$ref": "request.prompt"
                            }
                          },
                          "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                        ]
                      },
                      0
                    ]
                  }
                },
                {
                  "$gt": [
                    {
                      "$countMatches": [
                        {
                          "$trim": {
                            "$ref": "request.prompt"
                          }
                        },
                        "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:(?:v|version)\\s+(?:7|9|8\\.[12])|niji\\s+[78])(?:[\\s\\p{Z}]|$)"
                      ]
                    },
                    0
                  ]
                }
              ]
            },
            "message": "仅支持 V7、V8.1、V8.2、V9、Niji 7 和 Niji 8。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$countMatches": [
                    {
                      "$trim": {
                        "$ref": "request.prompt"
                      }
                    },
                    "\\{[^{}]*[,，][^{}]*\\}"
                  ]
                },
                0
              ]
            },
            "message": "一次只可提交一组，请移除花括号排列。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$lower": {
                          "$coalesce": [
                            {
                              "$ref": "request.resolution"
                            },
                            "1k"
                          ]
                        }
                      },
                      "2k"
                    ]
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$not": {
                        "$gt": [
                          {
                            "$countMatches": [
                              {
                                "$trim": {
                                  "$ref": "request.prompt"
                                }
                              },
                              "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                            ]
                          },
                          0
                        ]
                      }
                    },
                    "then": {
                      "$in": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            },
                            "auto"
                          ]
                        },
                        [
                          "auto",
                          "9",
                          "8.1",
                          "8.2",
                          "niji 8"
                        ]
                      ]
                    },
                    "else": {
                      "$gt": [
                        {
                          "$countMatches": [
                            {
                              "$trim": {
                                "$ref": "request.prompt"
                              }
                            },
                            "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:(?:v|version)\\s+(?:9|8\\.[12])|niji\\s+8)(?:[\\s\\p{Z}]|$)"
                          ]
                        },
                        0
                      ]
                    }
                  }
                }
              ]
            },
            "message": "2K 仅支持 V9、V8.1、V8.2 和 Niji 8。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$or": [
                      {
                        "$gt": [
                          {
                            "$len": {
                              "$trim": {
                                "$toString": {
                                  "$ref": "request.providerOptions.anymodelx-midjourney.mjQuality"
                                }
                              }
                            }
                          },
                          0
                        ]
                      },
                      {
                        "$gt": [
                          {
                            "$countMatches": [
                              {
                                "$trim": {
                                  "$ref": "request.prompt"
                                }
                              },
                              "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:q|quality)\\b"
                            ]
                          },
                          0
                        ]
                      }
                    ]
                  }
                },
                {
                  "$and": [
                    {
                      "$if": {
                        "condition": {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        },
                        "then": {
                          "$in": [
                            {
                              "$coalesce": [
                                {
                                  "$ref": "request.providerOptions.anymodelx-midjourney.version"
                                },
                                "auto"
                              ]
                            },
                            [
                              "7"
                            ]
                          ]
                        },
                        "else": {
                          "$gt": [
                            {
                              "$countMatches": [
                                {
                                  "$trim": {
                                    "$ref": "request.prompt"
                                  }
                                },
                                "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:(?:v|version)\\s+7)(?:[\\s\\p{Z}]|$)"
                              ]
                            },
                            0
                          ]
                        }
                      }
                    },
                    {
                      "$lte": [
                        {
                          "$countMatches": [
                            {
                              "$trim": {
                                "$ref": "request.prompt"
                              }
                            },
                            "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:q|quality)\\b"
                          ]
                        },
                        1
                      ]
                    },
                    {
                      "$or": [
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:q|quality)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        },
                        {
                          "$gt": [
                            {
                              "$countMatches": [
                                {
                                  "$trim": {
                                    "$ref": "request.prompt"
                                  }
                                },
                                "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:(?:q|quality)\\s+(?:0\\.25|0\\.5|1))(?:[\\s\\p{Z}]|$)"
                              ]
                            },
                            0
                          ]
                        }
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "仅 V7 支持 --q 0.25、0.5 或 1。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$or": [
                      {
                        "$gt": [
                          {
                            "$countMatches": [
                              {
                                "$trim": {
                                  "$ref": "request.prompt"
                                }
                              },
                              "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:exp)\\b"
                            ]
                          },
                          0
                        ]
                      },
                      {
                        "$gt": [
                          {
                            "$len": {
                              "$trim": {
                                "$toString": {
                                  "$ref": "request.providerOptions.anymodelx-midjourney.exp"
                                }
                              }
                            }
                          },
                          0
                        ]
                      }
                    ]
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$not": {
                        "$gt": [
                          {
                            "$countMatches": [
                              {
                                "$trim": {
                                  "$ref": "request.prompt"
                                }
                              },
                              "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                            ]
                          },
                          0
                        ]
                      }
                    },
                    "then": {
                      "$in": [
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            },
                            "auto"
                          ]
                        },
                        [
                          "auto",
                          "7",
                          "8.1",
                          "8.2"
                        ]
                      ]
                    },
                    "else": {
                      "$gt": [
                        {
                          "$countMatches": [
                            {
                              "$trim": {
                                "$ref": "request.prompt"
                              }
                            },
                            "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:(?:v|version)\\s+(?:7|8\\.[12]))(?:[\\s\\p{Z}]|$)"
                          ]
                        },
                        0
                      ]
                    }
                  }
                }
              ]
            },
            "message": "--exp 仅支持 V7、V8.1 和 V8.2。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$gt": [
                      {
                        "$len": {
                          "$trim": {
                            "$toString": {
                              "$ref": "request.providerOptions.anymodelx-midjourney.styleVersion"
                            }
                          }
                        }
                      },
                      0
                    ]
                  }
                },
                {
                  "$eq": [
                    {
                      "$countMatches": [
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.styleVersion"
                        },
                        "^[0-9]{1,8}$"
                      ]
                    },
                    1
                  ]
                }
              ]
            },
            "message": "风格参考版本必须为数字。"
          },
          {
            "assert": {
              "$not": {
                "$gt": [
                  {
                    "$countMatches": [
                      {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      },
                      "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:fast|relax|turbo|repeat|r|video|draft|thinking|stop|cref|cw|oref|ow)\\b"
                    ]
                  },
                  0
                ]
              }
            },
            "message": "请用模型选择速度，不支持批量、视频、草稿、思考、提前停止或角色与对象参考。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$countMatches": [
                    {
                      "$ref": "request.providerOptions.anymodelx-midjourney.styleReference"
                    },
                    "-{2,}|[‐‑‒–—―−﹘﹣－]"
                  ]
                },
                0
              ]
            },
            "message": "参考、排除、质量或个性化字段内不能嵌入 MJ 参数。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$countMatches": [
                    {
                      "$ref": "request.providerOptions.anymodelx-midjourney.negativePrompt"
                    },
                    "-{2,}|[‐‑‒–—―−﹘﹣－]"
                  ]
                },
                0
              ]
            },
            "message": "参考、排除、质量或个性化字段内不能嵌入 MJ 参数。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$countMatches": [
                    {
                      "$ref": "request.providerOptions.anymodelx-midjourney.profile"
                    },
                    "-{2,}|[‐‑‒–—―−﹘﹣－]"
                  ]
                },
                0
              ]
            },
            "message": "参考、排除、质量或个性化字段内不能嵌入 MJ 参数。"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$countMatches": [
                    {
                      "$ref": "request.providerOptions.anymodelx-midjourney.mjQuality"
                    },
                    "-{2,}|[‐‑‒–—―−﹘﹣－]"
                  ]
                },
                0
              ]
            },
            "message": "参考、排除、质量或个性化字段内不能嵌入 MJ 参数。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/midjourney/tasks",
          "contentType": "application/json",
          "body": {
            "model": "midjourney",
            "mode": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "request.model"
                    },
                    "mj-fast"
                  ]
                },
                "then": "fast",
                "else": "relax"
              }
            },
            "prompt": {
              "$concat": [
                {
                  "$trim": {
                    "$ref": "request.prompt"
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:v|version|niji)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.version"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$ne": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            },
                            "auto"
                          ]
                        }
                      ]
                    },
                    "then": {
                      "$if": {
                        "condition": {
                          "$in": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            },
                            [
                              "niji 7",
                              "niji 8"
                            ]
                          ]
                        },
                        "then": {
                          "$concat": [
                            " --",
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            }
                          ]
                        },
                        "else": {
                          "$concat": [
                            " --v ",
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.version"
                            }
                          ]
                        }
                      }
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$ne": [
                            {
                              "$coalesce": [
                                {
                                  "$ref": "request.aspectRatio"
                                },
                                "auto"
                              ]
                            },
                            "auto"
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:ar|aspect)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --ar ",
                        {
                          "$coalesce": [
                            {
                              "$ref": "request.aspectRatio"
                            },
                            "auto"
                          ]
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$eq": [
                            {
                              "$lower": {
                                "$coalesce": [
                                  {
                                    "$ref": "request.resolution"
                                  },
                                  "1k"
                                ]
                              }
                            },
                            "2k"
                          ]
                        },
                        {
                          "$eq": [
                            {
                              "$countMatches": [
                                {
                                  "$trim": {
                                    "$ref": "request.prompt"
                                  }
                                },
                                "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hsｈＨｓＳ][dｄＤ](?:[^a-z0-9_]|$)"
                              ]
                            },
                            0
                          ]
                        }
                      ]
                    },
                    "then": " --hd",
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$eq": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.raw"
                            },
                            true
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:raw|style\\s+raw)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": " --raw",
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.stylize"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:s|stylize)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --s ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.stylize"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.chaos"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:c|chaos)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --c ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.chaos"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.weird"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:w|weird)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --w ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.weird"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.imageWeight"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:iw)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --iw ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.imageWeight"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.styleReference"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sref)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --sref ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.styleReference"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.styleWeight"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sw)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --sw ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.styleWeight"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.seed"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:seed)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --seed ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.seed"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.mjQuality"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:q|quality)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --q ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.mjQuality"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$eq": [
                            {
                              "$ref": "request.providerOptions.anymodelx-midjourney.tile"
                            },
                            true
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:tile)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": " --tile",
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.exp"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:exp)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --exp ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.exp"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.styleVersion"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:sv)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --sv ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.styleVersion"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.profile"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:p|profile)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --p ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.profile"
                        }
                      ]
                    },
                    "else": null
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$and": [
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$trim": {
                                  "$toString": {
                                    "$ref": "request.providerOptions.anymodelx-midjourney.negativePrompt"
                                  }
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$not": {
                            "$gt": [
                              {
                                "$countMatches": [
                                  {
                                    "$trim": {
                                      "$ref": "request.prompt"
                                    }
                                  },
                                  "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:no)\\b"
                                ]
                              },
                              0
                            ]
                          }
                        }
                      ]
                    },
                    "then": {
                      "$concat": [
                        " --no ",
                        {
                          "$ref": "request.providerOptions.anymodelx-midjourney.negativePrompt"
                        }
                      ]
                    },
                    "else": null
                  }
                }
              ]
            },
            "base64Array": {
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
          "path": "/v1/midjourney/tasks/{{taskId}}",
          "query": {
            "split": "1"
          }
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$if": {
              "condition": {
                "$or": [
                  {
                    "$eq": [
                      {
                        "$upper": {
                          "$ref": "response.status"
                        }
                      },
                      "REQUIRES_REVIEW"
                    ]
                  },
                  {
                    "$and": [
                      {
                        "$eq": [
                          {
                            "$upper": {
                              "$ref": "response.status"
                            }
                          },
                          "SUCCESS"
                        ]
                      },
                      {
                        "$not": {
                          "$and": [
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$map": {
                                      "from": {
                                        "$ref": "response.data"
                                      },
                                      "as": "entry",
                                      "in": {
                                        "$ref": "entry.url"
                                      }
                                    }
                                  }
                                },
                                4
                              ]
                            },
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$filter": {
                                      "from": {
                                        "$map": {
                                          "from": {
                                            "$ref": "response.data"
                                          },
                                          "as": "entry",
                                          "in": {
                                            "$ref": "entry.url"
                                          }
                                        }
                                      },
                                      "as": "url",
                                      "where": {
                                        "$gt": [
                                          {
                                            "$countMatches": [
                                              {
                                                "$ref": "url"
                                              },
                                              "^https?://[^/\\s]+"
                                            ]
                                          },
                                          0
                                        ]
                                      }
                                    }
                                  }
                                },
                                4
                              ]
                            }
                          ]
                        }
                      }
                    ]
                  }
                ]
              },
              "then": "failed",
              "else": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$upper": {
                          "$ref": "response.status"
                        }
                      },
                      "NOT_START"
                    ]
                  },
                  "then": "pending",
                  "else": {
                    "$upper": {
                      "$ref": "response.status"
                    }
                  }
                }
              }
            }
          },
          "images": {
            "$if": {
              "condition": {
                "$and": [
                  {
                    "$eq": [
                      {
                        "$upper": {
                          "$ref": "response.status"
                        }
                      },
                      "SUCCESS"
                    ]
                  },
                  {
                    "$and": [
                      {
                        "$eq": [
                          {
                            "$len": {
                              "$map": {
                                "from": {
                                  "$ref": "response.data"
                                },
                                "as": "entry",
                                "in": {
                                  "$ref": "entry.url"
                                }
                              }
                            }
                          },
                          4
                        ]
                      },
                      {
                        "$eq": [
                          {
                            "$len": {
                              "$filter": {
                                "from": {
                                  "$map": {
                                    "from": {
                                      "$ref": "response.data"
                                    },
                                    "as": "entry",
                                    "in": {
                                      "$ref": "entry.url"
                                    }
                                  }
                                },
                                "as": "url",
                                "where": {
                                  "$gt": [
                                    {
                                      "$countMatches": [
                                        {
                                          "$ref": "url"
                                        },
                                        "^https?://[^/\\s]+"
                                      ]
                                    },
                                    0
                                  ]
                                }
                              }
                            }
                          },
                          4
                        ]
                      }
                    ]
                  }
                ]
              },
              "then": {
                "$map": {
                  "from": {
                    "$ref": "response.data"
                  },
                  "as": "entry",
                  "in": {
                    "$ref": "entry.url"
                  }
                }
              },
              "else": null
            }
          },
          "message": {
            "$if": {
              "condition": {
                "$eq": [
                  {
                    "$upper": {
                      "$ref": "response.status"
                    }
                  },
                  "REQUIRES_REVIEW"
                ]
              },
              "then": "REQUIRES_REVIEW：请保留任务号核对原单，不要重复提交。",
              "else": {
                "$if": {
                  "condition": {
                    "$and": [
                      {
                        "$eq": [
                          {
                            "$upper": {
                              "$ref": "response.status"
                            }
                          },
                          "SUCCESS"
                        ]
                      },
                      {
                        "$not": {
                          "$and": [
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$map": {
                                      "from": {
                                        "$ref": "response.data"
                                      },
                                      "as": "entry",
                                      "in": {
                                        "$ref": "entry.url"
                                      }
                                    }
                                  }
                                },
                                4
                              ]
                            },
                            {
                              "$eq": [
                                {
                                  "$len": {
                                    "$filter": {
                                      "from": {
                                        "$map": {
                                          "from": {
                                            "$ref": "response.data"
                                          },
                                          "as": "entry",
                                          "in": {
                                            "$ref": "entry.url"
                                          }
                                        }
                                      },
                                      "as": "url",
                                      "where": {
                                        "$gt": [
                                          {
                                            "$countMatches": [
                                              {
                                                "$ref": "url"
                                              },
                                              "^https?://[^/\\s]+"
                                            ]
                                          },
                                          0
                                        ]
                                      }
                                    }
                                  }
                                },
                                4
                              ]
                            }
                          ]
                        }
                      }
                    ]
                  },
                  "then": "返回的四张图片不完整，请核对原任务。",
                  "else": {
                    "$coalesce": [
                      {
                        "$ref": "response.error.message"
                      },
                      {
                        "$ref": "response.error"
                      },
                      {
                        "$ref": "response.message"
                      }
                    ]
                  }
                }
              }
            }
          },
          "resultEphemeral": true
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
