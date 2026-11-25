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
