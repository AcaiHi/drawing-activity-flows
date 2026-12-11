package render_test

import (
	"regexp"
	"strings"
	"testing"

	"actflow/internal/layout"
	"actflow/internal/model"
	"actflow/internal/render"
	"actflow/internal/theme"
)

func assertSVGPurity(t *testing.T, svg string) {
	t.Helper()
	// First child element inside <svg ...> must be white <rect x="0" y="0" ... fill="#FFFFFF"/>.
	lines := strings.Split(strings.TrimSpace(svg), "\n")
	if len(lines) < 2 {
		t.Fatalf("SVG too short")
	}
	if !strings.HasPrefix(lines[0], "<svg ") {
		t.Fatalf("expected <svg> root, got %q", lines[0])
	}
	firstChild := strings.TrimSpace(lines[1])
	if !strings.HasPrefix(firstChild, `<rect x="0" y="0"`) || !strings.Contains(firstChild, `fill="#FFFFFF"`) {
		t.Fatalf("first child inside <svg> must be white background <rect>, got %q", firstChild)
	}

	forbidden := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"<style>", regexp.MustCompile(`(?i)<\s*style\b`)},
		{"class=", regexp.MustCompile(`\bclass\s*=`)},
		{"<marker>", regexp.MustCompile(`(?i)<\s*marker\b`)},
		{"<foreignObject>", regexp.MustCompile(`(?i)<\s*foreignObject\b`)},
		{"<linearGradient>", regexp.MustCompile(`(?i)<\s*linearGradient\b`)},
		{"<radialGradient>", regexp.MustCompile(`(?i)<\s*radialGradient\b`)},
		{"<filter>", regexp.MustCompile(`(?i)<\s*filter\b`)},
		{"<clipPath>", regexp.MustCompile(`(?i)<\s*clipPath\b`)},
		{"<tspan>", regexp.MustCompile(`(?i)<\s*tspan\b`)},
		{"opacity=", regexp.MustCompile(`\bopacity\s*=`)},
	}
	for _, f := range forbidden {
		if f.re.MatchString(svg) {
			t.Errorf("forbidden Visio-unsafe token %s found in SVG", f.name)
		}
	}

	// Verify all step rects (rx="7") share strictly identical width & height attributes.
	stepRe := regexp.MustCompile(`<rect x="[^"]+" y="[^"]+" width="([^"]+)" height="([^"]+)" rx="7"`)
	matches := stepRe.FindAllStringSubmatch(svg, -1)
	if len(matches) == 0 {
		t.Errorf("expected at least one step <rect rx=\"7\"> in SVG")
	}
	for i, m := range matches {
		if i > 0 && (m[1] != matches[0][1] || m[2] != matches[0][2]) {
			t.Errorf("step rect #%d has %sx%s, expected uniform %sx%s", i, m[1], m[2], matches[0][1], matches[0][2])
		}
	}
}

func TestSVGPurityAllThemesAndWidthMM(t *testing.T) {
	yml := `
title: 三主題純淨度測試 & <XML> 轉義
width_mm: 150
phases:
  - id: p1
    title: 階段一：啟動
    subtitle: "(1.1)"
    color: slate
    nodes:
      - type: start
        id: start
      - type: step
        id: a
        label: 載入輸入資料 & 驗證
        sub: 確認欄位 < 100
        note:
          side: right
          text: "測試多行備註\n不得產生 tspan"
  - id: p2
    title: 階段二：平行與決策
    color: teal
    nodes:
      - type: fork
        id: fk
        label: 平行運算
        branches:
          - label: 支線 A
            nodes:
              - type: step
                id: fa
                label: 執行運算 A
          - label: 支線 B
            nodes:
              - type: step
                id: fb
                label: 執行運算 B
      - type: decision
        id: dec
        label: 完成？
        goto: fk
        rail: left
        rail_label: 繼續迭代
      - type: end
        id: end
links:
  - from: fb
    to: a
    rail: right
    style: dashed
    label: 回饋
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML: %v", err)
	}
	for _, thName := range theme.ValidNames() {
		t.Run(thName, func(t *testing.T) {
			th, _ := theme.Get(thName)
			sc, err := layout.Build(d, th)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			svg := render.ToSVG(sc)
			assertSVGPurity(t, svg)
			if !strings.Contains(svg, `width="150mm"`) {
				t.Errorf("expected physical width=\"150mm\" in SVG header")
			}
			if !strings.Contains(svg, "&amp;") || !strings.Contains(svg, "&lt;") {
				t.Errorf("expected proper XML escaping of & and <")
			}
			if thName == "bw" && !strings.Contains(svg, `stroke-dasharray=`) {
				t.Errorf("expected bw theme to emit distinct dash patterns")
			}
		})
	}
}

func TestEnglishDiagramAutoLegendAndGuards(t *testing.T) {
	yml := `
title: English Workflow Pipeline
theme: clean
legend: true
phases:
  - id: p1
    title: "Stage 1: Ingest"
    nodes:
      - type: start
        id: s
      - type: step
        id: load
        label: Load input records
      - type: fork
        id: par
        label: Parallel processing
        branches:
          - label: Branch A
            nodes:
              - type: step
                id: a
                label: Validate schema
          - label: Branch B
            nodes:
              - type: step
                id: b
                label: Extract metrics
      - type: decision
        id: ok
        label: All checks passed?
        goto: load
        rail: left
      - type: end
        id: e
links:
  - from: b
    to: load
    rail: right
    style: dashed
    label: Feedback
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML: %v", err)
	}
	res := model.Check(d, true)
	if !res.OK() || len(res.Warnings) != 0 {
		t.Fatalf("expected 0 errors/warnings for valid English YAML, got err=%v warn=%v", res.Errors, res.Warnings)
	}
	th, _ := theme.Get(d.Theme)
	sc, err := layout.Build(d, th)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	svg := render.ToSVG(sc)
	assertSVGPurity(t, svg)

	for _, zhToken := range []string{"初始／終止", "活動節點", "決策／匯合", "平行分叉／匯合", "主迴圈折返", "跨階段連線", "[是]", "[否]"} {
		if strings.Contains(svg, zhToken) {
			t.Errorf("English diagram must not contain hardcoded Chinese token %q", zhToken)
		}
	}
	for _, enToken := range []string{"Start / End", "Activity", "Decision / Merge", "Fork / Join", "Loop", "Cross-Phase Link", "[Yes]", "[No]"} {
		if !strings.Contains(svg, enToken) {
			t.Errorf("English diagram missing expected English token %q", enToken)
		}
	}
}

func TestCompactDashedAndInheritFont(t *testing.T) {
	yml := `
title: Compact Dashed Web Flow
theme: clean
compact: true
phase_style: dashed
font_family: inherit
phases:
  - id: p1
    title: "Stage 1: Parse"
    color: slate
    nodes:
      - type: start
      - type: step
        id: s1
        label: Parse incoming payload
  - id: p2
    title: "Stage 2: Emit"
    color: teal
    nodes:
      - type: step
        id: s2
        label: Emit vector output
      - type: end
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML: %v", err)
	}
	res := model.Check(d, true)
	if !res.OK() || len(res.Warnings) != 0 {
		t.Fatalf("Check failed: err=%v warn=%v", res.Errors, res.Warnings)
	}
	th, _ := theme.Get(d.Theme)
	sc, err := layout.Build(d, th)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if sc.StepH != 34 {
		t.Fatalf("expected compact step height 34, got %.1f", sc.StepH)
	}
	svg := render.ToSVG(sc)
	assertSVGPurity(t, svg)

	if !strings.Contains(svg, `stroke-dasharray="7,4"`) {
		t.Errorf("expected dashed phase group frame stroke-dasharray=\"7,4\"")
	}
	if strings.Contains(svg, `font-family=`) {
		t.Errorf("expected font_family: inherit to omit font-family attributes")
	}
	if !strings.Contains(svg, `height="34" rx="7"`) {
		t.Errorf("expected compact 34px step rect in SVG")
	}
}

func TestCrossPlatformBrowserCandidates(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		list := render.BrowserCandidatesForOS(goos)
		if len(list) == 0 {
			t.Errorf("expected non-empty headless browser candidates for %s", goos)
		}
	}
}
