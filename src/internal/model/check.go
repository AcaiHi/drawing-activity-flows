package model

import (
	"fmt"
	"strings"
	"unicode"

	"actflow/internal/measure"
	"actflow/internal/theme"
)

// Issue represents a validation error or warning.
type Issue struct {
	Severity string // "error" | "warn"
	Rule     string
	Message  string
}

func (i Issue) String() string {
	if i.Rule != "" {
		return fmt.Sprintf("%s [%s]: %s", strings.ToUpper(i.Severity), i.Rule, i.Message)
	}
	return fmt.Sprintf("%s: %s", strings.ToUpper(i.Severity), i.Message)
}

// CheckResult holds all errors and warnings from validating a Diagram.
type CheckResult struct {
	Errors   []Issue
	Warnings []Issue
}

// OK reports whether there are zero errors.
func (r CheckResult) OK() bool {
	return len(r.Errors) == 0
}

func (r *CheckResult) addErr(rule, format string, args ...any) {
	r.Errors = append(r.Errors, Issue{
		Severity: "error",
		Rule:     rule,
		Message:  fmt.Sprintf(format, args...),
	})
}

func (r *CheckResult) addWarn(rule, format string, args ...any) {
	r.Warnings = append(r.Warnings, Issue{
		Severity: "warn",
		Rule:     rule,
		Message:  fmt.Sprintf(format, args...),
	})
}

var validNodeTypes = map[string]bool{
	"start":    true,
	"end":      true,
	"step":     true,
	"choice":   true,
	"decision": true,
	"fork":     true,
}

// Check validates diagram structure, references, and optional UML conventions.
func Check(d *Diagram, strictUML bool) CheckResult {
	var res CheckResult
	if d == nil {
		res.addErr("diagram", "diagram is nil")
		return res
	}

	if _, ok := theme.Get(d.Theme); !ok {
		res.addErr("theme", "unknown theme %q (valid: %s)", d.Theme, strings.Join(theme.ValidNames(), ", "))
	}
	if d.Lang != "" && d.Lang != "auto" && d.Lang != "zh" && d.Lang != "en" {
		res.addErr("lang", "unknown lang %q (valid: auto, zh, en)", d.Lang)
	}
	if d.PhaseStyle != "" && d.PhaseStyle != "band" && d.PhaseStyle != "dashed" {
		res.addErr("phase_style", "unknown phase_style %q (valid: band, dashed)", d.PhaseStyle)
	}
	if d.BoxWidth < 0 {
		res.addErr("box_width", "box_width must be >= 0 (got %d)", d.BoxWidth)
	}
	if d.WidthMM < 0 {
		res.addErr("width_mm", "width_mm must be >= 0 (got %.2f)", d.WidthMM)
	}

	if len(d.Phases) == 0 && len(d.Nodes) == 0 {
		res.addErr("structure", "diagram must define either 'phases' or 'nodes'")
		return res
	}
	if len(d.Phases) > 0 && len(d.Nodes) > 0 {
		res.addErr("structure", "specify either 'phases' or top-level 'nodes', not both")
	}

	for i, p := range d.Phases {
		if p == nil {
			res.addErr("phase", "phases[%d] is null", i)
			continue
		}
		if strings.TrimSpace(p.Title) == "" {
			res.addErr("phase", "phases[%d] requires a non-empty 'title'", i)
		}
		if len(p.Nodes) == 0 {
			res.addErr("phase", "phases[%d] (%q) must contain at least one node", i, p.Title)
		}
	}

	idSet := make(map[string]bool)
	startCount := 0
	endCount := 0

	var checkNodes func(nodes []*Node, path string)
	checkNodes = func(nodes []*Node, path string) {
		for idx, n := range nodes {
			loc := fmt.Sprintf("%s[%d]", path, idx)
			if n == nil {
				res.addErr("node", "%s is null", loc)
				continue
			}
			if !validNodeTypes[n.Type] {
				res.addErr("node.type", "%s has invalid type %q (valid: start, end, step, choice, decision, fork)", loc, n.Type)
				continue
			}
			if !n.AutoID {
				if idSet[n.ID] {
					res.addErr("id.duplicate", "duplicate node id %q at %s", n.ID, loc)
				}
				idSet[n.ID] = true
			} else {
				idSet[n.ID] = true
			}

			if n.Note != nil {
				if n.Note.Side != "left" && n.Note.Side != "right" {
					res.addErr("note.side", "node %q has invalid note.side %q (must be 'left' or 'right')", n.ID, n.Note.Side)
				}
				if strings.TrimSpace(n.Note.Text) == "" {
					res.addErr("note.text", "node %q has empty note.text", n.ID)
				}
				for _, line := range measure.SplitLines(n.Note.Text) {
					if measure.FullWidthEquiv(line) > 26 {
						res.addWarn("text.length", "node %q note line %q is long (>26 CJK chars); consider adding '\\n'", n.ID, line)
					}
				}
			}

			switch n.Type {
			case "start":
				startCount++
			case "end":
				endCount++
			case "step":
				if strings.TrimSpace(n.Label) == "" {
					res.addErr("step.label", "step %q at %s requires a non-empty 'label'", n.ID, loc)
				} else {
					if measure.FullWidthEquiv(n.Label) > 22 {
						res.addWarn("text.length", "step %q label %q is long (>22 CJK chars); boxes will widen uniformly", n.ID, n.Label)
					}
					if strictUML && !looksActionOriented(n.Label) {
						res.addWarn("strict-uml", "step %q label %q does not appear to start with an action verb", n.ID, n.Label)
					}
				}
				if n.Sub != "" && measure.FullWidthEquiv(n.Sub) > 28 {
					res.addWarn("text.length", "step %q sub %q is long (>28 CJK chars)", n.ID, n.Sub)
				}
			case "decision":
				if strings.TrimSpace(n.Label) == "" {
					res.addErr("decision.label", "decision %q at %s requires a non-empty 'label'", n.ID, loc)
				}
				if strings.TrimSpace(n.Goto) == "" {
					res.addErr("decision.goto", "decision %q at %s requires a target 'goto' node id", n.ID, loc)
				}
				if n.Rail != "" && n.Rail != "left" && n.Rail != "right" {
					res.addErr("decision.rail", "decision %q has invalid rail %q (must be 'left' or 'right')", n.ID, n.Rail)
				}
				if n.RailStyle != "" && n.RailStyle != "solid" && n.RailStyle != "dashed" {
					res.addErr("decision.rail_style", "decision %q has invalid rail_style %q (must be 'solid' or 'dashed')", n.ID, n.RailStyle)
				}
				if strictUML {
					if !hasGuardBrackets(n.PassGuard) {
						res.addWarn("strict-uml", "decision %q pass_guard %q should be enclosed in [...]", n.ID, n.PassGuard)
					}
					if !hasGuardBrackets(n.BranchGuard) {
						res.addWarn("strict-uml", "decision %q branch_guard %q should be enclosed in [...]", n.ID, n.BranchGuard)
					}
				}
			case "choice":
				if len(n.Branches) < 2 {
					res.addErr("choice.branches", "choice %q at %s must have at least 2 branches (got %d)", n.ID, loc, len(n.Branches))
				}
				for bIdx, br := range n.Branches {
					if br == nil {
						res.addErr("choice.branches", "choice %q branch[%d] is null", n.ID, bIdx)
						continue
					}
					guard := strings.TrimSpace(br.Guard)
					if guard == "" {
						guard = strings.TrimSpace(br.Label)
					}
					if strictUML && (guard == "" || !hasGuardBrackets(guard)) {
						res.addWarn("strict-uml", "choice %q branch[%d] guard %q should be enclosed in [...]", n.ID, bIdx, guard)
					}
					checkNodes(br.Nodes, fmt.Sprintf("%s.branches[%d]", loc, bIdx))
				}
			case "fork":
				if len(n.Branches) < 2 {
					res.addErr("fork.branches", "fork %q at %s must have at least 2 branches (got %d)", n.ID, loc, len(n.Branches))
				}
				for bIdx, br := range n.Branches {
					if br == nil {
						res.addErr("fork.branches", "fork %q branch[%d] is null", n.ID, bIdx)
						continue
					}
					if len(br.Nodes) == 0 {
						res.addErr("fork.branches", "fork %q branch[%d] must contain at least one node", n.ID, bIdx)
					}
					checkNodes(br.Nodes, fmt.Sprintf("%s.branches[%d]", loc, bIdx))
				}
			}
		}
	}

	if len(d.Phases) > 0 {
		for i, p := range d.Phases {
			if p != nil {
				checkNodes(p.Nodes, fmt.Sprintf("phases[%d].nodes", i))
			}
		}
	} else {
		checkNodes(d.Nodes, "nodes")
	}

	if startCount == 0 {
		res.addErr("uml.start", "diagram must contain at least one 'start' node")
	}
	if endCount == 0 {
		res.addErr("uml.end", "diagram must contain at least one 'end' node")
	}

	// Second pass: validate goto & links references against all collected node IDs.
	d.WalkNodes(func(n *Node) {
		if n.Type == "decision" && n.Goto != "" {
			if !idSet[n.Goto] {
				res.addErr("decision.goto", "decision %q goto target %q does not match any node id", n.ID, n.Goto)
			}
		}
	})

	for i, lk := range d.Links {
		if lk == nil {
			res.addErr("links", "links[%d] is null", i)
			continue
		}
		if lk.From == "" {
			res.addErr("links.from", "links[%d] requires 'from' node id", i)
		} else if !idSet[lk.From] {
			res.addErr("links.from", "links[%d] 'from' target %q does not match any node id", i, lk.From)
		}
		if lk.To == "" {
			res.addErr("links.to", "links[%d] requires 'to' node id", i)
		} else if !idSet[lk.To] {
			res.addErr("links.to", "links[%d] 'to' target %q does not match any node id", i, lk.To)
		}
		if lk.Rail != "left" && lk.Rail != "right" {
			res.addErr("links.rail", "links[%d] has invalid rail %q (must be 'left' or 'right')", i, lk.Rail)
		}
		if lk.Style != "solid" && lk.Style != "dashed" {
			res.addErr("links.style", "links[%d] has invalid style %q (must be 'solid' or 'dashed')", i, lk.Style)
		}
	}

	return res
}

func hasGuardBrackets(s string) bool {
	t := strings.TrimSpace(s)
	return strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") && len(t) >= 2
}

var cjkVerbPrefixes = []string{
	"建立", "建構", "初始化", "挖掘", "重建", "執行", "判斷", "更新", "輸出", "輸入",
	"計算", "檢查", "檢驗", "驗證", "讀取", "寫入", "寫出", "寫回", "載入", "解析",
	"收集", "蒐集", "整理", "評估", "評分", "比對", "比較", "排序", "選擇", "選出",
	"分配", "分派", "指派", "合併", "匯出", "匯入", "匯集", "送出", "送往", "傳送",
	"轉發", "呼叫", "啟動", "停止", "中止", "終止", "回傳", "回報", "返回", "回到",
	"記錄", "紀錄", "篩選", "篩出", "過濾", "抽取", "抽出", "擷取", "取出", "列出",
	"接收", "加入", "轉換", "轉成", "轉為", "準備", "產生", "產出", "修正", "修補",
	"最佳化", "重組", "投票", "定價", "掃描", "遍歷", "走訪", "抽樣", "分析", "測試",
	"部署", "編譯", "渲染", "繪製", "繪出", "重繪", "通知", "喚醒", "等候", "等待",
	"確認", "完成", "套用", "套上", "設定", "重設", "調整", "排程", "排定", "彙整",
	"彙總", "整合", "審核", "發布", "發佈", "提交", "查詢", "請求", "回應", "進行",
	"開始", "結束", "進入", "繼續", "重複", "迭代", "處理", "儲存", "刪除", "移除",
	"清除", "清空", "新增", "修改", "覆寫", "覆蓋", "替換", "換成", "改成", "複製",
	"移動", "壓縮", "加密", "解密", "編碼", "解碼", "監控", "監聽", "偵測", "探測",
	"觀測", "量測", "診斷", "修復", "重試", "重跑", "重啟", "取消", "略過", "跳過",
	"忽略", "保留", "釋放", "鎖定", "切換", "同步", "訂閱", "推播", "列印", "顯示",
	"開啟", "關閉", "探索", "搜尋", "收斂", "蒸發", "回饋", "表態", "補列", "補齊",
	"補充", "招募", "輪盤", "標記", "標示", "標註", "註記", "切分", "切出", "拆解",
	"拆分", "映射", "配對", "校驗", "統計", "分類", "分群", "歸一化", "正規化", "重置",
	"備份", "還原", "註冊", "登入", "登出", "授權", "簽章", "封裝", "稽核", "展開",
	"派發", "封存", "檢核", "拼裝", "去重", "調價", "定位", "追蹤", "觸發", "累計",
	"累加", "遞增", "遞減", "縮放", "裁剪", "交給",
	"依", "以", "將", "從", "對", "先", "再", "並", "採", "取", "算", "寫", "讀", "跑", "畫", "建", "找", "填",
	"往", "看", "把", "猜", "讓", "用", "給", "令", "設", "加", "減", "乘", "除", "放", "拿", "送", "拉", "推", "換", "改", "清", "補", "切", "拆", "接", "轉", "留", "排", "查", "測", "判", "比", "數",
}

var enNonVerbStarters = map[string]bool{
	"the": true, "a": true, "an": true, "this": true, "that": true,
	"phase": true, "stage": true, "step": true, "module": true, "result": true, "status": true,
}

func looksActionOriented(label string) bool {
	s := strings.TrimSpace(label)
	if s == "" {
		return false
	}
	for _, p := range cjkVerbPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	// If it starts with an ASCII letter, check first word isn't an article/noun marker.
	r := rune(s[0])
	if unicode.IsLetter(r) && r < 128 {
		fields := strings.Fields(s)
		if len(fields) == 0 {
			return false
		}
		first := strings.ToLower(strings.Trim(fields[0], ".,:;!?()[]"))
		return first != "" && !enNonVerbStarters[first]
	}
	// If CJK and does not match known verb prefixes, warn when it looks like a pure noun phrase.
	return false
}
