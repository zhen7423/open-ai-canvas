// 两个独立包复用 Imagine 语法；中转与原生接口的速度、垫图和分图合同不同。
export function midjourneySpec(vendor, {ref,omit,coalesce,map,filter,eq,ne,gt,lte,and,or,not,len,trim,lower,upper,conditional,sorted,bearer,jsonCreate}) {
  const direct = vendor === "AnyModelX";
  const id = direct ? "anymodelx-midjourney" : "zfzone-midjourney";
  const baseUrl = direct ? "https://anymodelx.com" : "https://zfzone.xyz";
  const models = direct ? ["mj-fast", "mj-relax", "midjourney"] : ["mj-fast", "mj-relax"];
  const modelDescription = direct ? "mj-fast 对应 fast，mj-relax 或 midjourney 对应 relax。出站 model 固定 midjourney。" : "mj-fast 或 mj-relax，速度由模型决定。";
  const path = "/v1/midjourney/tasks";
  const model = ref("request.model");
  const prompt = trim(ref("request.prompt"));
  const images = sorted(ref("request.images"));
  const option = name => ref("request.providerOptions." + id + "." + name);
  const concat = (...parts) => ({ $concat: parts });
  const oneOf = (value, values) => ({ $in: [value, values] });
  const ratios = ["auto", "1:1", "3:2", "2:3", "4:3", "3:4", "4:5", "5:4", "16:9", "9:16", "21:9", "9:21", "2:1", "1:2"];
  const ratio = coalesce(ref("request.aspectRatio"), "auto");
  const resolution = lower(coalesce(ref("request.resolution"), "1k"));
  const hd = eq(resolution, "2k");
  const count = pattern => ({ $countMatches: [prompt, "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:" + pattern + ")\\b"] });
  const has = pattern => gt(count(pattern), 0);
  const qualityCount = { $countMatches: [prompt, "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hsｈＨｓＳ][dｄＤ](?:[^a-z0-9_]|$)"] };
  const manualHD = { $countMatches: [prompt, "(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)[\\s\\p{Z}]*[hｈＨ][dｄＤ](?:[^a-z0-9_]|$)"] };
  const version = option("version");
  const versionFlag = "v|version|niji";
  const autoVersion = not(has(versionFlag));
  const niji = oneOf(version, ["niji 7", "niji 8"]);
  const versions = ["auto", "8.2", "8.1", "9", "7", "niji 8", "niji 7"];
  const hasValue = pattern => gt({ $countMatches:[prompt,"(?i)(?:-{2,}|[‐‑‒–—―−﹘﹣－]+)\\s*(?:" + pattern + ")(?:[\\s\\p{Z}]|$)"] },0);
  const matchesVersion = (options,pattern) => conditional(autoVersion,oneOf(coalesce(version,"auto"),options),hasValue(pattern));
  const v7 = matchesVersion(["7"],"(?:v|version)\\s+7");
  const supportsExp = matchesVersion(["auto","7","8.1","8.2"],"(?:v|version)\\s+(?:7|8\\.[12])");
  const fields = [
    ["stylize", "风格化", "integer", "s", "s|stylize", {min:0,max:1000}],
    ["chaos", "差异度", "integer", "c", "c|chaos", {min:0,max:100}],
    ["weird", "怪异度", "integer", "w", "w|weird", {min:0,max:3000}],
    ["imageWeight", "垫图权重", "number", "iw", "iw", {min:0,max:3,step:0.1}],
    ["styleReference", "风格参考图 URL 或风格码", "string", "sref", "sref", {maxLength:2048}],
    ["styleWeight", "风格参考权重", "integer", "sw", "sw", {min:0,max:1000}],
    ["seed", "随机种子", "integer", "seed", "seed", {min:0,max:4294967295}],
    ["mjQuality", "V7 渲染质量", "string", "q", "q|quality", {values:["0.25","0.5","1"]}],
    ["tile", "无缝贴图", "boolean", "tile", "tile"],
    ["exp", "实验美学", "integer", "exp", "exp", {min:0,max:100}],
    ["styleVersion", "风格参考版本", "string", "sv", "sv", {maxLength:8}],
    ["profile", "个性化代码", "string", "p", "p|profile", {maxLength:256}],
    ["negativePrompt", "排除元素", "string", "no", "no", {maxLength:1024}]
  ];
  const privateField = (name,label,type,other) => ({name,label,type,binding:"providerOptions."+id+"."+name,...other});
  const present = name => gt(len(trim({$toString:option(name)})),0);
  const finalPrompt = concat(prompt,
    conditional(and(autoVersion,present("version"),ne(version,"auto")), conditional(niji,concat(" --",version),concat(" --v ",version))),
    conditional(and(ne(ratio,"auto"),not(has("ar|aspect"))),concat(" --ar ",ratio)),
    conditional(and(hd,eq(qualityCount,0))," --hd"),
    conditional(and(eq(option("raw"),true),not(has("raw|style\\s+raw")))," --raw"),
    ...fields.map(([name,,type,flag,pattern]) => {
      const toggle = type === "boolean";
      return conditional(and(toggle ? eq(option(name),true) : present(name),not(has(pattern))),toggle ? " --"+flag : concat(" --"+flag+" ",option(name)));
    })
  );
  const status = upper(ref("response.status"));
  const review = eq(status,"REQUIRES_REVIEW");
  const success = eq(status,"SUCCESS");
  const urls = map(ref("response.data"),"entry",ref("entry.url"));
  const complete = and(eq(len(urls),4),eq(len(filter(urls,"url",gt({$countMatches:[ref("url"),"^https?://[^/\\s]+"]},0))),4));
  const invalid = and(success,not(complete));
  const inputImages = omit(map(images,"item",ref("item.value")));
  const body = direct
    ? {model:"midjourney",mode:conditional(eq(model,"mj-fast"),"fast","relax"),prompt:finalPrompt,base64Array:inputImages}
    : {model,prompt:finalPrompt,n:1,images:inputImages};
  return {
    id, providerId:id, version:direct ? "1.0.0" : "1.1.0", name:vendor+" Midjourney", vendor, capability:"image",
    baseUrl,auth:bearer,
    description:vendor+" Midjourney 文生图与垫图，Fast / Relax 两种速度，标准或原生高清，每次返回四张独立图片。",
    readmeIntro:"在影策导入此协议，渠道地址填 "+baseUrl+"，使用 "+vendor+(direct ? " 的新版 MJ 密钥。" : " 的网关令牌。")+"新建 mj-fast、mj-relax 两个图片模型，均绑定 "+id+"。"+modelDescription+"每次提交一组，保存四张独立图片。请按次配置两个模型各自的 imageResolution 分档价格，1k 标准，2k 原生高清。不要配置按输出张数计费。",
    params:[
      ["model","string",true,direct ? "model + mode" : "model",modelDescription],
      ["prompt","string",true,"prompt","手写同名提示词参数优先。可直接使用 --tile、--exp、--sv 等版本支持的开关。"],
      ["images","media[]",false,direct ? "base64Array" : "images","最多四张，按顺序发送公网 HTTPS 地址或图片 Data URL，编码合计不超过 8 MiB。"],
      ["aspectRatio","string",false,"prompt --ar","自动时不追加画幅。"],
      ["resolution","string",false,"prompt --hd","默认 1k。选择 2k 自动添加 --hd，支持 V9、V8.1、V8.2 和 Niji 8。"],
      ["imageCount","integer",false,direct ? "不发送" : "n","固定一次提交。"],
      ["providerOptions","object",false,"prompt","版本、风格化、差异度、怪异度、原始风格、参考权重、种子、V7 渲染质量、平铺、实验美学、风格版本、个性化代码和排除词。"]
    ],
    imageParameters:[
      {name:"size",label:"画幅比例",type:"string",binding:"aspectRatio",encoding:"ratio",values:ratios,default:"auto"},
      {name:"imageResolution",label:"分辨率",type:"string",binding:"resolution",values:["1k","2k"],default:"1k",pricing:true},
      {name:"count",label:"生成组数",type:"integer",binding:"imageCount",min:1,max:1,default:1},
      privateField("version","MJ 版本","string",{values:versions,default:"auto"}),
      privateField("raw","原始风格","boolean",{default:false}),
      ...fields.map(([name,label,type,,,bounds])=>privateField(name,label,type,bounds))
    ],
    validations:[
      {assert:oneOf(model,models),message:"请选择 "+models.join("、")+"。"},
      {assert:and(gt(len(prompt),0),lte(len(prompt),10000)),message:"请填写不超过 10000 字符的提示词。"},
      {assert:oneOf(coalesce(ref("request.imageCount"),1),[0,1]),message:"每次只能提交一组，返回四张独立图片。"},
      {assert:oneOf(ratio,ratios),message:"请选择支持的画幅比例，或使用自动并在提示词中写 --ar。"},
      {assert:oneOf(resolution,["1k","2k"]),message:"分辨率仅支持 1K 或 2K。"},
      {assert:lte(len(images),4),message:"垫图最多四张。"},
      {assert:eq(len(filter(images,"img",or(eq(ref("img.role"),"mask"),not(or({$publicHttpsUrl:ref("img.value")},gt({$countMatches:[ref("img.value"),"^data:image/(png|jpeg|webp);base64,"]},0)))))),0),message:"请使用公网 HTTPS 图片或 PNG、JPEG、WebP Data URL，不支持蒙版。"},
      {assert:lte({$sum:map(images,"img",len(ref("img.value")))},8388608),message:"参考图编码合计不能超过 8 MiB。"},
      {assert:and(lte(qualityCount,1),or(eq(qualityCount,0),eq(manualHD,conditional(hd,1,0)))),message:"画质参数与分辨率冲突或重复。使用 --hd 请选 2K，使用 --sd 请选 1K。"},
      {assert:lte(count(versionFlag),1),message:"请只选择一个 MJ 版本。"},
      {assert:or(autoVersion,hasValue("(?:v|version)\\s+(?:7|9|8\\.[12])|niji\\s+[78]")),message:"仅支持 V7、V8.1、V8.2、V9、Niji 7 和 Niji 8。"},
      {assert:eq({$countMatches:[prompt,"\\{[^{}]*[,，][^{}]*\\}"]},0),message:"一次只可提交一组，请移除花括号排列。"},
      {assert:or(not(hd),matchesVersion(["auto","9","8.1","8.2","niji 8"],"(?:v|version)\\s+(?:9|8\\.[12])|niji\\s+8")),message:"2K 仅支持 V9、V8.1、V8.2 和 Niji 8。"},
      {assert:or(not(or(present("mjQuality"),has("q|quality"))),and(v7,lte(count("q|quality"),1),or(not(has("q|quality")),hasValue("(?:q|quality)\\s+(?:0\\.25|0\\.5|1)")))),message:"仅 V7 支持 --q 0.25、0.5 或 1。"},
      {assert:or(not(or(has("exp"),present("exp"))),supportsExp),message:"--exp 仅支持 V7、V8.1 和 V8.2。"},
      {assert:or(not(present("styleVersion")),eq({$countMatches:[option("styleVersion"),"^[0-9]{1,8}$"]},1)),message:"风格参考版本必须为数字。"},
      {assert:not(has("fast|relax|turbo|repeat|r|video|draft|thinking|stop|cref|cw|oref|ow")),message:"请用模型选择速度，不支持批量、视频、草稿、思考、提前停止或角色与对象参考。"},
      ...["styleReference","negativePrompt","profile","mjQuality"].map(name=>({assert:eq({$countMatches:[option(name),"-{2,}|[‐‑‒–—―−﹘﹣－]"]},0),message:"参考、排除、质量或个性化字段内不能嵌入 MJ 参数。"}))
    ],
    create:jsonCreate(path,body),
    poll:{method:"GET",path:path+"/{{taskId}}",...(direct ? {query:{split:"1"}} : {})},
    response:{
      taskId:coalesce(ref("response.id"),ref("taskId")),
      status:conditional(or(review,invalid),"failed",conditional(eq(status,"NOT_START"),"pending",status)),
      images:conditional(and(success,complete),urls),
      message:conditional(review,"REQUIRES_REVIEW：请保留任务号核对原单，不要重复提交。",conditional(invalid,"返回的四张图片不完整，请核对原任务。",coalesce(ref("response.error.message"),ref("response.error"),ref("response.message")))),
      resultEphemeral:true
    },
    notes:"提交 POST /v1/midjourney/tasks 后读取 id，由影策定时 GET /v1/midjourney/tasks/{id}"+(direct ? "?split=1" : "")+"。SUCCESS 读取 data[].url。FAILURE、REQUIRES_REVIEW 停止查询，保留原单。V9 支持标准和高清，含参数最多 6000 个 UTF-16 单元。提示词已写版本、画幅或风格参数时优先使用手写值。手写画质必须与面板一致。仅 V7 可设 --q 0.25、0.5、1；--exp 仅适用于 V7、V8.x。不开放 --thinking、--draft、融图、识图或续作。"+(direct ? "接口文档：https://anymodelx.com/docs/midjourney" : "")
  };
}
