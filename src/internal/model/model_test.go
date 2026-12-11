package model_test

import (
	"strings"
	"testing"

	"actflow/internal/model"
)

func TestParseAndCheckValidMinimal(t *testing.T) {
	yml := `
title: 測試流程
theme: clean
nodes:
  - type: start
  - type: step
    id: s1
    label: 載入資料
  - type: decision
    id: d1
    label: 是否完成？
    goto: s1
  - type: end
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML failed: %v", err)
	}
	if !d.ShowLegend() {
		t.Fatalf("expected ShowLegend() default true")
	}
	res := model.Check(d, true)
	if !res.OK() {
		t.Fatalf("expected OK, got errors: %v", res.Errors)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("expected 0 strict-uml warnings, got: %v", res.Warnings)
	}
}

func TestCheckErrorCases(t *testing.T) {
	cases := []struct {
		name     string
		yaml     string
		wantRule string
	}{
		{
			name: "missing start",
			yaml: `
nodes:
  - type: step
    id: s1
    label: 執行任務
  - type: end
`,
			wantRule: "uml.start",
		},
		{
			name: "missing end",
			yaml: `
nodes:
  - type: start
  - type: step
    id: s1
    label: 執行任務
`,
			wantRule: "uml.end",
		},
		{
			name: "bad goto target",
			yaml: `
nodes:
  - type: start
  - type: decision
    id: d1
    label: 完成？
    goto: nonexistent
  - type: end
`,
			wantRule: "decision.goto",
		},
		{
			name: "duplicate id",
			yaml: `
nodes:
  - type: start
    id: dup
  - type: step
    id: dup
    label: 執行任務
  - type: end
`,
			wantRule: "id.duplicate",
		},
		{
			name: "fork with less than 2 branches",
			yaml: `
nodes:
  - type: start
  - type: fork
    id: f1
    branches:
      - label: only one
        nodes:
          - type: step
            id: a
            label: 執行任務
  - type: end
`,
			wantRule: "fork.branches",
		},
		{
			name: "invalid theme",
			yaml: `
theme: neon
nodes:
  - type: start
  - type: end
`,
			wantRule: "theme",
		},
		{
			name: "invalid lang",
			yaml: `
lang: fr
nodes:
  - type: start
  - type: end
`,
			wantRule: "lang",
		},
		{
			name: "invalid phase_style",
			yaml: `
phase_style: dotted
nodes:
  - type: start
  - type: end
`,
			wantRule: "phase_style",
		},
		{
			name: "bad link target",
			yaml: `
nodes:
  - type: start
    id: s
  - type: end
    id: e
links:
  - from: s
    to: missing_node
`,
			wantRule: "links.to",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, err := model.ParseYAML([]byte(tc.yaml))
			if err != nil {
				t.Fatalf("ParseYAML unexpected error: %v", err)
			}
			res := model.Check(d, false)
			if res.OK() {
				t.Fatalf("expected error %q, got OK", tc.wantRule)
			}
			found := false
			for _, e := range res.Errors {
				if e.Rule == tc.wantRule {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected rule %q in errors %v", tc.wantRule, res.Errors)
			}
		})
	}
}

func TestStrictUMLWarnings(t *testing.T) {
	yml := `
nodes:
  - type: start
  - type: step
    id: s1
    label: 資料處理模組
  - type: decision
    id: d1
    label: 完成？
    pass_guard: 是
    branch_guard: 否
    goto: s1
  - type: end
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML failed: %v", err)
	}
	res := model.Check(d, true)
	if !res.OK() {
		t.Fatalf("strict-uml should warn, not fail with errors: %v", res.Errors)
	}
	if len(res.Warnings) < 3 {
		t.Fatalf("expected >= 3 strict-uml warnings (noun step + 2 unbracketed guards), got %d: %v", len(res.Warnings), res.Warnings)
	}
	joined := ""
	for _, w := range res.Warnings {
		joined += w.String() + "\n"
	}
	if !strings.Contains(joined, "strict-uml") {
		t.Fatalf("expected strict-uml rule tag in warnings: %s", joined)
	}
}

func TestLanguageDetectionAndExplicitOverride(t *testing.T) {
	enYAML := `
title: Build Pipeline
nodes:
  - type: start
  - type: step
    id: s1
    label: Build project
  - type: decision
    id: d1
    label: Tests passed?
    goto: s1
  - type: end
`
	d, err := model.ParseYAML([]byte(enYAML))
	if err != nil {
		t.Fatalf("ParseYAML: %v", err)
	}
	if got := d.EffectiveLang(); got != "en" {
		t.Fatalf("expected auto lang en, got %q", got)
	}
	var dec *model.Node
	d.WalkNodes(func(n *model.Node) {
		if n.ID == "d1" {
			dec = n
		}
	})
	if dec == nil || dec.PassGuard != "[Yes]" || dec.BranchGuard != "[No]" {
		t.Fatalf("expected English auto guards [Yes]/[No], got %q / %q", dec.PassGuard, dec.BranchGuard)
	}

	// Explicit override to zh refreshes auto guards.
	d.ApplyLang("zh")
	if d.EffectiveLang() != "zh" || dec.PassGuard != "[是]" || dec.BranchGuard != "[否]" {
		t.Fatalf("ApplyLang(zh) failed: lang=%q guards=%q/%q", d.EffectiveLang(), dec.PassGuard, dec.BranchGuard)
	}

	// Mixed CJK + English auto-detects zh, explicit lang: en overrides it.
	mixedYAML := `
title: API 呼叫流程
lang: en
nodes:
  - type: start
  - type: step
    id: s1
    label: Call API 並驗證
  - type: decision
    id: d1
    label: OK?
    goto: s1
  - type: end
`
	dm, err := model.ParseYAML([]byte(mixedYAML))
	if err != nil {
		t.Fatalf("ParseYAML mixed: %v", err)
	}
	if dm.EffectiveLang() != "en" {
		t.Fatalf("expected explicit lang en to override CJK auto-detect, got %q", dm.EffectiveLang())
	}
}

func TestStrictUMLChineseVerbsRegression(t *testing.T) {
	validLabels := []string{
		"接收使用者查詢並界定範圍",
		"列出所有活躍對話清單",
		"抽取人類提示與工具參數",
		"過濾思考過程與系統雜訊",
		"移除過期暫存檔案",
		"擷取關鍵錯誤片段",
		"加入最優與次優候選",
		"往上看下一階",
		"把結果存入清單",
		"猜下一個可能位置",
		"讓指標前進一步",
		"看目前剩餘配額",
	}
	for _, lbl := range validLabels {
		yml := "nodes:\n  - type: start\n  - type: step\n    id: s1\n    label: " + lbl + "\n  - type: end\n"
		d, err := model.ParseYAML([]byte(yml))
		if err != nil {
			t.Fatalf("ParseYAML(%q): %v", lbl, err)
		}
		res := model.Check(d, true)
		if !res.OK() || len(res.Warnings) != 0 {
			t.Errorf("valid Chinese verb step %q triggered unexpected warnings: %v", lbl, res.Warnings)
		}
	}

	nounLabels := []string{
		"資料處理模組",
		"演算法狀態",
		"最終結果清單",
	}
	for _, lbl := range nounLabels {
		yml := "nodes:\n  - type: start\n  - type: step\n    id: s1\n    label: " + lbl + "\n  - type: end\n"
		d, err := model.ParseYAML([]byte(yml))
		if err != nil {
			t.Fatalf("ParseYAML(%q): %v", lbl, err)
		}
		res := model.Check(d, true)
		if len(res.Warnings) == 0 {
			t.Errorf("noun-phrase step %q expected strict-uml warning, got 0", lbl)
		}
	}
}
