package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/production"
)

// TestDramaSkillSectionBudget 单页预算较旧保守值更宽，且不超过可用 room（保证单页可入选）。
func TestDramaSkillSectionBudget(t *testing.T) {
	for _, room := range []int{200, 8000, 32000, 100000} {
		budget := dramaSkillSectionBudget(room)
		old := max(1, min(4096, room/4))
		if budget <= old {
			t.Fatalf("room=%d 新预算 %d 应大于旧保守值 %d", room, budget, old)
		}
		if budget > room {
			t.Fatalf("room=%d 单页预算 %d 不应超过 room（否则单页无法入选）", room, budget)
		}
		if budget < 1 {
			t.Fatalf("room=%d 预算应有正下限", room)
		}
	}
	if got := dramaSkillSectionBudget(8000); got != 4000 {
		t.Fatalf("room=8000 期望 min(8192,4000)=4000，got %d", got)
	}
	if got := dramaSkillSectionBudget(100000); got != 8192 {
		t.Fatalf("超大 room 应封顶 8192，got %d", got)
	}
}

// TestDramaSkillSectionBudgetKeepsMethodChapterWhole 方法章在新预算下整章成页，章尾 keyed 开关不被裁。
func TestDramaSkillSectionBudgetKeepsMethodChapterWhole(t *testing.T) {
	// 单一标题下的长方法章（无内部子标题），keyed 开关写在章尾正文。
	const keyedTail = "CombatEnhance：打戏启用运镜锁，keyed 开关在此章尾部。\n"
	body := "# 分镜方法\n" + strings.Repeat("运镜要有动机。\n", 300) + keyedTail
	skill := &production.WritingSkill{Files: []production.WritingSkillFile{{Path: "references/分镜.md", Content: body}}}
	tokens := cloudAgentEstimatedTokens([]byte(body))
	room := 8000
	oldCap := max(1, min(4096, room/4)) // 2000
	newCap := dramaSkillSectionBudget(room)
	if !(tokens > oldCap && tokens <= newCap) {
		t.Fatalf("样例方法章应介于旧上限与新上限之间：tokens=%d old=%d new=%d", tokens, oldCap, newCap)
	}
	// 旧预算把方法章切成多页。
	oldReader := mustIndexDramaSkill(t, skill, oldCap)
	if len(oldReader.Index()) < 2 {
		t.Fatalf("旧预算应把长方法章切页，got %d 页", len(oldReader.Index()))
	}
	// 新预算整章一页，选读该页得到含章尾 keyed 开关的完整方法章。
	newReader := mustIndexDramaSkill(t, skill, newCap)
	if len(newReader.Index()) != 1 {
		t.Fatalf("新预算应整章成页，got %d 页", len(newReader.Index()))
	}
	got, err := readDramaSkillSections(newReader.Index(), []int{1}, dramaSkillTestLoader(skill))
	if err != nil || !strings.Contains(got, keyedTail) {
		t.Fatalf("整章选读应保留章尾 keyed 开关：%q，%v", got, err)
	}
}
