package app

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"yingce/backend/internal/outbound"
)

func isMidjourneyImagine(protocol string) bool {
	switch strings.TrimSpace(protocol) {
	case "zfzone-midjourney", "anymodelx-midjourney":
		return true
	}
	return false
}

var (
	mjCommand     = regexp.MustCompile(`(?:-{2,}|[-‐‑‒–—―−﹘﹣－]*[‐‑‒–—―−﹘﹣－][-‐‑‒–—―−﹘﹣－]*)[\s\p{Z}]*([A-Za-zＡ-Ｚａ-ｚ]+)`)
	mjPermutation = regexp.MustCompile(`[{｛][^{}｛｝]*[,，][^{}｛｝]*[}｝]`)
	mjDigits      = regexp.MustCompile(`^[0-9]+$`)
	mjDecimal     = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)$`)
	mjProfile     = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// 只规范命令而不改写描述、风格 URL 或排除词。预扣前和插件组装前使用相同的命令边界。
func normalizeMJPrompt(prompt string) string {
	matches := mjCommand.FindAllStringSubmatchIndex(prompt, -1)
	if len(matches) == 0 {
		return strings.TrimSpace(prompt)
	}
	var out strings.Builder
	out.WriteString(strings.TrimSpace(prompt[:matches[0][0]]))
	for i, match := range matches {
		end := len(prompt)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		name := strings.ToLower(mjHalfWidth(prompt[match[2]:match[3]]))
		arg := strings.TrimSpace(prompt[match[1]:end])
		switch name {
		case "v", "version", "niji", "ar", "aspect", "s", "stylize", "c", "chaos", "w", "weird", "q", "quality", "sv", "sw", "iw", "seed", "exp", "style":
			arg = mjHalfWidth(arg)
		}
		if out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString("--" + name)
		if arg != "" {
			out.WriteString(" " + arg)
		}
	}
	return out.String()
}

func mjHalfWidth(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '！' && r <= '～' {
			return r - 0xfee0
		}
		return r
	}, s)
}

var mjFields = map[string]string{
	"version": "v", "stylize": "s", "chaos": "c", "weird": "w", "raw": "raw", "tile": "tile",
	"imageWeight": "iw", "styleReference": "sref", "styleWeight": "sw", "seed": "seed",
	"mjQuality": "q", "exp": "exp", "styleVersion": "sv", "profile": "p", "negativePrompt": "no",
}
var mjAliases = map[string]string{"version": "v", "aspect": "ar", "stylize": "s", "chaos": "c", "weird": "w", "quality": "q", "profile": "p"}

func mjInvalid(message string) error {
	return imageParameterAdmissionError("prompt", "invalid_combination", "Midjourney："+message)
}

// 可选项的非空默认值会在能力投影、计费和执行时反复补回，无法按版本和参考图安全省略。
func validateMJDefaults(image *ImageCapabilityConfig) error {
	for _, p := range image.Parameters {
		if !p.IsEnabled() || p.Default == nil || p.Default == "" {
			continue
		}
		switch p.Name {
		case "imageWeight", "styleWeight", "styleVersion", "mjQuality", "exp":
			return BadAuthRequest("Midjourney 参数 " + p.Label + " 依赖版本或参考图，请清空默认值")
		}
	}
	return nil
}

// 这里只合并用于校验的有效值和长度；实际命令由协议插件拼接，任务正文仍为用户原文。
func validateMidjourneyImagine(input canvasGenerationInput) error {
	if input.Config.Count != "" && input.Config.Count != "1" {
		return mjInvalid("普通生图每次只能提交一组")
	}
	if input.Mask != nil || len(input.ReferenceImages) > 4 {
		return mjInvalid("普通生图最多支持 4 张垫图，不支持蒙版")
	}
	var encoded int64
	for _, media := range input.ReferenceImages {
		switch strings.ToLower(strings.TrimSpace(media.MimeType)) {
		case "", "image/png", "image/jpeg", "image/webp":
		default:
			return mjInvalid("垫图仅支持 PNG、JPEG 或 WebP")
		}
		if media.Bytes < 0 || media.Bytes > 8<<20 {
			return mjInvalid("参考图编码合计不能超过 8 MiB")
		}
		if media.DataURL != "" {
			encoded += int64(len(media.DataURL))
		} else if media.Bytes > 0 {
			encoded += (media.Bytes+2)/3*4 + int64(len("data:"+media.MimeType+";base64,"))
		}
	}
	if encoded > 8<<20 {
		return mjInvalid("参考图编码合计不能超过 8 MiB")
	}
	config := input.Config
	if config.ImageParameters == nil && input.Metadata["providerOptions"] != nil {
		return mjInvalid("请通过图片参数配置 MJ 选项")
	}
	resolution := strings.ToLower(strings.TrimSpace(config.ImageResolution))
	if resolution != "" && resolution != "1k" && resolution != "2k" {
		return mjInvalid("仅支持 1K 或 2K 档位")
	}
	hd := resolution == "2k"
	prompt := normalizeMJPrompt(input.Prompt)
	if prompt == "" || strings.HasPrefix(prompt, "--") || mjPermutation.MatchString(prompt) || strings.Contains(prompt, "::") {
		return mjInvalid("请填写画面描述，不支持排列或多段加权")
	}
	flags := make(map[string]string)
	for _, part := range strings.Split(prompt, " --")[1:] {
		name, arg, _ := strings.Cut(part, " ")
		if alias := mjAliases[name]; alias != "" {
			name = alias
		}
		switch name {
		case "niji":
			name, arg = "v", "niji "+arg
		case "style":
			if !strings.EqualFold(arg, "raw") {
				return mjInvalid("仅支持 --style raw")
			}
			if _, seen := flags["style"]; seen {
				return mjInvalid("请勿重复指定 --style")
			}
			flags["style"] = "raw"
			continue
		case "raw", "hd", "sd", "tile":
			if arg != "" {
				return mjInvalid("--" + name + " 不接受参数值")
			}
		case "fast", "turbo", "relax", "r", "repeat", "video", "draft", "thinking", "cref", "cw", "oref", "ow", "stop":
			return mjInvalid("当前线路不支持 --" + name)
		case "ar", "v", "s", "c", "w", "seed", "q", "exp", "sref", "sw", "sv", "iw", "p", "no":
			if arg == "" || name == "v" && strings.HasPrefix(arg, "niji") {
				return mjInvalid("请填写 --" + name + " 的值")
			}
		default:
			return mjInvalid("当前生图线路不支持 --" + name)
		}
		if _, seen := flags[name]; seen {
			return mjInvalid("请勿重复指定同一参数或版本")
		}
		flags[name] = arg
	}
	_, manualHD := flags["hd"]
	_, manualSD := flags["sd"]
	if manualHD && !hd || manualSD && hd {
		return mjInvalid("--hd 请选择 2K，--sd 请选择 1K，不能混用")
	}
	units := mjUTF16Length(prompt)
	if hd && !manualHD {
		units += len(" --hd")
	}
	if _, manual := flags["ar"]; !manual && config.Size != "" && config.Size != "auto" {
		flags["ar"] = config.Size
		units += len(" --ar " + config.Size)
	}
	for field, name := range mjFields {
		value := config.ImageParameters[field]
		if value == nil || value == false || value == "" || field == "version" && value == "auto" {
			continue
		}
		arg := fmt.Sprint(value)
		if number, ok := value.(float64); ok {
			arg = strconv.FormatFloat(number, 'f', -1, 64)
		}
		if mjCommand.MatchString(arg) || mjPermutation.MatchString(arg) || strings.Contains(arg, "::") {
			return mjInvalid("选项值中不能嵌入其他命令、排列或多段加权")
		}
		if _, manual := flags[name]; manual || name == "raw" && flags["style"] == "raw" {
			continue
		}
		if strings.TrimSpace(arg) == "" {
			return mjInvalid("参数值不能为空白")
		}
		flags[name] = arg
		units += len(" --" + name)
		if value != true {
			units += 1 + mjUTF16Length(arg)
		}
		if name == "v" && strings.HasPrefix(arg, "niji ") {
			units -= len("v ")
		}
	}
	version := flags["v"]
	if version == "" {
		version = "8.2"
		units += len(" --v 8.2")
	}
	limit := 10000
	switch version {
	case "9":
		limit = 6000
	case "8.1", "8.2", "niji 8":
	case "7", "niji 7":
		if hd || manualSD {
			return mjInvalid("V7 和 Niji 7 仅支持标准画质，请选择 1K 并移除 --hd / --sd")
		}
	default:
		return mjInvalid("请选择 V9、V8.2、V8.1、V7、Niji 8 或 Niji 7")
	}
	if units > limit {
		return mjInvalid(fmt.Sprintf("含参数的完整提示词最多 %d 个 UTF-16 代码单元", limit))
	}
	return validateMJFlags(flags, version, hd, len(input.ReferenceImages))
}

func mjUTF16Length(text string) int {
	n := 0
	for _, r := range text {
		n += utf16.RuneLen(r)
	}
	return n
}

func validateMJFlags(flags map[string]string, version string, hd bool, imageCount int) error {
	if ratio := flags["ar"]; ratio != "" {
		w, h, _ := strings.Cut(ratio, ":")
		x, ex := strconv.ParseUint(w, 10, 32)
		y, ey := strconv.ParseUint(h, 10, 32)
		limit := uint64(14)
		if hd {
			limit = 4
		}
		if ex != nil || ey != nil || x == 0 || y == 0 || max(x, y) > limit*min(x, y) {
			return mjInvalid(fmt.Sprintf("画幅应为正整数宽:高，范围 1:%d 至 %d:1", limit, limit))
		}
	}
	if q := flags["q"]; q != "" && (version != "7" || q != "0.25" && q != "0.5" && q != "1") {
		return mjInvalid("仅 V7 支持 --q 0.25、0.5 或 1")
	}
	if flags["exp"] != "" && version != "7" && version != "8.1" && version != "8.2" {
		return mjInvalid("--exp 仅支持 V7、V8.1 和 V8.2")
	}
	for name, high := range map[string]uint64{"s": 1000, "c": 100, "w": 3000, "seed": 4294967295, "exp": 100, "sw": 1000} {
		if v := flags[name]; v != "" {
			n, err := strconv.ParseUint(v, 10, 32)
			if err != nil || n > high {
				return mjInvalid(fmt.Sprintf("--%s 必须是 0 至 %d 的整数", name, high))
			}
		}
	}
	if iw := flags["iw"]; iw != "" {
		n, err := strconv.ParseFloat(iw, 64)
		if imageCount == 0 || !mjDecimal.MatchString(iw) || err != nil || n > 3 {
			return mjInvalid("--iw 需要添加垫图，权重范围 0 至 3")
		}
	}
	if flags["sref"] == "" && (flags["sw"] != "" || flags["sv"] != "") {
		return mjInvalid("--sw 和 --sv 需要先指定 --sref")
	}
	if sv := flags["sv"]; sv != "" && (!mjDigits.MatchString(sv) || len(sv) > 8) {
		return mjInvalid("--sv 必须为 1 至 8 位数字")
	}
	for _, ref := range strings.Fields(flags["sref"]) {
		if !mjDigits.MatchString(ref) && ref != "random" && (strings.ContainsAny(ref, "?#") || !outbound.IsPublicHTTPSMediaURL(ref)) {
			return mjInvalid("--sref 仅接受数字风格码、random 或无查询参数的公网 HTTPS 图片直链")
		}
	}
	for _, code := range strings.Fields(flags["p"]) {
		if !mjProfile.MatchString(code) || len(flags["p"]) > 256 {
			return mjInvalid("请填写有效的个性化代码 --p")
		}
	}
	return nil
}
