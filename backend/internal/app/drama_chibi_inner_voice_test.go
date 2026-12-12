package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/production"
)

// 开启后，资产提取与分镜的任务提示词各带一行启用说明；分集规划不带，未开启的作品任何任务都不带。
func TestDramaChibiInnerVoiceReachesBibleAndScriptTasks(t *testing.T) {
	chapters := []DramaChapterInput{{Title: "第一章", Text: "录音机还在播。"}, {Title: "第二章", Text: "她推门进来。"}, {Title: "第三章", Text: "天亮了。"}}
	asset, script := production.ChibiInnerVoiceLine(true, false), production.ChibiInnerVoiceLine(true, true)
	for _, enabled := range []bool{false, true} {
		service, upstream := newDramaTestService(t)
		settings := DramaSettings{Settings: production.Settings{ChibiInnerVoice: enabled}, MediaMode: DramaMediaAuto, ReviewMode: DramaReviewAuto, Models: fakeDramaModels}
		settings.Storyboard.SegmentMode, settings.Storyboard.SegmentSeconds = production.SegmentFixed, 5
		summary, err := service.CreateDrama("usr-drama", CreateDramaRequest{Name: "心声", Start: true, Settings: settings, Chapters: chapters})
		if err != nil {
			t.Fatal(err)
		}
		if summary.Production.Settings.ChibiInnerVoice != enabled {
			t.Fatalf("setting not persisted: %+v", summary.Production.Settings)
		}
		runDramaTicks(t, service, summary.Project.ID, 28)
		var bible, scriptTasks int
		for _, task := range upstream.requests {
			if task.Type != "canvas_text" {
				continue
			}
			system, _ := task.Input["config"].(map[string]any)["systemPrompt"].(string)
			text := system + "\n" + task.Prompt
			switch {
			case strings.Contains(system, "作品圣经"):
				bible++
				if strings.Contains(text, script) || strings.Contains(text, asset) != enabled {
					t.Errorf("bible task must carry the asset line when enabled: %s", task.Prompt)
				}
			case strings.Contains(system, "镜头表"):
				scriptTasks++
				if strings.Contains(text, asset) || strings.Contains(text, script) != enabled {
					t.Errorf("script task must carry the script line when enabled: %s", task.Prompt)
				}
			case strings.Contains(system, "分集"):
				if strings.Contains(text, "Q版") {
					t.Errorf("plan task must not mention the feature: %s", task.Prompt)
				}
			}
		}
		if bible == 0 || scriptTasks == 0 {
			t.Fatalf("missing bible or script task: %d, %d", bible, scriptTasks)
		}
	}
}
