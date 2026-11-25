package template

import "fmt"

// Get returns a starter YAML template by name ("minimal" or "swimlane").
func Get(name string) (string, error) {
	switch name {
	case "", "minimal":
		return minimalTemplate, nil
	case "swimlane":
		return swimlaneTemplate, nil
	default:
		return "", fmt.Errorf("unknown template %q (valid: minimal, swimlane)", name)
	}
}

const minimalTemplate = `title: 簡易活動流程範例
theme: clean
legend: true

nodes:
  - type: start
    id: start
  - type: step
    id: prepare
    label: 載入輸入資料並初始化
  - type: step
    id: process
    label: 執行核心運算與修補
    sub: 產生本輪候選方案
  - type: decision
    id: converged
    label: 是否達終止條件？
    pass_guard: "[是]"
    branch_guard: "[否]"
    goto: process
    rail: left
  - type: step
    id: output
    label: 輸出最終結果
  - type: end
    id: done
`

const swimlaneTemplate = `title: 三階段方法總覽活動圖
theme: thesis
legend: true

phases:
  - id: p1
    title: 階段一：初始化
    subtitle: "(1.1 節)"
    color: slate
    nodes:
      - type: start
        id: start
      - type: step
        id: init
        label: 建立問題模型並初始化
        sub: 載入參數與初始解
        note:
          side: right
          text: "建立全域結構，\n確保後續僅產出合法解"

  - id: p2
    title: 階段二：平行探索與修補
    subtitle: "(1.2 節)"
    color: teal
    nodes:
      - type: fork
        id: parallel_eval
        label: 平行候選探索
        branches:
          - label: 軌跡 A
            nodes:
              - type: step
                id: track_a
                label: 挖掘並重建部分解
                sub: 依權重抽樣局部重組
          - label: 軌跡 B
            nodes:
              - type: step
                id: track_b
                label: 執行定價搜尋並補列
                sub: 嘗試跨區塊直接改善
      - type: step
        id: local_search
        label: 執行區域搜尋並更新菁英
        sub: 嚴格下降至局部最佳
        note:
          side: left
          text: "保留歷史最佳骨架，\n避免重複探索無效區域"

  - id: p3
    title: 階段三：回饋與中止
    subtitle: "(1.3 節)"
    color: blue
    nodes:
      - type: step
        id: feedback
        label: 更新回饋權重與記憶
      - type: decision
        id: stop_check
        label: 達計算時間或評估上限？
        pass_guard: "[是]"
        branch_guard: "[否]"
        goto: parallel_eval
        rail: left
      - type: step
        id: emit
        label: 輸出全域最佳解
      - type: end
        id: end

links:
  - from: local_search
    to: parallel_eval
    rail: right
    style: dashed
    color: amber
    label: 候選記憶交接
`
