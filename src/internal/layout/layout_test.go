package layout_test

import (
	"os"
	"path/filepath"
	"testing"

	"actflow/internal/layout"
	"actflow/internal/model"
	"actflow/internal/template"
	"actflow/internal/theme"
)

func assertNoBoxOverlap(t *testing.T, sc *layout.Scene) {
	t.Helper()
	for i := 0; i < len(sc.Boxes); i++ {
		a := sc.Boxes[i]
		for j := i + 1; j < len(sc.Boxes); j++ {
			b := sc.Boxes[j]
			margin := 0.5
			if a.Kind == "phase_header" || b.Kind == "phase_header" {
				// Phase headers must maintain comfortable (>= 8px) breathing clearance from nodes/fork bars/notes.
				margin = -8.0
			}
			if a.Rect.Intersects(b.Rect, margin) {
				t.Errorf("bounding-box collision (margin=%.1f) between %s(%s) %+v and %s(%s) %+v",
					margin, a.Kind, a.ID, a.Rect, b.Kind, b.ID, b.Rect)
			}
		}
	}
}

func assertUniformSteps(t *testing.T, sc *layout.Scene) {
	t.Helper()
	var w, h float64
	count := 0
	for _, n := range sc.Nodes {
		if n.Type != "step" {
			continue
		}
		count++
		if count == 1 {
			w, h = n.W, n.H
		} else {
			if n.W != w || n.H != h {
				t.Errorf("step %q has size %.1fx%.1f, expected uniform %.1fx%.1f", n.ID, n.W, n.H, w, h)
			}
		}
		if n.W < 190 {
			t.Errorf("step %q width %.1f < 190", n.ID, n.W)
		}
		if n.H < 44 {
			t.Errorf("step %q height %.1f < 44", n.ID, n.H)
		}
	}
}

func assertRailsDistinct(t *testing.T, sc *layout.Scene) {
	t.Helper()
	for i := 0; i < len(sc.Rails); i++ {
		for j := i + 1; j < len(sc.Rails); j++ {
			a, b := sc.Rails[i], sc.Rails[j]
			if a.Side != b.Side {
				continue
			}
			aMin, aMax := a.FromY, a.ToY
			if aMin > aMax {
				aMin, aMax = aMax, aMin
			}
			bMin, bMax := b.FromY, b.ToY
			if bMin > bMax {
				bMin, bMax = bMax, bMin
			}
			// If Y spans overlap, X slots MUST be distinct.
			if aMin <= bMax && bMin <= aMax && a.RailX == b.RailX {
				t.Errorf("overlapping %s rails %q and %q share RailX=%.1f", a.Side, a.ID, b.ID, a.RailX)
			}
		}
	}
}

func assertCanvasContainsAll(t *testing.T, sc *layout.Scene) {
	t.Helper()
	for _, b := range sc.Boxes {
		if b.Rect.X < 0 || b.Rect.Y < 0 || b.Rect.Right() > sc.Width || b.Rect.Bottom() > sc.Height {
			t.Errorf("box %s(%s) %+v exceeds canvas %.1fx%.1f", b.Kind, b.ID, b.Rect, sc.Width, sc.Height)
		}
	}
	for _, r := range sc.Rails {
		if r.RailX < 8 || r.RailX > sc.Width-8 {
			t.Errorf("rail %q RailX=%.1f too close to canvas edge (W=%.1f)", r.ID, r.RailX, sc.Width)
		}
	}
}

func TestLayoutComplexNestedAndMultiRail(t *testing.T) {
	yml := `
title: 複雜巢狀與多軌道壓力測試
theme: thesis
phases:
  - id: p1
    title: 階段一：初始化與驗證
    subtitle: "(Ch 1)"
    color: slate
    nodes:
      - type: start
        id: start
      - type: step
        id: init
        label: 建立全域結構並初始化所有參數
        sub: 超長副標測試自動統一撐寬所有活動步驟框
        note:
          side: right
          text: "右側多行備註測試，\n確認不與右軌道衝突"
  - id: p2
    title: 階段二：平行分叉與巢狀條件
    subtitle: "(Ch 2)"
    color: teal
    nodes:
      - type: fork
        id: fork_main
        label: 三路平行管線
        branches:
          - label: 管線一
            nodes:
              - type: step
                id: f_a1
                label: 執行第一管線前處理
                note:
                  side: left
                  text: "最左分支備註，\n應落在左側留白區"
              - type: step
                id: f_a2
                label: 執行第一管線驗證
          - label: 管線二
            nodes:
              - type: choice
                id: nested_choice
                label: 快取命中？
                branches:
                  - guard: "[是]"
                    nodes:
                      - type: step
                        id: hit
                        label: 讀取快取結果
                  - guard: "[否]"
                    nodes:
                      - type: step
                        id: miss
                        label: 重新計算結果
          - label: 管線三
            nodes:
              - type: step
                id: f_c1
                label: 執行第三管線分析
                note:
                  side: right
                  text: "最右分支備註"
  - id: p3
    title: 階段三：雙折返與終止
    subtitle: "(Ch 3)"
    color: blue
    nodes:
      - type: decision
        id: inner_loop
        label: 局部收斂？
        goto: fork_main
        rail: left
        rail_label: 局部重算
      - type: decision
        id: outer_loop
        label: 全域達標？
        goto: init
        rail: left
        rail_label: 完整重啟
      - type: step
        id: finish
        label: 輸出最終報表
      - type: end
        id: end
links:
  - from: finish
    to: init
    rail: right
    style: dashed
    label: 跨輪參數回饋
  - from: f_c1
    to: finish
    rail: right
    style: dashed
    color: blue
    label: 側路旁通指標
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML failed: %v", err)
	}
	res := model.Check(d, false)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Errors)
	}
	th, _ := theme.Get(d.Theme)
	sc, err := layout.Build(d, th)
	if err != nil {
		t.Fatalf("layout.Build failed: %v", err)
	}

	assertUniformSteps(t, sc)
	assertNoBoxOverlap(t, sc)
	assertRailsDistinct(t, sc)
	assertCanvasContainsAll(t, sc)

	if len(sc.Rails) != 4 {
		t.Fatalf("expected 4 rails (2 left loops + 2 right links), got %d", len(sc.Rails))
	}
}

func TestLayoutSkillExamplesIfPresent(t *testing.T) {
	exDir := filepath.Join("..", "..", "..", "examples")
	files := []string{"minimal.yaml", "dual-pipeline.yaml", "parallel-fork-join.yaml"}
	for _, f := range files {
		p := filepath.Join(exDir, f)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		t.Run(f, func(t *testing.T) {
			d, err := model.LoadFile(p)
			if err != nil {
				t.Fatalf("LoadFile(%s): %v", f, err)
			}
			res := model.Check(d, true)
			if !res.OK() {
				t.Fatalf("Check(%s) errors: %v", f, res.Errors)
			}
			for _, thName := range theme.ValidNames() {
				th, _ := theme.Get(thName)
				sc, err := layout.Build(d, th)
				if err != nil {
					t.Fatalf("Build(%s, %s): %v", f, thName, err)
				}
				assertUniformSteps(t, sc)
				assertNoBoxOverlap(t, sc)
				assertRailsDistinct(t, sc)
				assertCanvasContainsAll(t, sc)
			}
		})
	}
}

func TestChoiceEarlyEndBranch(t *testing.T) {
	yml := `
title: 分支提早結束測試
nodes:
  - type: start
  - type: choice
    id: c1
    label: 資料合法？
    branches:
      - guard: "[否]"
        nodes:
          - type: step
            id: abort
            label: 記錄錯誤並終止
          - type: end
            id: early_end
      - guard: "[是]"
        nodes:
          - type: step
            id: ok_step
            label: 繼續處理資料
  - type: step
    id: after
    label: 輸出最終結果
  - type: end
    id: main_end
`
	d, err := model.ParseYAML([]byte(yml))
	if err != nil {
		t.Fatalf("ParseYAML: %v", err)
	}
	res := model.Check(d, false)
	if !res.OK() {
		t.Fatalf("Check: %v", res.Errors)
	}
	th, _ := theme.Get("clean")
	sc, err := layout.Build(d, th)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	assertUniformSteps(t, sc)
	assertNoBoxOverlap(t, sc)
	assertCanvasContainsAll(t, sc)
}

func TestPhaseHeaderNeverCollidesWithForkOrEntryDiamond(t *testing.T) {
	// 1. Built-in swimlane template (left loop + right link both targeting fork at top of phase 2).
	swimYAML, err := template.Get("swimlane")
	if err != nil {
		t.Fatalf("template.Get(swimlane): %v", err)
	}
	t.Run("builtin_swimlane_template", func(t *testing.T) {
		d, err := model.ParseYAML([]byte(swimYAML))
		if err != nil {
			t.Fatalf("ParseYAML: %v", err)
		}
		th, _ := theme.Get(d.Theme)
		sc, err := layout.Build(d, th)
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		assertUniformSteps(t, sc)
		assertNoBoxOverlap(t, sc)
		assertRailsDistinct(t, sc)
		assertCanvasContainsAll(t, sc)
	})

	// 2. Destructive long 19-CJK-char phase title + incoming left & right rails targeting fork.
	longTitleYAML := `
title: 超長階段標題與平行分叉防碰撞回歸測試
theme: thesis
phases:
  - id: p1
    title: 階段一：初始化
    subtitle: "(1.1)"
    color: slate
    nodes:
      - type: start
        id: start
      - type: step
        id: init
        label: 建立初始資料結構
  - id: p2
    title: 階段二：超長階段標題平行探索與修補引擎
    subtitle: "(1.2 節：雙向軌道同時匯入分叉點)"
    color: teal
    nodes:
      - type: fork
        id: fk
        label: 平行探索管線
        branches:
          - label: 軌跡 A
            nodes:
              - type: step
                id: ta
                label: 執行軌跡甲計算
          - label: 軌跡 B
            nodes:
              - type: step
                id: tb
                label: 執行軌跡乙計算
      - type: step
        id: repair
        label: 執行局部修補
  - id: p3
    title: 階段三：收斂與中止
    color: blue
    nodes:
      - type: decision
        id: stop
        label: 達時間上限？
        goto: fk
        rail: left
        rail_label: 繼續迭代
      - type: end
        id: end
links:
  - from: repair
    to: fk
    rail: right
    style: dashed
    label: 候選記憶回傳
`
	t.Run("long_phase_title_dual_rails_into_fork", func(t *testing.T) {
		d, err := model.ParseYAML([]byte(longTitleYAML))
		if err != nil {
			t.Fatalf("ParseYAML: %v", err)
		}
		th, _ := theme.Get(d.Theme)
		sc, err := layout.Build(d, th)
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		assertUniformSteps(t, sc)
		assertNoBoxOverlap(t, sc)
		assertRailsDistinct(t, sc)
		assertCanvasContainsAll(t, sc)
	})
}

func TestChoiceWithNoteNeverOverlapsGuardLabel(t *testing.T) {
	for _, side := range []string{"left", "right"} {
		t.Run("side_"+side, func(t *testing.T) {
			yml := `
title: Choice Note 防碰撞測試
theme: clean
nodes:
  - type: start
    id: start
  - type: choice
    id: gate
    label: 快取命中？
    note:
      side: ` + side + `
      text: "不可壓到左右守衛標籤\n應避開分支水平臂"
    branches:
      - guard: "[是：命中快取]"
        nodes:
          - type: step
            id: hit
            label: 讀取快取資料
      - guard: "[否：重新計算]"
        nodes:
          - type: step
            id: miss
            label: 計算最新結果
  - type: end
    id: end
`
			d, err := model.ParseYAML([]byte(yml))
			if err != nil {
				t.Fatalf("ParseYAML: %v", err)
			}
			th, _ := theme.Get(d.Theme)
			sc, err := layout.Build(d, th)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			assertUniformSteps(t, sc)
			assertNoBoxOverlap(t, sc)
			assertCanvasContainsAll(t, sc)

			if len(sc.Notes) != 1 {
				t.Fatalf("expected 1 note, got %d", len(sc.Notes))
			}
			nt := sc.Notes[0]
			// Explicitly verify note box and dot do not intersect any guard text item.
			for _, txt := range sc.Texts {
				if txt.Kind != "guard" {
					continue
				}
				// Approximate guard text box for verification
				gw := float64(len([]rune(txt.Text))) * txt.FontSize
				gx := txt.X
				if txt.Anchor == "middle" {
					gx -= gw / 2.0
				} else if txt.Anchor == "end" {
					gx -= gw
				}
				gRect := layout.Rect{X: gx, Y: txt.Y - txt.FontSize, W: gw, H: txt.FontSize + 3.0}
				if nt.Box.Intersects(gRect, 0) {
					t.Errorf("note box %+v overlaps guard %q box %+v", nt.Box, txt.Text, gRect)
				}
				if side == "right" && nt.DotX <= gRect.Right() {
					t.Errorf("right note DotX=%.1f sits inside or left of right guard %q (right=%.1f)", nt.DotX, txt.Text, gRect.Right())
				}
				if side == "left" && nt.DotX >= gRect.X {
					t.Errorf("left note DotX=%.1f sits inside or right of left guard %q (x=%.1f)", nt.DotX, txt.Text, gRect.X)
				}
			}
		})
	}
}
