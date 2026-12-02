package production

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type SourceWindow struct {
	StartQuote    string `json:"startQuote"`
	EndQuote      string `json:"endQuote"`
	RevisitReason string `json:"revisitReason,omitempty"`
}

func (window SourceWindow) Bounds(text string) (int, int, error) {
	start, end := strings.TrimSpace(window.StartQuote), strings.TrimSpace(window.EndQuote)
	if dialogueKey(start) == "" || dialogueKey(end) == "" {
		return 0, 0, fmt.Errorf("取材必须给出含正文的首尾原文引句")
	}
	first, last := strings.Index(text, start), strings.Index(text, end)
	if first >= 0 && last >= 0 && strings.LastIndex(text, start) == first && strings.LastIndex(text, end) == last {
		if last < first {
			return 0, 0, fmt.Errorf("取材尾句位于起句之前")
		}
		return first, last + len(end), nil
	}
	// 引句只可能在空白、分段或全半角标点上与原文不同。逐字不中时忽略这些排版差异再匹配一次，
	// 避免把可用的取材误判成“不存在或不唯一”；真实缺失、真实重复仍会在这里失败。
	hay, hayStarts, hayEnds := normalizeForMatch(text)
	startRunes := normalizeRunes(start)
	endRunes := normalizeRunes(end)
	startFirst, startLast := indexRunes(hay, startRunes)
	endFirst, endLast := indexRunes(hay, endRunes)
	if startFirst < 0 || endFirst < 0 || startFirst != startLast || endFirst != endLast {
		return 0, 0, fmt.Errorf("取材首尾引句在本章中不存在或不唯一")
	}
	if endFirst < startFirst {
		return 0, 0, fmt.Errorf("取材尾句位于起句之前")
	}
	startByte := hayStarts[startFirst]
	endByte := hayEnds[endFirst+len(endRunes)-1]
	if endByte < startByte {
		return 0, 0, fmt.Errorf("取材尾句位于起句之前")
	}
	return startByte, endByte, nil
}

// normalizeForMatch 把原文压成忽略空白、分段（含字面量 "\n"）、引号以及逗号/句号差异的字符序列，
// 并保留每个字符回到原文的字节区间，使匹配成功后仍能切出正确的原文片段。
func normalizeForMatch(s string) ([]rune, []int, []int) {
	type item struct {
		r          rune
		start, end int
	}
	items := make([]item, 0, len(s))
	for i, r := range s {
		items = append(items, item{r: r, start: i, end: i + utf8.RuneLen(r)})
	}
	out := make([]rune, 0, len(items))
	starts := make([]int, 0, len(items))
	ends := make([]int, 0, len(items))
	collapsed := false
	for j := 0; j < len(items); j++ {
		it := items[j]
		// 原文里存在字面量 "\n"/"\r"/"\t"（反斜杠加字母）而不是真正换行的情况，一并当作排版空白处理。
		if it.r == '\\' && j+1 < len(items) && (items[j+1].r == 'n' || items[j+1].r == 'r' || items[j+1].r == 't') {
			j++
			continue
		}
		if unicode.IsSpace(it.r) || isQuoteRune(it.r) {
			continue
		}
		// 省略号数量在网文与模型引句间经常漂移（…… / ……… / ...），视为同一个断句标记。
		if it.r == '…' {
			if collapsed {
				ends[len(ends)-1] = it.end
				continue
			}
			out = append(out, '|')
			starts = append(starts, it.start)
			ends = append(ends, it.end)
			collapsed = true
			continue
		}
		if isClauseRune(it.r) {
			if collapsed {
				ends[len(ends)-1] = it.end
				continue
			}
			out = append(out, '|')
			starts = append(starts, it.start)
			ends = append(ends, it.end)
			collapsed = true
			continue
		}
		out = append(out, it.r)
		starts = append(starts, it.start)
		ends = append(ends, it.end)
		collapsed = false
	}
	return out, starts, ends
}

func normalizeRunes(s string) []rune {
	runes, _, _ := normalizeForMatch(s)
	return runes
}

func isQuoteRune(r rune) bool {
	switch r {
	case '“', '”', '‘', '’', '"', '\'', '「', '」', '『', '』', '`':
		return true
	}
	return false
}

// isClauseRune 归并句读差异：逗号、句号、顿号在引句校验里视为同一个断句标记。
func isClauseRune(r rune) bool {
	switch r {
	case '。', '．', '.', '，', ',', '、':
		return true
	}
	return false
}

// indexRunes 返回 needle 在 hay 中第一次和最后一次出现的位置；不存在时返回 -1, -1。
func indexRunes(hay, needle []rune) (int, int) {
	if len(needle) == 0 || len(hay) < len(needle) {
		return -1, -1
	}
	first, last := -1, -1
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	return first, last
}

func validatePlanWindows(episodes []PlannedEpisode, chapters []Chapter) error {
	texts := make(map[int]string, len(chapters))
	uses := map[int]int{}
	for _, chapter := range chapters {
		texts[chapter.Index] = chapter.Text
	}
	for _, episode := range episodes {
		for _, chapter := range episode.Chapters {
			uses[chapter]++
		}
	}
	lastEnd := map[int]int{}
	for index, episode := range episodes {
		for chapter := range episode.SourceWindows {
			if !slices.Contains(episode.Chapters, chapter) {
				return fmt.Errorf("分集 %d 的取材范围引用了不属于本集的第 %d 章", index+1, chapter)
			}
		}
		for _, chapter := range episode.Chapters {
			window, ok := episode.SourceWindows[chapter]
			if !ok {
				if uses[chapter] > 1 {
					return fmt.Errorf("第 %d 章被拆为多集，分集 %d 缺少 sourceWindows 的首尾引句", chapter, index+1)
				}
				continue
			}
			start, end, err := window.Bounds(texts[chapter])
			if err != nil {
				return fmt.Errorf("分集 %d 第 %d 章：%w", index+1, chapter, err)
			}
			if start < lastEnd[chapter] && dialogueKey(window.RevisitReason) == "" {
				return fmt.Errorf("分集 %d 与前集在第 %d 章的取材有重叠或倒序。若为有意复述，请在 revisitReason 中交代回看目的或新视角", index+1, chapter)
			}
			lastEnd[chapter] = max(lastEnd[chapter], end)
		}
	}
	return nil
}
