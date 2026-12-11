package layout

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"actflow/internal/measure"
	"actflow/internal/model"
	"actflow/internal/theme"
)

// Point is a 2D SVG coordinate.
type Point struct {
	X, Y float64
}

// Rect is an axis-aligned bounding box.
type Rect struct {
	X, Y, W, H float64
}

// Right returns X + W.
func (r Rect) Right() float64 { return r.X + r.W }

// Bottom returns Y + H.
func (r Rect) Bottom() float64 { return r.Y + r.H }

// Intersects reports whether two rectangles overlap strictly (with margin eps).
func (r Rect) Intersects(o Rect, eps float64) bool {
	return r.X+eps < o.Right() && o.X+eps < r.Right() && r.Y+eps < o.Bottom() && o.Y+eps < r.Bottom()
}

// BBox is a named bounding box recorded for geometry verification & tests.
type BBox struct {
	Kind string // step | diamond | fork | join | start | end | note | phase_header | label
	ID   string
	Rect Rect
}

// PhaseRect describes a rendered horizontal swimband.
type PhaseRect struct {
	Index    int
	ID       string
	Title    string
	Subtitle string
	Color    string
	Fill     string
	X, Y     float64
	W, H     float64
	TitleX   float64
	TitleY   float64
	SubY     float64
	HeaderW  float64
	HeaderH  float64
	DividerY float64
}

// PlacedNode holds absolute geometry for one UML node.
type PlacedNode struct {
	Node        *model.Node
	ID          string
	Type        string
	PhaseIndex  int
	CX, CY      float64
	X, Y, W, H  float64
	Stroke      string
	Fill        string
	LabelLines  []string
	SubLines    []string
	IsOuterLeft bool
	IsOuterRight bool

	// Decision-specific resolved fields.
	RailSide string // "left" | "right"
	IsLoop   bool

	// Choice-specific.
	HasMerge        bool
	MergeDiamond    *DiamondShape
	ChoiceArmLeftX  float64
	ChoiceArmRightX float64

	// Fork-specific.
	ForkBar *Rect
	JoinBar *Rect

	// Incoming rail entry info (populated when targeted by rails).
	EntryY        float64
	EntryDiamond  *DiamondShape
	LeftIncoming  int
	RightIncoming int
	HasLinkIn     bool
}

// DiamondShape describes a UML decision or merge diamond.
type DiamondShape struct {
	CX, CY float64
	HalfW  float64
	HalfH  float64
	Stroke string
	Fill   string
}

// FlowEdge is a spine or branch control-flow line with an explicit arrowhead.
type FlowEdge struct {
	PathD     string
	ArrowHead [3]Point
	HasArrow  bool
	Stroke    string
	Width     float64
}

// RailEdge is a left/right orthogonal rounded rail for decision goto or cross-stage link.
type RailEdge struct {
	ID          string
	FromID      string
	ToID        string
	Side        string // "left" | "right"
	Slot        int
	RailX       float64
	FromX, FromY float64
	ToX, ToY    float64
	PathD       string
	ArrowHead   [3]Point
	Stroke      string
	Width       float64
	Dash        string
	Label       string
	LabelX      float64
	LabelY      float64
	LabelAnchor string
	IsLoop      bool
	IsLink      bool
}

// TextItem is an explicit single-line text label (guards, decision questions, fork pills).
type TextItem struct {
	Text       string
	X, Y       float64
	FontSize   float64
	Bold       bool
	Fill       string
	Anchor     string // "start" | "middle" | "end"
	Pill       *Rect  // optional background pill (used for fork branch labels)
	PillFill   string
	PillStroke string
	Kind       string
	OwnerID    string
}

// PlacedNote is a curved callout annotation.
type PlacedNote struct {
	NodeID     string
	Side       string
	DotX, DotY float64
	PathD      string
	Stroke     string
	Dash       string
	Lines      []string
	TextX      float64
	FirstLineY float64
	LineHeight float64
	Anchor     string
	Box        Rect
}

// LegendEntry describes one symbol in the bottom legend.
type LegendEntry struct {
	Kind  string // start_end | step | diamond | fork | loop | skip | link
	Label string
	Color string
	Dash  string
	X     float64
	Width float64
}

// LegendLayout holds the centered bottom legend bar.
type LegendLayout struct {
	Y       float64
	Entries []LegendEntry
}

// Scene is the fully positioned diagram ready for pure SVG emission.
type Scene struct {
	Width         float64
	Height        float64
	WidthMM       float64
	Title         string
	Theme         theme.Theme
	PhaseStyle    string // "band" | "dashed"
	Compact       bool
	StepW         float64
	StepH         float64
	Phases        []PhaseRect
	Nodes         []*PlacedNode
	NodeByID      map[string]*PlacedNode
	FlowEdges     []FlowEdge
	Rails         []RailEdge
	MergeDiamonds []DiamondShape
	Texts         []TextItem
	Notes         []PlacedNote
	Legend        *LegendLayout
	Boxes         []BBox
}

// Layout geometry constants tuned for balanced swimlane proportions.
const (
	minStepW        = 190.0
	stepHCompact    = 34.0
	stepHNoSub      = 44.0
	stepHWithSub    = 48.0
	stepLabelSize   = 11.0
	stepSubSize     = 9.0
	phaseTitleSize  = 12.0
	phaseSubSize    = 10.0
	decisionLblSize = 10.0
	guardFontSize   = 9.5
	noteFontSize    = 9.5
	railLabelSize   = 9.5
	legendFontSize  = 9.5

	startRadius     = 7.0
	endOuterRadius  = 9.0
	endInnerRadius  = 5.0
	decisionHalfW   = 14.0
	decisionHalfH   = 12.0
	mergeHalfW      = 11.0
	mergeHalfH      = 9.0
	forkBarH        = 5.0
	forkBarOverhang = 28.0

	normalGapY      = 18.0
	decisionGapY    = 28.0
	colGapX         = 30.0
	noteDotOffset   = 8.0
	noteArcSpan     = 52.0
	noteTextGap     = 6.0
	noteLineHeight  = 13.0
	railSlotGap     = 18.0
	railCornerR     = 8.0
)

type railIntent struct {
	id         string
	fromID     string
	toID       string
	side       string // "left" | "right"
	style      string
	color      string
	label      string
	isLink     bool
	isLoop     bool
	fromNode   *model.Node
	toNode     *model.Node
}

type subPlaced struct {
	nodes         []*PlacedNode
	edges         []FlowEdge
	merges        []DiamondShape
	texts         []TextItem
	leftExtent    float64
	rightExtent   float64
	height        float64
	terminates    bool
	topAttachY    float64 // Y where incoming arrow connects to first node
	bottomAttachY float64 // Y where outgoing arrow leaves last node
}

// Build computes the full non-overlapping layout for d under theme th.
func Build(d *model.Diagram, th theme.Theme) (*Scene, error) {
	if d == nil {
		return nil, fmt.Errorf("nil diagram")
	}

	lang := d.EffectiveLang()
	th.FontFamily = th.FontFamilyForLang(lang)
	if d.FontFamily != "" {
		if strings.EqualFold(d.FontFamily, "inherit") {
			th.FontFamily = ""
		} else {
			th.FontFamily = d.FontFamily
		}
	}
	phaseStyle := d.PhaseStyle
	if phaseStyle == "" {
		phaseStyle = "band"
	}

	sc := &Scene{
		WidthMM:    d.WidthMM,
		Title:      d.Title,
		Theme:      th,
		PhaseStyle: phaseStyle,
		Compact:    d.Compact,
		NodeByID:   make(map[string]*PlacedNode),
	}

	// Pass 1: uniform step sizing + node order index for backward/forward rail classification.
	orderIdx := make(map[string]int)
	nodeByID := make(map[string]*model.Node)
	seq := 0
	hasSub := false
	maxStepTextW := 0.0
	maxLabelLines := 1
	maxSubLines := 0

	d.WalkNodes(func(n *model.Node) {
		seq++
		orderIdx[n.ID] = seq
		nodeByID[n.ID] = n
		if n.Type == "step" {
			lLines := measure.SplitLines(n.Label)
			if len(lLines) > maxLabelLines {
				maxLabelLines = len(lLines)
			}
			if w := measure.MaxLineWidth(n.Label, stepLabelSize, true); w > maxStepTextW {
				maxStepTextW = w
			}
			if strings.TrimSpace(n.Sub) != "" {
				hasSub = true
				sLines := measure.SplitLines(n.Sub)
				if len(sLines) > maxSubLines {
					maxSubLines = len(sLines)
				}
				if w := measure.MaxLineWidth(n.Sub, stepSubSize, false); w > maxStepTextW {
					maxStepTextW = w
				}
			}
		}
	})

	if d.BoxWidth > 0 {
		sc.StepW = float64(d.BoxWidth)
	} else {
		needed := math.Ceil((maxStepTextW+34)/2.0) * 2.0
		if needed < minStepW {
			needed = minStepW
		}
		sc.StepW = needed
	}

	if hasSub {
		sc.StepH = stepHWithSub
		if maxLabelLines > 1 || maxSubLines > 1 {
			sc.StepH = math.Max(stepHWithSub, float64(maxLabelLines)*15.0+float64(maxSubLines)*13.0+18.0)
		}
	} else {
		if d.Compact && maxLabelLines == 1 {
			sc.StepH = stepHCompact
		} else {
			sc.StepH = stepHNoSub
			if maxLabelLines > 1 {
				sc.StepH = math.Max(stepHNoSub, float64(maxLabelLines)*15.0+20.0)
			}
		}
	}

	// Pass 2: gather rail intents & determine incoming rail counts per target node.
	var intents []railIntent
	targetLeftIn := make(map[string]int)
	targetRightIn := make(map[string]int)
	targetHasLink := make(map[string]bool)

	d.WalkNodes(func(n *model.Node) {
		if n.Type == "decision" && n.Goto != "" {
			isLoop := orderIdx[n.Goto] <= orderIdx[n.ID]
			side := n.Rail
			if side == "" {
				if isLoop {
					side = "left"
				} else {
					side = "right"
				}
			}
			intents = append(intents, railIntent{
				id:       "dec:" + n.ID,
				fromID:   n.ID,
				toID:     n.Goto,
				side:     side,
				style:    n.RailStyle,
				color:    n.RailColor,
				label:    n.RailLabel,
				isLink:   false,
				isLoop:   isLoop,
				fromNode: n,
				toNode:   nodeByID[n.Goto],
			})
			if side == "left" {
				targetLeftIn[n.Goto]++
			} else {
				targetRightIn[n.Goto]++
			}
		}
	})

	for idx, lk := range d.Links {
		if lk == nil {
			continue
		}
		isLoop := orderIdx[lk.To] <= orderIdx[lk.From]
		intents = append(intents, railIntent{
			id:       fmt.Sprintf("link:%d:%s->%s", idx, lk.From, lk.To),
			fromID:   lk.From,
			toID:     lk.To,
			side:     lk.Rail,
			style:    lk.Style,
			color:    lk.Color,
			label:    lk.Label,
			isLink:   true,
			isLoop:   isLoop,
			fromNode: nodeByID[lk.From],
			toNode:   nodeByID[lk.To],
		})
		if lk.Rail == "left" {
			targetLeftIn[lk.To]++
		} else {
			targetRightIn[lk.To]++
		}
		targetHasLink[lk.To] = true
	}

	// Helper: resolve stroke & fill for a node.
	nodeColors := func(n *model.Node) (stroke, fill string) {
		phaseStroke := th.SpineStroke
		if n.PhaseIndex >= 0 && n.PhaseIndex < len(d.Phases) {
			sw := th.PhaseSwatch(d.Phases[n.PhaseIndex].Color, n.PhaseIndex)
			phaseStroke = sw.Stroke
		}
		stroke = th.ResolveStroke(n.Color, phaseStroke)
		defaultFill := th.StepFill
		if n.Type == "decision" || n.Type == "choice" {
			defaultFill = th.DiamondFill
		}
		fill = th.ResolveFill(n.Fill, defaultFill)
		return stroke, fill
	}

	// Helper: compute extra vertical space needed above node n for incoming rails or labels.
	extraTopGap := func(n *model.Node, isFirstInSeq bool) float64 {
		gap := 0.0
		inL := targetLeftIn[n.ID]
		inR := targetRightIn[n.ID]
		hasIn := inL > 0 || inR > 0
		if hasIn && n.Type != "end" {
			if targetHasLink[n.ID] || (inL > 0 && inR > 0) {
				// Room for an entry merge diamond above target.
				gap = math.Max(gap, 34.0)
			} else {
				// Clean T-entry into spine above target.
				gap = math.Max(gap, 26.0)
			}
			maxSame := inL
			if inR > maxSame {
				maxSame = inR
			}
			if maxSame > 1 {
				gap += float64(maxSame-1) * 14.0
			}
		}
		if n.Type == "choice" && strings.TrimSpace(n.Label) != "" && len(n.Branches) >= 3 {
			gap = math.Max(gap, 28.0)
		}
		if n.Type == "fork" && strings.TrimSpace(n.Label) != "" {
			gap = math.Max(gap, 20.0)
		}
		if isFirstInSeq && gap == 0 {
			return 0
		}
		return gap
	}

	// Build local coordinate tree first; then translate to final (mainSpineCX, phaseY).
	// firstNodeMinTopY, when > 0, forces the first node's top to be at least firstNodeMinTopY
	// while keeping its incoming rail EntryY / EntryDiamond near the top of the sequence (above a phase header).
	var layoutSeq func(nodes []*model.Node, outerLeft, outerRight bool, firstNodeMinTopY float64) *subPlaced
	layoutSeq = func(nodes []*model.Node, outerLeft, outerRight bool, firstNodeMinTopY float64) *subPlaced {
		sp := &subPlaced{}
		if len(nodes) == 0 {
			return sp
		}

		curY := 0.0
		var prevBottomY float64
		var prevTerminates bool
		var prevWasDecision bool

		for idx, n := range nodes {
			if n == nil {
				continue
			}

			// Compute vertical spacing from previous sibling.
			if idx > 0 && !prevTerminates {
				baseGap := normalGapY
				if prevWasDecision {
					baseGap = decisionGapY
				}
				exGap := extraTopGap(n, false)
				gap := math.Max(baseGap, exGap+normalGapY*0.65)
				if prevWasDecision && exGap > 0 {
					gap = decisionGapY + exGap
				}
				curY = prevBottomY + gap
			} else if idx == 0 {
				exGap := extraTopGap(n, true)
				if exGap > 0 {
					curY = exGap
				}
				if firstNodeMinTopY > curY {
					curY = firstNodeMinTopY
				}
			}

			stroke, fill := nodeColors(n)
			inL := targetLeftIn[n.ID]
			inR := targetRightIn[n.ID]
			hasIn := (inL > 0 || inR > 0) && n.Type != "end"
			useEntryDiamond := hasIn && (targetHasLink[n.ID] || (inL > 0 && inR > 0))

			var nodeTopY, nodeBottomY float64
			var nodeTerminates bool
			var pn *PlacedNode

			switch n.Type {
			case "start":
				nodeTopY = curY
				cy := curY + startRadius
				nodeBottomY = curY + 2*startRadius
				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: cy,
					X: -startRadius, Y: curY, W: 2 * startRadius, H: 2 * startRadius,
					Stroke: th.StartEndFill, Fill: th.StartEndFill,
					IsOuterLeft: outerLeft, IsOuterRight: outerRight,
				}
				sp.leftExtent = math.Max(sp.leftExtent, startRadius)
				sp.rightExtent = math.Max(sp.rightExtent, startRadius)

			case "end":
				nodeTopY = curY
				cy := curY + endOuterRadius
				nodeBottomY = curY + 2*endOuterRadius
				nodeTerminates = true
				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: cy,
					X: -endOuterRadius, Y: curY, W: 2 * endOuterRadius, H: 2 * endOuterRadius,
					Stroke: th.StartEndFill, Fill: th.Background,
					IsOuterLeft: outerLeft, IsOuterRight: outerRight,
				}
				sp.leftExtent = math.Max(sp.leftExtent, endOuterRadius)
				sp.rightExtent = math.Max(sp.rightExtent, endOuterRadius)

			case "step":
				nodeTopY = curY
				cy := curY + sc.StepH/2.0
				nodeBottomY = curY + sc.StepH
				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: cy,
					X: -sc.StepW / 2.0, Y: curY, W: sc.StepW, H: sc.StepH,
					Stroke: stroke, Fill: fill,
					LabelLines:   measure.SplitLines(n.Label),
					SubLines:     measure.SplitLines(n.Sub),
					IsOuterLeft:  outerLeft,
					IsOuterRight: outerRight,
				}
				sp.leftExtent = math.Max(sp.leftExtent, sc.StepW/2.0)
				sp.rightExtent = math.Max(sp.rightExtent, sc.StepW/2.0)

			case "decision":
				nodeTopY = curY
				cy := curY + decisionHalfH
				nodeBottomY = curY + 2*decisionHalfH
				isLoop := orderIdx[n.Goto] <= orderIdx[n.ID]
				rSide := n.Rail
				if rSide == "" {
					if isLoop {
						rSide = "left"
					} else {
						rSide = "right"
					}
				}
				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: cy,
					X: -decisionHalfW, Y: curY, W: 2 * decisionHalfW, H: 2 * decisionHalfH,
					Stroke: stroke, Fill: fill,
					RailSide:     rSide,
					IsLoop:       isLoop,
					IsOuterLeft:  outerLeft,
					IsOuterRight: outerRight,
				}

				lblW := measure.TextWidth(n.Label, decisionLblSize, false)
				bGuardW := measure.TextWidth(n.BranchGuard, guardFontSize, false)
				pGuardW := measure.TextWidth(n.PassGuard, guardFontSize, false)

				if rSide == "left" {
					// Question on the right of diamond; branch_guard on left above exit line; pass_guard on right below diamond.
					sp.texts = append(sp.texts,
						TextItem{
							Text: n.Label, X: decisionHalfW + 8, Y: cy + 3.5,
							FontSize: decisionLblSize, Fill: th.TextMain, Anchor: "start",
							Kind: "label", OwnerID: n.ID,
						},
						TextItem{
							Text: n.BranchGuard, X: -decisionHalfW - 6, Y: cy - 6,
							FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "end",
							Kind: "guard", OwnerID: n.ID,
						},
						TextItem{
							Text: n.PassGuard, X: 7, Y: nodeBottomY + 13,
							FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "start",
							Kind: "guard", OwnerID: n.ID,
						},
					)
					sp.rightExtent = math.Max(sp.rightExtent, decisionHalfW+8+lblW+4)
					sp.rightExtent = math.Max(sp.rightExtent, 7+pGuardW+4)
					sp.leftExtent = math.Max(sp.leftExtent, decisionHalfW+6+bGuardW+4)
				} else {
					// Question on the left of diamond; branch_guard on right above exit line; pass_guard on left below diamond.
					sp.texts = append(sp.texts,
						TextItem{
							Text: n.Label, X: -decisionHalfW - 8, Y: cy + 3.5,
							FontSize: decisionLblSize, Fill: th.TextMain, Anchor: "end",
							Kind: "label", OwnerID: n.ID,
						},
						TextItem{
							Text: n.BranchGuard, X: decisionHalfW + 6, Y: cy - 6,
							FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "start",
							Kind: "guard", OwnerID: n.ID,
						},
						TextItem{
							Text: n.PassGuard, X: -7, Y: nodeBottomY + 13,
							FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "end",
							Kind: "guard", OwnerID: n.ID,
						},
					)
					sp.leftExtent = math.Max(sp.leftExtent, decisionHalfW+8+lblW+4)
					sp.leftExtent = math.Max(sp.leftExtent, 7+pGuardW+4)
					sp.rightExtent = math.Max(sp.rightExtent, decisionHalfW+6+bGuardW+4)
				}

			case "choice":
				nodeTopY = curY
				diamondCY := curY + decisionHalfH
				k := len(n.Branches)
				branchSubs := make([]*subPlaced, k)
				guards := make([]string, k)

				for bi, br := range n.Branches {
					g := strings.TrimSpace(br.Guard)
					if g == "" {
						g = strings.TrimSpace(br.Label)
					}
					guards[bi] = g
					bOuterL := outerLeft && bi == 0
					bOuterR := outerRight && bi == k-1
					branchSubs[bi] = layoutSeq(br.Nodes, bOuterL, bOuterR, 0)
					// Empty pass-through branch gets a minimum width so arms stay well-spaced.
					if len(br.Nodes) == 0 {
						branchSubs[bi].leftExtent = math.Max(branchSubs[bi].leftExtent, 44)
						branchSubs[bi].rightExtent = math.Max(branchSubs[bi].rightExtent, 44)
					}
					// Ensure each column accommodates its guard width nicely.
					gW := measure.TextWidth(g, guardFontSize, false)
					if gW/2.0+12 > branchSubs[bi].leftExtent {
						branchSubs[bi].leftExtent = gW/2.0 + 12
					}
					if gW/2.0+12 > branchSubs[bi].rightExtent {
						branchSubs[bi].rightExtent = gW/2.0 + 12
					}
				}

				// Compute horizontal column centers centered symmetrically around x = 0.
				colCX := computeBranchCenters(branchSubs, k, colGapX)
				// Ensure outer horizontal arms are long enough to hold their guard labels cleanly.
				if k >= 2 {
					leftG := measure.TextWidth(guards[0], guardFontSize, false)
					rightG := measure.TextWidth(guards[k-1], guardFontSize, false)
					minArmL := decisionHalfW + leftG + 20
					minArmR := decisionHalfW + rightG + 20
					if -colCX[0] < minArmL {
						shift := minArmL - (-colCX[0])
						for bi := 0; bi < k; bi++ {
							if colCX[bi] < 0 {
								colCX[bi] -= shift
							}
						}
					}
					if colCX[k-1] < minArmR {
						shift := minArmR - colCX[k-1]
						for bi := 0; bi < k; bi++ {
							if colCX[bi] > 0 {
								colCX[bi] += shift
							}
						}
					}
				}

				// Determine vertical drop from split diamond to first branch node.
				branchStartY := diamondCY + 34.0
				if strings.TrimSpace(n.Label) != "" {
					if k == 2 {
						// 2-branch choice: place question centered directly under split diamond!
						lblW := measure.TextWidth(n.Label, decisionLblSize, false)
						// Ensure enough gap between column drops so centered label doesn't hit branch vertical lines.
						minHalf := lblW/2.0 + 12
						if -colCX[0] < minHalf {
							colCX[0] = -minHalf
						}
						if colCX[1] < minHalf {
							colCX[1] = minHalf
						}
						sp.texts = append(sp.texts, TextItem{
							Text: n.Label, X: 0, Y: diamondCY + 24,
							FontSize: decisionLblSize, Fill: th.TextMain, Anchor: "middle",
							Kind: "label", OwnerID: n.ID,
						})
						branchStartY = diamondCY + 40.0
					} else {
						// 3+ branches: place question above-right of incoming vertical stem, well above horizontal arms.
						lblW := measure.TextWidth(n.Label, decisionLblSize, false)
						sp.texts = append(sp.texts, TextItem{
							Text: n.Label, X: 10, Y: diamondCY - 20,
							FontSize: decisionLblSize, Fill: th.TextMain, Anchor: "start",
							Kind: "label", OwnerID: n.ID,
						})
						sp.rightExtent = math.Max(sp.rightExtent, 10+lblW+4)
						branchStartY = diamondCY + 38.0
					}
				}

				maxBranchH := 0.0
				anyNonTerminating := false
				for bi, sub := range branchSubs {
					if sub.height > maxBranchH {
						maxBranchH = sub.height
					}
					if !sub.terminates {
						anyNonTerminating = true
					}
					if len(n.Branches[bi].Nodes) == 0 {
						maxBranchH = math.Max(maxBranchH, 28.0)
					}
				}

				hasMerge := n.ShouldMerge() && anyNonTerminating
				var mergeDiamond *DiamondShape
				if hasMerge {
					mergeCY := branchStartY + maxBranchH + 26.0
					mergeDiamond = &DiamondShape{
						CX: 0, CY: mergeCY,
						HalfW: mergeHalfW, HalfH: mergeHalfH,
						Stroke: stroke, Fill: th.DiamondFill,
					}
					sp.merges = append(sp.merges, *mergeDiamond)
					nodeBottomY = mergeCY + mergeHalfH
					nodeTerminates = false
				} else {
					nodeBottomY = branchStartY + maxBranchH
					nodeTerminates = !anyNonTerminating
				}

				// Translate each branch and wire split + merge edges.
				for bi, sub := range branchSubs {
					cx := colCX[bi]
					shiftSub(sub, cx, branchStartY)
					sp.nodes = append(sp.nodes, sub.nodes...)
					sp.edges = append(sp.edges, sub.edges...)
					sp.merges = append(sp.merges, sub.merges...)
					sp.texts = append(sp.texts, sub.texts...)

					sp.leftExtent = math.Max(sp.leftExtent, -cx+sub.leftExtent)
					sp.rightExtent = math.Max(sp.rightExtent, cx+sub.rightExtent)

					// Guard text placement.
					g := guards[bi]
					if g != "" {
						if math.Abs(cx) < 1.0 {
							// Middle straight-down branch.
							sp.texts = append(sp.texts, TextItem{
								Text: g, X: cx + 7, Y: diamondCY + 24,
								FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "start",
								Kind: "guard", OwnerID: n.ID,
							})
						} else if cx < 0 {
							midX := (-decisionHalfW + cx) / 2.0
							sp.texts = append(sp.texts, TextItem{
								Text: g, X: midX, Y: diamondCY - 6,
								FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "middle",
								Kind: "guard", OwnerID: n.ID,
							})
						} else {
							midX := (decisionHalfW + cx) / 2.0
							sp.texts = append(sp.texts, TextItem{
								Text: g, X: midX, Y: diamondCY - 6,
								FontSize: guardFontSize, Fill: th.TextGuard, Anchor: "middle",
								Kind: "guard", OwnerID: n.ID,
							})
						}
					}

					// Split edge from top diamond to branch top (or straight to merge if empty branch).
					if len(n.Branches[bi].Nodes) > 0 {
						targetY := branchStartY + sub.topAttachY
						sp.edges = append(sp.edges, buildSplitEdge(0, diamondCY, decisionHalfW, decisionHalfH, cx, targetY, th.SpineStroke))
						// Merge edge from branch bottom to bottom merge diamond.
						if hasMerge && !sub.terminates {
							fromY := branchStartY + sub.bottomAttachY
							sp.edges = append(sp.edges, buildMergeEdge(cx, fromY, 0, mergeDiamond.CY, mergeHalfW, mergeHalfH, th.SpineStroke))
						}
					} else if hasMerge {
						// Empty bypass branch goes cleanly from split diamond around column cx into merge diamond.
						sp.edges = append(sp.edges, buildBypassEdge(0, diamondCY, decisionHalfW, decisionHalfH, cx, mergeDiamond.CY, mergeHalfW, mergeHalfH, th.SpineStroke))
					}
				}

				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: diamondCY,
					X: -decisionHalfW, Y: curY, W: 2 * decisionHalfW, H: 2 * decisionHalfH,
					Stroke: stroke, Fill: fill,
					HasMerge:        hasMerge,
					MergeDiamond:    mergeDiamond,
					ChoiceArmLeftX:  colCX[0],
					ChoiceArmRightX: colCX[k-1],
					IsOuterLeft:     outerLeft,
					IsOuterRight:    outerRight,
				}

			case "fork":
				nodeTopY = curY
				forkBarY := curY
				k := len(n.Branches)
				branchSubs := make([]*subPlaced, k)
				hasAnyBranchLabel := false

				for bi, br := range n.Branches {
					if strings.TrimSpace(br.Label) != "" {
						hasAnyBranchLabel = true
					}
					bOuterL := outerLeft && bi == 0
					bOuterR := outerRight && bi == k-1
					branchSubs[bi] = layoutSeq(br.Nodes, bOuterL, bOuterR, 0)
					if lbl := strings.TrimSpace(br.Label); lbl != "" {
						lw := measure.TextWidth(lbl, guardFontSize, false) + 16
						if lw/2.0 > branchSubs[bi].leftExtent {
							branchSubs[bi].leftExtent = lw / 2.0
						}
						if lw/2.0 > branchSubs[bi].rightExtent {
							branchSubs[bi].rightExtent = lw / 2.0
						}
					}
				}

				colCX := computeBranchCenters(branchSubs, k, colGapX)
				barLeft := math.Min(colCX[0]-forkBarOverhang, -forkBarOverhang)
				barRight := math.Max(colCX[k-1]+forkBarOverhang, forkBarOverhang)

				if strings.TrimSpace(n.Label) != "" {
					lblW := measure.TextWidth(n.Label, decisionLblSize, true)
					sp.texts = append(sp.texts, TextItem{
						Text: n.Label, X: 10, Y: forkBarY - 7,
						FontSize: decisionLblSize, Bold: true, Fill: stroke, Anchor: "start",
						Kind: "label", OwnerID: n.ID,
					})
					sp.rightExtent = math.Max(sp.rightExtent, 10+lblW+4)
				}

				branchDrop := 24.0
				if hasAnyBranchLabel {
					branchDrop = 38.0
				}
				branchStartY := forkBarY + forkBarH + branchDrop

				maxBranchH := 0.0
				anyNonTerminating := false
				for _, sub := range branchSubs {
					if sub.height > maxBranchH {
						maxBranchH = sub.height
					}
					if !sub.terminates {
						anyNonTerminating = true
					}
				}

				joinBarY := branchStartY + maxBranchH + 22.0
				forkRect := &Rect{X: barLeft, Y: forkBarY, W: barRight - barLeft, H: forkBarH}
				joinRect := &Rect{X: barLeft, Y: joinBarY, W: barRight - barLeft, H: forkBarH}

				for bi, sub := range branchSubs {
					cx := colCX[bi]
					shiftSub(sub, cx, branchStartY)
					sp.nodes = append(sp.nodes, sub.nodes...)
					sp.edges = append(sp.edges, sub.edges...)
					sp.merges = append(sp.merges, sub.merges...)
					sp.texts = append(sp.texts, sub.texts...)

					sp.leftExtent = math.Max(sp.leftExtent, -cx+sub.leftExtent)
					sp.rightExtent = math.Max(sp.rightExtent, cx+sub.rightExtent)

					// Arrow down from top Fork bar into branch first node.
					targetY := branchStartY + sub.topAttachY
					sp.edges = append(sp.edges, buildVerticalArrow(cx, forkBarY+forkBarH, targetY, th.SpineStroke))

					// Optional branch label rendered as a crisp swimband-matched pill centered on the drop arrow.
					if lbl := strings.TrimSpace(n.Branches[bi].Label); lbl != "" {
						lw := measure.TextWidth(lbl, guardFontSize, false)
						pillW := lw + 12
						pillH := 16.0
						pillY := forkBarY + forkBarH + 7.0
						pillFill := th.Background
						if phaseStyle != "dashed" && n.PhaseIndex >= 0 && n.PhaseIndex < len(d.Phases) {
							pillFill = th.PhaseSwatch(d.Phases[n.PhaseIndex].Color, n.PhaseIndex).Fill
						}
						sp.texts = append(sp.texts, TextItem{
							Text: lbl, X: cx, Y: pillY + 11.5,
							FontSize: guardFontSize, Fill: th.TextNote, Anchor: "middle",
							Pill:     &Rect{X: cx - pillW/2.0, Y: pillY, W: pillW, H: pillH},
							PillFill: pillFill,
							Kind:     "branch_label", OwnerID: n.ID,
						})
					}

					// Arrow down from branch last node into bottom Join bar.
					if !sub.terminates {
						fromY := branchStartY + sub.bottomAttachY
						sp.edges = append(sp.edges, buildVerticalArrow(cx, fromY, joinBarY, th.SpineStroke))
					}
				}

				sp.leftExtent = math.Max(sp.leftExtent, -barLeft)
				sp.rightExtent = math.Max(sp.rightExtent, barRight)

				nodeBottomY = joinBarY + forkBarH
				nodeTerminates = !anyNonTerminating
				pn = &PlacedNode{
					Node: n, ID: n.ID, Type: n.Type, PhaseIndex: n.PhaseIndex,
					CX: 0, CY: forkBarY + forkBarH/2.0,
					X: barLeft, Y: forkBarY, W: barRight - barLeft, H: forkBarH,
					Stroke: stroke, Fill: th.ForkBarFill,
					ForkBar:      forkRect,
					JoinBar:      joinRect,
					IsOuterLeft:  outerLeft,
					IsOuterRight: outerRight,
				}
			}

			// Record incoming rail entry coordinates above this node (when targeted).
			pn.LeftIncoming = inL
			pn.RightIncoming = inR
			pn.HasLinkIn = targetHasLink[n.ID]

			if hasIn {
				if useEntryDiamond {
					dCY := nodeTopY - 21.0
					if idx == 0 && firstNodeMinTopY > 0 {
						// Anchor the entry merge diamond cleanly at the top of the phase (above the phase header),
						// while the wide fork/choice node sits safely below the phase header.
						dCY = 10.0
					}
					ed := &DiamondShape{
						CX: 0, CY: dCY,
						HalfW: mergeHalfW, HalfH: mergeHalfH,
						Stroke: stroke, Fill: th.DiamondFill,
					}
					pn.EntryDiamond = ed
					pn.EntryY = dCY
					sp.merges = append(sp.merges, *ed)
					// Connect entry merge diamond down into nodeTopY.
					sp.edges = append(sp.edges, buildVerticalArrow(0, dCY+mergeHalfH, nodeTopY, th.SpineStroke))
					if idx > 0 && !prevTerminates {
						sp.edges = append(sp.edges, buildVerticalArrow(0, prevBottomY, dCY-mergeHalfH, th.SpineStroke))
					}
				} else {
					pn.EntryY = nodeTopY - 16.0
					if idx == 0 && firstNodeMinTopY > 0 {
						// Keep left incoming T-entry above the phase header.
						pn.EntryY = 4.0
					}
					if idx > 0 && !prevTerminates {
						sp.edges = append(sp.edges, buildVerticalArrow(0, prevBottomY, nodeTopY, th.SpineStroke))
					}
				}
			} else if idx > 0 && !prevTerminates {
				sp.edges = append(sp.edges, buildVerticalArrow(0, prevBottomY, nodeTopY, th.SpineStroke))
			}

			sp.nodes = append(sp.nodes, pn)
			if idx == 0 {
				if useEntryDiamond && pn.EntryDiamond != nil {
					sp.topAttachY = pn.EntryDiamond.CY - mergeHalfH
				} else {
					sp.topAttachY = nodeTopY
				}
			}
			prevBottomY = nodeBottomY
			prevTerminates = nodeTerminates
			prevWasDecision = (n.Type == "decision")
		}

		sp.height = prevBottomY
		sp.bottomAttachY = prevBottomY
		sp.terminates = prevTerminates
		return sp
	}

	// Pass 3: layout top-level phases (or flat nodes).
	type phaseBlock struct {
		phase         *model.Phase
		index         int
		sub           *subPlaced
		topPad        float64
		bottomPad     float64
		headerW       float64
		headerH       float64
		titleOffsetY  float64
		firstHasInL   bool
		wideTop       bool
		firstLeftNote bool
	}

	var pBlocks []phaseBlock
	var flatSub *subPlaced

	if len(d.Phases) > 0 {
		for pi, p := range d.Phases {
			titleW := measure.TextWidth(p.Title, phaseTitleSize, true)
			subW := measure.TextWidth(p.Subtitle, phaseSubSize, false)
			headerW := math.Max(titleW, subW)
			headerH := 20.0
			if strings.TrimSpace(p.Subtitle) != "" {
				headerH = 36.0
			}

			topPad := 18.0
			titleOffsetY := 22.0
			firstHasInL := false
			wideTop := false
			firstLeftNote := false
			firstNodeMinTopY := 0.0

			if len(p.Nodes) > 0 && p.Nodes[0] != nil {
				first := p.Nodes[0]
				inL := targetLeftIn[first.ID]
				inR := targetRightIn[first.ID]
				hasIn := (inL > 0 || inR > 0) && first.Type != "end"
				useEntryDiamond := hasIn && (targetHasLink[first.ID] || (inL > 0 && inR > 0))

				if inL > 0 {
					firstHasInL = true
					topPad = 14.0
					if useEntryDiamond {
						// EntryDiamond sits at phaseTop + 14 + 10 = phaseTop + 24 (bottom = phaseTop + 33).
						// Place phase title cleanly below it at phaseTop + 48.
						titleOffsetY = 48.0
					} else {
						// Incoming T-entry sits at phaseTop + 18. Place phase title cleanly below it at phaseTop + 36.
						titleOffsetY = 36.0
					}
				}
				if first.Type == "choice" || first.Type == "fork" {
					wideTop = true
				}
				if first.Note != nil && first.Note.Side == "left" {
					firstLeftNote = true
				}

				if wideTop {
					// Ensure the wide fork/choice node (and any label above it) starts strictly BELOW the phase header.
					labelAbove := 0.0
					if first.Type == "fork" && strings.TrimSpace(first.Label) != "" {
						labelAbove = 22.0
					} else if first.Type == "choice" && strings.TrimSpace(first.Label) != "" && len(first.Branches) >= 3 {
						labelAbove = 28.0
					}
					headerBottomFromPhaseTop := titleOffsetY + headerH - phaseTitleSize + 8.0
					if firstHasInL {
						// Keep incoming EntryDiamond / EntryY near top of phase (above header),
						// and push the wide node itself strictly below the phase header.
						firstNodeMinTopY = (headerBottomFromPhaseTop - topPad) + 14.0 + labelAbove
					} else {
						// No left incoming rail: push entire sub-sequence below the phase header.
						neededTop := headerBottomFromPhaseTop + 10.0 + labelAbove
						if topPad < neededTop {
							topPad = neededTop
						}
					}
				} else if firstLeftNote {
					neededTop := titleOffsetY + headerH + 10.0
					if topPad < neededTop {
						topPad = neededTop
					}
				}
			}

			sub := layoutSeq(p.Nodes, true, true, firstNodeMinTopY)

			pb := phaseBlock{
				phase:         p,
				index:         pi,
				sub:           sub,
				topPad:        topPad,
				bottomPad:     18.0,
				headerW:       headerW,
				headerH:       headerH,
				titleOffsetY:  titleOffsetY,
				firstHasInL:   firstHasInL,
				wideTop:       wideTop,
				firstLeftNote: firstLeftNote,
			}

			// Ensure phase is at least tall enough to enclose header comfortably.
			minPhaseH := pb.titleOffsetY + pb.headerH + 14.0
			if pb.topPad+sub.height+pb.bottomPad < minPhaseH {
				pb.bottomPad = minPhaseH - pb.topPad - sub.height
			}

			pBlocks = append(pBlocks, pb)
		}
	} else {
		flatSub = layoutSeq(d.Nodes, true, true, 0)
	}

	// Pass 4: compute global horizontal extents across spine, notes, phase headers, and rail labels.
	mainLeftExtent := 0.0
	mainRightExtent := 0.0
	if len(pBlocks) > 0 {
		for _, pb := range pBlocks {
			mainLeftExtent = math.Max(mainLeftExtent, pb.sub.leftExtent)
			mainRightExtent = math.Max(mainRightExtent, pb.sub.rightExtent)
		}
	} else {
		mainLeftExtent = flatSub.leftExtent
		mainRightExtent = flatSub.rightExtent
	}

	// Track max header width for normal (non-wideTop) phases so their titles sit strictly left of the main spine boxes.
	maxNormalHeaderW := 0.0
	for i := range pBlocks {
		pb := &pBlocks[i]
		if !pb.wideTop && pb.headerW > maxNormalHeaderW {
			maxNormalHeaderW = pb.headerW
		}
	}

	// Place phases vertically (with 2px divider strip between phases) and collect all PlacedNodes at cx=0 first.
	curY := 4.0
	if len(pBlocks) == 0 {
		curY = 20.0
		shiftSub(flatSub, 0, curY)
		sc.Nodes = append(sc.Nodes, flatSub.nodes...)
		sc.FlowEdges = append(sc.FlowEdges, flatSub.edges...)
		sc.MergeDiamonds = append(sc.MergeDiamonds, flatSub.merges...)
		sc.Texts = append(sc.Texts, flatSub.texts...)
		curY += flatSub.height + 20.0
	} else {
		var prevPhaseLastBottom float64
		var prevPhaseTerminated bool
		for i := range pBlocks {
			pb := &pBlocks[i]
			phaseTop := curY
			contentTop := phaseTop + pb.topPad
			shiftSub(pb.sub, 0, contentTop)

			// Connect previous phase's last node down into this phase's first node.
			if i > 0 && !prevPhaseTerminated && len(pb.sub.nodes) > 0 {
				targetY := contentTop + pb.sub.topAttachY
				sc.FlowEdges = append(sc.FlowEdges, buildVerticalArrow(0, prevPhaseLastBottom, targetY, th.SpineStroke))
			}

			sc.Nodes = append(sc.Nodes, pb.sub.nodes...)
			sc.FlowEdges = append(sc.FlowEdges, pb.sub.edges...)
			sc.MergeDiamonds = append(sc.MergeDiamonds, pb.sub.merges...)
			sc.Texts = append(sc.Texts, pb.sub.texts...)

			phaseBottom := contentTop + pb.sub.height + pb.bottomPad
			sw := th.PhaseSwatch(pb.phase.Color, pb.index)
			sc.Phases = append(sc.Phases, PhaseRect{
				Index:    pb.index,
				ID:       pb.phase.ID,
				Title:    pb.phase.Title,
				Subtitle: pb.phase.Subtitle,
				Color:    sw.Stroke,
				Fill:     sw.Fill,
				Y:        phaseTop,
				H:        phaseBottom - phaseTop,
				TitleY:   phaseTop + pb.titleOffsetY,
				SubY:     phaseTop + pb.titleOffsetY + 15.0,
				HeaderW:  pb.headerW,
				HeaderH:  pb.headerH,
				DividerY: phaseBottom + 1.0,
			})

			prevPhaseLastBottom = contentTop + pb.sub.bottomAttachY
			prevPhaseTerminated = pb.sub.terminates
			curY = phaseBottom + 2.0
		}
	}

	contentBottomY := curY

	// Index placed nodes by ID (still in cx=0 local coordinates).
	for _, pn := range sc.Nodes {
		sc.NodeByID[pn.ID] = pn
	}

	// Pass 5: compute outer note horizontal extents (in cx=0 coordinates).
	maxLeftNoteReach := 0.0  // furthest negative X reached by any left note
	maxRightNoteReach := 0.0 // furthest positive X reached by any right note

	for _, pn := range sc.Nodes {
		if pn.Node.Note == nil {
			continue
		}
		noteW := measure.MaxLineWidth(pn.Node.Note.Text, noteFontSize, false)
		span := noteDotOffset + noteArcSpan + noteTextGap + noteW
		if pn.Node.Note.Side == "left" {
			reach := -(pn.noteAnchorLeftX() - span)
			if reach > maxLeftNoteReach {
				maxLeftNoteReach = reach
			}
		} else {
			reach := pn.noteAnchorRightX() + span
			if reach > maxRightNoteReach {
				maxRightNoteReach = reach
			}
		}
	}

	// Pass 6: allocate multi-rail slots (interval coloring) & compute rail label clearance.
	var leftIntents, rightIntents []railIntent
	for _, ri := range intents {
		if ri.side == "left" {
			leftIntents = append(leftIntents, ri)
		} else {
			rightIntents = append(rightIntents, ri)
		}
	}

	leftSlots := assignRailSlots(leftIntents, sc.NodeByID)
	rightSlots := assignRailSlots(rightIntents, sc.NodeByID)
	numLeftSlots := maxSlotCount(leftSlots)
	numRightSlots := maxSlotCount(rightSlots)

	// Measure how far left/right rails must sit to fit rail_label + branch_guard cleanly without overlapping.
	minLeftRailClearance := 0.0
	for _, ri := range leftIntents {
		fromPN := sc.NodeByID[ri.fromID]
		if fromPN == nil {
			continue
		}
		edgeLeft := fromPN.X
		lblW := measure.TextWidth(ri.label, railLabelSize, false)
		need := -edgeLeft + 24.0
		if lblW > 0 {
			need = math.Max(need, -edgeLeft+lblW+28.0)
		}
		if need > minLeftRailClearance {
			minLeftRailClearance = need
		}
	}
	minRightRailClearance := 0.0
	for _, ri := range rightIntents {
		fromPN := sc.NodeByID[ri.fromID]
		if fromPN == nil {
			continue
		}
		edgeRight := fromPN.X + fromPN.W
		lblW := measure.TextWidth(ri.label, railLabelSize, false)
		need := edgeRight + 24.0
		if lblW > 0 {
			need = math.Max(need, edgeRight+lblW+28.0)
		}
		if need > minRightRailClearance {
			minRightRailClearance = need
		}
	}

	// Pass 7: resolve absolute horizontal zones:
	// [Outer Left Rails] | [Phase Header / Left Notes] | [Main Spine / Branches] | [Right Notes] | [Outer Right Rails]
	leftRailZoneRight := 16.0
	if numLeftSlots > 0 {
		// Outermost left rail at x = 24; innermost at 24 + (numLeftSlots-1)*railSlotGap.
		leftRailZoneRight = 24.0 + float64(numLeftSlots-1)*railSlotGap + 14.0
	}

	phaseHeaderX := leftRailZoneRight + 4.0
	if numLeftSlots == 0 {
		phaseHeaderX = 20.0
	}

	// Determine mainSpineCX so that:
	// 1. All spine/branch geometry clears leftRailZoneRight + 14
	// 2. All left notes clear leftRailZoneRight + 10
	// 3. Single-column phase headers clear the main spine (and step left edge) by >= 18px
	// 4. All left rail labels fit cleanly between innermost left rail and source edge
	mainSpineCX := leftRailZoneRight + 14.0 + mainLeftExtent
	if maxLeftNoteReach > 0 {
		mainSpineCX = math.Max(mainSpineCX, leftRailZoneRight+10.0+maxLeftNoteReach)
	}
	if maxNormalHeaderW > 0 {
		// Single-column phase header sits to the left of main spine boxes (`mainSpineCX - stepW/2`).
		mainSpineCX = math.Max(mainSpineCX, phaseHeaderX+maxNormalHeaderW+18.0+sc.StepW/2.0)
	}
	// Also ensure NO phase header text ever touches the vertical main spine line itself.
	for _, ph := range sc.Phases {
		mainSpineCX = math.Max(mainSpineCX, phaseHeaderX+ph.HeaderW+18.0)
	}
	if numLeftSlots > 0 {
		innerLeftRailX := 24.0 + float64(numLeftSlots-1)*railSlotGap
		mainSpineCX = math.Max(mainSpineCX, innerLeftRailX+minLeftRailClearance)
	}
	mainSpineCX = math.Ceil(mainSpineCX)

	// Right side extent in absolute coordinates.
	rightContentMaxX := math.Max(mainSpineCX+mainRightExtent, mainSpineCX+maxRightNoteReach)
	rightRailInnerX := math.Max(rightContentMaxX+22.0, mainSpineCX+minRightRailClearance)
	rightRailInnerX = math.Ceil(rightRailInnerX)

	canvasW := rightContentMaxX + 28.0
	if numRightSlots > 0 {
		outerRightRailX := rightRailInnerX + float64(numRightSlots-1)*railSlotGap
		canvasW = math.Max(canvasW, outerRightRailX+24.0)
	}

	// Check legend width and center diagram horizontally if canvas expands for legend.
	legendLayout := buildLegend(sc, intents, d.ShowLegend(), lang, contentBottomY)
	if legendLayout != nil {
		totalLegW := legendTotalWidth(legendLayout)
		if totalLegW+40.0 > canvasW {
			extra := math.Ceil((totalLegW + 40.0 - canvasW) / 2.0)
			mainSpineCX += extra
			rightRailInnerX += extra
			canvasW += 2 * extra
		}
	}
	// Keep canvas width crisp and symmetric when there are no phases and no rails/notes.
	if len(d.Phases) == 0 && numLeftSlots == 0 && numRightSlots == 0 && maxLeftNoteReach == 0 && maxRightNoteReach == 0 {
		half := math.Max(mainLeftExtent, mainRightExtent) + 32.0
		if canvasW < 2*half {
			canvasW = 2 * half
		}
		mainSpineCX = math.Round(canvasW / 2.0)
	}
	canvasW = math.Ceil(canvasW/2.0) * 2.0

	// Apply global X translation (`mainSpineCX`) to all nodes, edges, merges, and texts.
	for _, pn := range sc.Nodes {
		shiftNode(pn, mainSpineCX, 0)
	}
	for i := range sc.FlowEdges {
		shiftFlowEdge(&sc.FlowEdges[i], mainSpineCX, 0)
	}
	for i := range sc.MergeDiamonds {
		sc.MergeDiamonds[i].CX += mainSpineCX
	}
	for i := range sc.Texts {
		sc.Texts[i].X += mainSpineCX
		if sc.Texts[i].Pill != nil {
			sc.Texts[i].Pill.X += mainSpineCX
		}
	}

	// Finalize phase swimband full width & title X.
	for i := range sc.Phases {
		sc.Phases[i].X = 4.0
		sc.Phases[i].W = canvasW - 8.0
		sc.Phases[i].TitleX = phaseHeaderX
	}

	// Pass 8: build final callout Notes (with vertical de-confliction against same-side outgoing rails).
	outgoingRailSide := make(map[string]map[string]bool)
	for _, ri := range intents {
		if outgoingRailSide[ri.fromID] == nil {
			outgoingRailSide[ri.fromID] = make(map[string]bool)
		}
		outgoingRailSide[ri.fromID][ri.side] = true
	}

	for _, pn := range sc.Nodes {
		if pn.Node.Note == nil {
			continue
		}
		note := pn.Node.Note
		lines := measure.SplitLines(note.Text)
		if len(lines) == 0 {
			continue
		}
		noteW := measure.MaxLineWidth(note.Text, noteFontSize, false)
		noteH := float64(len(lines)) * noteLineHeight
		dotY := pn.CY
		// If the same node ALSO has an outgoing rail on the same side, shift note anchor slightly up.
		if outgoingRailSide[pn.ID][note.Side] {
			dotY = pn.Y + 10.0
		}

		var dotX, ctrlX, endX, textX float64
		var anchor string
		if note.Side == "left" {
			dotX = pn.noteAnchorLeftX() - noteDotOffset
			ctrlX = dotX - noteArcSpan/2.0
			endX = dotX - noteArcSpan
			textX = endX - noteTextGap
			anchor = "end"
		} else {
			dotX = pn.noteAnchorRightX() + noteDotOffset
			ctrlX = dotX + noteArcSpan/2.0
			endX = dotX + noteArcSpan
			textX = endX + noteTextGap
			anchor = "start"
		}

		// Graceful quadratic Bezier sweep for callout annotations.
		ctrlY := dotY - 18.0
		endY := dotY - 6.0
		firstLineY := endY + 3.0
		// Clamp so note never climbs above node top when an incoming rail sits above the node.
		if pn.LeftIncoming > 0 || pn.RightIncoming > 0 {
			minFirstY := pn.Y + 10.0
			if firstLineY < minFirstY {
				delta := minFirstY - firstLineY
				firstLineY += delta
				endY += delta
				ctrlY += delta * 0.5
			}
		}

		var boxX float64
		if anchor == "end" {
			boxX = textX - noteW
		} else {
			boxX = textX
		}
		noteBox := Rect{
			X: boxX,
			Y: firstLineY - noteFontSize,
			W: noteW,
			H: noteH,
		}

		sc.Notes = append(sc.Notes, PlacedNote{
			NodeID:     pn.ID,
			Side:       note.Side,
			DotX:       dotX,
			DotY:       dotY,
			PathD:      fmt.Sprintf("M%s %s Q%s %s %s %s", fmtNum(dotX), fmtNum(dotY), fmtNum(ctrlX), fmtNum(ctrlY), fmtNum(endX), fmtNum(endY)),
			Stroke:     pn.Stroke,
			Dash:       th.NoteDash,
			Lines:      lines,
			TextX:      textX,
			FirstLineY: firstLineY,
			LineHeight: noteLineHeight,
			Anchor:     anchor,
			Box:        noteBox,
		})
	}

	// Pass 9: route all Left & Right Rails with explicit rounded orthogonal Q-corners & arrowheads.
	targetLeftSeen := make(map[string]int)
	targetRightSeen := make(map[string]int)

	routeGroup := func(list []railIntent, slots map[string]int, side string) {
		for _, ri := range list {
			fromPN := sc.NodeByID[ri.fromID]
			toPN := sc.NodeByID[ri.toID]
			if fromPN == nil || toPN == nil {
				continue
			}

			slot := slots[ri.id]
			var railX float64
			if side == "left" {
				// Slot 0 is innermost; higher slots step outward to the left.
				innerX := 24.0 + float64(numLeftSlots-1)*railSlotGap
				railX = innerX - float64(slot)*railSlotGap
			} else {
				railX = rightRailInnerX + float64(slot)*railSlotGap
			}

			var fromX, fromY float64
			fromY = fromPN.CY
			if side == "left" {
				fromX = fromPN.X
			} else {
				fromX = fromPN.X + fromPN.W
			}
			// If source is a step with a note on the same side, offset link exit slightly downward.
			if ri.isLink && fromPN.Node.Note != nil && fromPN.Node.Note.Side == side {
				fromY = fromPN.Y + fromPN.H - 10.0
			}

			var toX, toY float64
			if toPN.Type == "end" {
				toY = toPN.CY
				if side == "left" {
					toX = toPN.CX - endOuterRadius
				} else {
					toX = toPN.CX + endOuterRadius
				}
			} else if toPN.EntryDiamond != nil {
				toY = toPN.EntryDiamond.CY
				if side == "left" {
					toX = toPN.EntryDiamond.CX - toPN.EntryDiamond.HalfW
				} else {
					toX = toPN.EntryDiamond.CX + toPN.EntryDiamond.HalfW
				}
			} else {
				var seenIdx int
				if side == "left" {
					seenIdx = targetLeftSeen[ri.toID]
					targetLeftSeen[ri.toID]++
				} else {
					seenIdx = targetRightSeen[ri.toID]
					targetRightSeen[ri.toID]++
				}
				toY = toPN.EntryY - float64(seenIdx)*12.0
				toX = toPN.CX
			}

			defaultCol := th.DefaultSkipCol
			if ri.isLink {
				defaultCol = th.DefaultLinkCol
			} else if ri.isLoop {
				defaultCol = th.DefaultLoopCol
			}
			stroke := th.ResolveStroke(ri.color, defaultCol)
			dash := th.ResolveRailDash(ri.style, ri.isLink, ri.isLoop)
			strokeW := 1.6
			if ri.isLink {
				strokeW = 1.4
			} else if ri.isLoop {
				strokeW = 1.8
			}

			pathD, arrow := buildRailPath(fromX, fromY, railX, toX, toY, side)

			// Rail label placement:
			// - For links (no branch_guard): centered above horizontal exit line.
			// - For decisions (which have branch_guard above exit line): placed below horizontal exit line
			//   with full clearance from both the diamond and the vertical rail.
			var lblX, lblY float64
			var lblAnchor string
			if strings.TrimSpace(ri.label) != "" {
				if ri.isLink {
					lblX = (fromX + railX) / 2.0
					lblY = fromY - 7.0
					lblAnchor = "middle"
				} else {
					lblY = fromY + 13.0
					if side == "left" {
						lblX = (fromX - 4.0 + railX + railCornerR) / 2.0
						lblAnchor = "middle"
					} else {
						lblX = (fromX + 4.0 + railX - railCornerR) / 2.0
						lblAnchor = "middle"
					}
				}
			}

			sc.Rails = append(sc.Rails, RailEdge{
				ID:          ri.id,
				FromID:      ri.fromID,
				ToID:        ri.toID,
				Side:        side,
				Slot:        slot,
				RailX:       railX,
				FromX:       fromX,
				FromY:       fromY,
				ToX:         toX,
				ToY:         toY,
				PathD:       pathD,
				ArrowHead:   arrow,
				Stroke:      stroke,
				Width:       strokeW,
				Dash:        dash,
				Label:       strings.TrimSpace(ri.label),
				LabelX:      lblX,
				LabelY:      lblY,
				LabelAnchor: lblAnchor,
				IsLoop:      ri.isLoop,
				IsLink:      ri.isLink,
			})
		}
	}

	routeGroup(leftIntents, leftSlots, "left")
	routeGroup(rightIntents, rightSlots, "right")

	// Finalize canvas dimensions & centered legend coordinates.
	canvasH := contentBottomY + 8.0
	if legendLayout != nil {
		legendLayout.Y = contentBottomY + 18.0
		centerLegend(legendLayout, canvasW)
		sc.Legend = legendLayout
		canvasH = contentBottomY + 34.0
	}
	sc.Width = canvasW
	sc.Height = math.Ceil(canvasH/2.0) * 2.0

	// Record bounding boxes for automated geometric overlap verification.
	recordBoxes(sc)

	return sc, nil
}

func computeBranchCenters(subs []*subPlaced, k int, gap float64) []float64 {
	// Place columns left to right starting at x = 0, then center around midpoint of first and last center.
	centers := make([]float64, k)
	curX := 0.0
	for i := 0; i < k; i++ {
		if i == 0 {
			centers[i] = subs[i].leftExtent
			curX = centers[i] + subs[i].rightExtent
		} else {
			centers[i] = curX + gap + subs[i].leftExtent
			curX = centers[i] + subs[i].rightExtent
		}
	}
	mid := (centers[0] + centers[k-1]) / 2.0
	if k%2 == 1 {
		// For odd branch count (e.g. 3-way choice/fork), align middle column strictly with main spine x = 0!
		mid = centers[k/2]
	}
	for i := range centers {
		centers[i] -= mid
	}
	return centers
}

func shiftSub(sp *subPlaced, dx, dy float64) {
	for _, n := range sp.nodes {
		shiftNode(n, dx, dy)
	}
	for i := range sp.edges {
		shiftFlowEdge(&sp.edges[i], dx, dy)
	}
	for i := range sp.merges {
		sp.merges[i].CX += dx
		sp.merges[i].CY += dy
	}
	for i := range sp.texts {
		sp.texts[i].X += dx
		sp.texts[i].Y += dy
		if sp.texts[i].Pill != nil {
			sp.texts[i].Pill.X += dx
			sp.texts[i].Pill.Y += dy
		}
	}
}

func (n *PlacedNode) noteAnchorLeftX() float64 {
	if n.Type == "choice" && n.ChoiceArmLeftX < n.X {
		return n.ChoiceArmLeftX
	}
	return n.X
}

func (n *PlacedNode) noteAnchorRightX() float64 {
	if n.Type == "choice" && n.ChoiceArmRightX > n.X+n.W {
		return n.ChoiceArmRightX
	}
	return n.X + n.W
}

func shiftNode(n *PlacedNode, dx, dy float64) {
	n.CX += dx
	n.CY += dy
	n.X += dx
	n.Y += dy
	n.EntryY += dy
	if n.Type == "choice" {
		n.ChoiceArmLeftX += dx
		n.ChoiceArmRightX += dx
	}
	if n.MergeDiamond != nil {
		n.MergeDiamond.CX += dx
		n.MergeDiamond.CY += dy
	}
	if n.EntryDiamond != nil {
		n.EntryDiamond.CX += dx
		n.EntryDiamond.CY += dy
	}
	if n.ForkBar != nil {
		n.ForkBar.X += dx
		n.ForkBar.Y += dy
	}
	if n.JoinBar != nil {
		n.JoinBar.X += dx
		n.JoinBar.Y += dy
	}
}

func shiftFlowEdge(e *FlowEdge, dx, dy float64) {
	e.PathD = translatePathD(e.PathD, dx, dy)
	for i := 0; i < 3; i++ {
		e.ArrowHead[i].X += dx
		e.ArrowHead[i].Y += dy
	}
}

// translatePathD translates a simple SVG path made of M, H, V, L, Q commands.
func translatePathD(d string, dx, dy float64) string {
	if dx == 0 && dy == 0 {
		return d
	}
	tokens := strings.Fields(d)
	var out []string
	i := 0
	for i < len(tokens) {
		tok := tokens[i]
		cmd := tok[0]
		rest := tok[1:]
		switch cmd {
		case 'M', 'L':
			var x, y float64
			fmt.Sscanf(rest, "%f", &x)
			if i+1 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%f", &y)
				i++
			}
			out = append(out, fmt.Sprintf("%c%s %s", cmd, fmtNum(x+dx), fmtNum(y+dy)))
		case 'H':
			var x float64
			fmt.Sscanf(rest, "%f", &x)
			out = append(out, fmt.Sprintf("H%s", fmtNum(x+dx)))
		case 'V':
			var y float64
			fmt.Sscanf(rest, "%f", &y)
			out = append(out, fmt.Sprintf("V%s", fmtNum(y+dy)))
		case 'Q':
			var x1, y1, x2, y2 float64
			fmt.Sscanf(rest, "%f", &x1)
			if i+3 < len(tokens) {
				fmt.Sscanf(tokens[i+1], "%f", &y1)
				fmt.Sscanf(tokens[i+2], "%f", &x2)
				fmt.Sscanf(tokens[i+3], "%f", &y2)
				i += 3
			}
			out = append(out, fmt.Sprintf("Q%s %s %s %s", fmtNum(x1+dx), fmtNum(y1+dy), fmtNum(x2+dx), fmtNum(y2+dy)))
		default:
			out = append(out, tok)
		}
		i++
	}
	return strings.Join(out, " ")
}

func buildVerticalArrow(x, y1, y2 float64, stroke string) FlowEdge {
	tipY := y2
	shaftEnd := y2 - 6.0
	if shaftEnd < y1 {
		shaftEnd = y1
	}
	return FlowEdge{
		PathD: fmt.Sprintf("M%s %s V%s", fmtNum(x), fmtNum(y1), fmtNum(shaftEnd)),
		ArrowHead: [3]Point{
			{X: x, Y: tipY},
			{X: x - 3.5, Y: tipY - 7.0},
			{X: x + 3.5, Y: tipY - 7.0},
		},
		HasArrow: true,
		Stroke:   stroke,
		Width:    1.2,
	}
}

func buildSplitEdge(dx, dy, halfW, halfH, targetX, targetY float64, stroke string) FlowEdge {
	if math.Abs(targetX-dx) < 1.0 {
		return buildVerticalArrow(dx, dy+halfH, targetY, stroke)
	}
	r := math.Min(railCornerR, math.Abs(targetX-dx)/2.0)
	r = math.Min(r, math.Max(2.0, (targetY-dy-8.0)/2.0))
	shaftEnd := targetY - 6.0
	var startX, preCornerX float64
	if targetX < dx {
		startX = dx - halfW
		preCornerX = targetX + r
	} else {
		startX = dx + halfW
		preCornerX = targetX - r
	}
	pathD := fmt.Sprintf("M%s %s H%s Q%s %s %s %s V%s",
		fmtNum(startX), fmtNum(dy),
		fmtNum(preCornerX),
		fmtNum(targetX), fmtNum(dy),
		fmtNum(targetX), fmtNum(dy+r),
		fmtNum(shaftEnd),
	)
	return FlowEdge{
		PathD: pathD,
		ArrowHead: [3]Point{
			{X: targetX, Y: targetY},
			{X: targetX - 3.5, Y: targetY - 7.0},
			{X: targetX + 3.5, Y: targetY - 7.0},
		},
		HasArrow: true,
		Stroke:   stroke,
		Width:    1.2,
	}
}

func buildMergeEdge(fromX, fromY, mx, my, halfW, halfH float64, stroke string) FlowEdge {
	if math.Abs(fromX-mx) < 1.0 {
		return buildVerticalArrow(mx, fromY, my-halfH, stroke)
	}
	r := math.Min(railCornerR, math.Abs(fromX-mx)/2.0)
	r = math.Min(r, math.Max(2.0, (my-fromY)/2.0))
	var tipX, shaftEndX, postCornerX float64
	var arrow [3]Point
	if fromX < mx {
		tipX = mx - halfW
		shaftEndX = tipX - 6.0
		postCornerX = fromX + r
		arrow = [3]Point{
			{X: tipX, Y: my},
			{X: tipX - 7.0, Y: my - 3.5},
			{X: tipX - 7.0, Y: my + 3.5},
		}
	} else {
		tipX = mx + halfW
		shaftEndX = tipX + 6.0
		postCornerX = fromX - r
		arrow = [3]Point{
			{X: tipX, Y: my},
			{X: tipX + 7.0, Y: my - 3.5},
			{X: tipX + 7.0, Y: my + 3.5},
		}
	}
	pathD := fmt.Sprintf("M%s %s V%s Q%s %s %s %s H%s",
		fmtNum(fromX), fmtNum(fromY),
		fmtNum(my-r),
		fmtNum(fromX), fmtNum(my),
		fmtNum(postCornerX), fmtNum(my),
		fmtNum(shaftEndX),
	)
	return FlowEdge{
		PathD:     pathD,
		ArrowHead: arrow,
		HasArrow:  true,
		Stroke:    stroke,
		Width:     1.2,
	}
}

func buildBypassEdge(dx, dy, dHalfW, dHalfH, colX, my, mHalfW, mHalfH float64, stroke string) FlowEdge {
	r := math.Min(railCornerR, math.Abs(colX-dx)/2.0)
	var startX, preCornerX, postCornerX, tipX, shaftEndX float64
	var arrow [3]Point
	if colX < dx {
		startX = dx - dHalfW
		preCornerX = colX + r
		postCornerX = colX + r
		tipX = dx - mHalfW
		shaftEndX = tipX - 6.0
		arrow = [3]Point{
			{X: tipX, Y: my},
			{X: tipX - 7.0, Y: my - 3.5},
			{X: tipX - 7.0, Y: my + 3.5},
		}
	} else {
		startX = dx + dHalfW
		preCornerX = colX - r
		postCornerX = colX - r
		tipX = dx + mHalfW
		shaftEndX = tipX + 6.0
		arrow = [3]Point{
			{X: tipX, Y: my},
			{X: tipX + 7.0, Y: my - 3.5},
			{X: tipX + 7.0, Y: my + 3.5},
		}
	}
	pathD := fmt.Sprintf("M%s %s H%s Q%s %s %s %s V%s Q%s %s %s %s H%s",
		fmtNum(startX), fmtNum(dy),
		fmtNum(preCornerX),
		fmtNum(colX), fmtNum(dy),
		fmtNum(colX), fmtNum(dy+r),
		fmtNum(my-r),
		fmtNum(colX), fmtNum(my),
		fmtNum(postCornerX), fmtNum(my),
		fmtNum(shaftEndX),
	)
	return FlowEdge{
		PathD:     pathD,
		ArrowHead: arrow,
		HasArrow:  true,
		Stroke:    stroke,
		Width:     1.2,
	}
}

func buildRailPath(fromX, fromY, railX, toX, toY float64, side string) (string, [3]Point) {
	r := railCornerR
	dy := toY - fromY
	if math.Abs(dy) < 2*r {
		r = math.Max(1.0, math.Abs(dy)/2.0)
	}
	vDir := 1.0
	if dy < 0 {
		vDir = -1.0
	}

	var pre1X, post2X, shaftEndX float64
	var arrow [3]Point

	if side == "left" {
		pre1X = railX + r
		post2X = railX + r
		shaftEndX = toX - 6.5
		arrow = [3]Point{
			{X: toX, Y: toY},
			{X: toX - 7.5, Y: toY - 3.8},
			{X: toX - 7.5, Y: toY + 3.8},
		}
	} else {
		pre1X = railX - r
		post2X = railX - r
		shaftEndX = toX + 6.5
		arrow = [3]Point{
			{X: toX, Y: toY},
			{X: toX + 7.5, Y: toY - 3.8},
			{X: toX + 7.5, Y: toY + 3.8},
		}
	}

	pathD := fmt.Sprintf("M%s %s H%s Q%s %s %s %s V%s Q%s %s %s %s H%s",
		fmtNum(fromX), fmtNum(fromY),
		fmtNum(pre1X),
		fmtNum(railX), fmtNum(fromY),
		fmtNum(railX), fmtNum(fromY+vDir*r),
		fmtNum(toY-vDir*r),
		fmtNum(railX), fmtNum(toY),
		fmtNum(post2X), fmtNum(toY),
		fmtNum(shaftEndX),
	)
	return pathD, arrow
}

// assignRailSlots performs interval coloring so overlapping rails on the same side
// get strictly distinct slots (shorter spans closer to the diagram, longer spans outside).
func assignRailSlots(intents []railIntent, nodeByID map[string]*PlacedNode) map[string]int {
	type interval struct {
		id         string
		yMin, yMax float64
		span       float64
	}
	var ivs []interval
	for _, ri := range intents {
		fromPN := nodeByID[ri.fromID]
		toPN := nodeByID[ri.toID]
		if fromPN == nil || toPN == nil {
			continue
		}
		y1 := fromPN.CY
		y2 := toPN.EntryY
		if toPN.Type == "end" {
			y2 = toPN.CY
		}
		if y1 > y2 {
			y1, y2 = y2, y1
		}
		ivs = append(ivs, interval{
			id:   ri.id,
			yMin: y1 - 12.0,
			yMax: y2 + 12.0,
			span: y2 - y1,
		})
	}
	// Shorter spans first so they take inner slot 0 and longer rails wrap outside them cleanly.
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].span != ivs[j].span {
			return ivs[i].span < ivs[j].span
		}
		return ivs[i].id < ivs[j].id
	})

	var slotIntervals [][]interval
	result := make(map[string]int)
	for _, iv := range ivs {
		placed := false
		for sIdx, existing := range slotIntervals {
			conflict := false
			for _, ex := range existing {
				if iv.yMin <= ex.yMax && ex.yMin <= iv.yMax {
					conflict = true
					break
				}
			}
			if !conflict {
				slotIntervals[sIdx] = append(slotIntervals[sIdx], iv)
				result[iv.id] = sIdx
				placed = true
				break
			}
		}
		if !placed {
			result[iv.id] = len(slotIntervals)
			slotIntervals = append(slotIntervals, []interval{iv})
		}
	}
	return result
}

func maxSlotCount(slots map[string]int) int {
	if len(slots) == 0 {
		return 0
	}
	m := 0
	for _, s := range slots {
		if s+1 > m {
			m = s + 1
		}
	}
	return m
}

func buildLegend(sc *Scene, intents []railIntent, show bool, lang string, bottomY float64) *LegendLayout {
	if !show {
		return nil
	}
	var hasStartEnd, hasStep, hasDiamond, hasFork, hasLoop, hasSkip, hasLink bool
	var loopColor, skipColor, linkColor string
	var loopDash, skipDash, linkDash string

	for _, pn := range sc.Nodes {
		switch pn.Type {
		case "start", "end":
			hasStartEnd = true
		case "step":
			hasStep = true
		case "decision", "choice":
			hasDiamond = true
		case "fork":
			hasFork = true
		}
	}
	if len(sc.MergeDiamonds) > 0 {
		hasDiamond = true
	}
	for _, ri := range intents {
		if ri.isLink {
			hasLink = true
			if linkColor == "" {
				linkColor = sc.Theme.ResolveStroke(ri.color, sc.Theme.DefaultLinkCol)
				linkDash = sc.Theme.ResolveRailDash(ri.style, true, ri.isLoop)
			}
		} else if ri.isLoop {
			hasLoop = true
			if loopColor == "" {
				loopColor = sc.Theme.ResolveStroke(ri.color, sc.Theme.DefaultLoopCol)
				loopDash = sc.Theme.ResolveRailDash(ri.style, false, true)
			}
		} else {
			hasSkip = true
			if skipColor == "" {
				skipColor = sc.Theme.ResolveStroke(ri.color, sc.Theme.DefaultSkipCol)
				skipDash = sc.Theme.ResolveRailDash(ri.style, false, false)
			}
		}
	}

	var entries []LegendEntry
	add := func(kind, label, color, dash string, iconW float64) {
		w := iconW + 6.0 + measure.TextWidth(label, legendFontSize, false)
		entries = append(entries, LegendEntry{
			Kind:  kind,
			Label: label,
			Color: color,
			Dash:  dash,
			Width: w,
		})
	}

	labels := map[string]string{
		"start_end": "初始／終止",
		"step":      "活動節點",
		"diamond":   "決策／匯合",
		"fork":      "平行分叉／匯合",
		"loop":      "主迴圈折返",
		"skip":      "條件跳轉",
		"link":      "跨階段連線",
	}
	if lang == "en" {
		labels = map[string]string{
			"start_end": "Start / End",
			"step":      "Activity",
			"diamond":   "Decision / Merge",
			"fork":      "Fork / Join",
			"loop":      "Loop",
			"skip":      "Conditional Jump",
			"link":      "Cross-Phase Link",
		}
	}

	if hasStartEnd {
		add("start_end", labels["start_end"], sc.Theme.StartEndFill, "", 30)
	}
	if hasStep {
		add("step", labels["step"], sc.Theme.SpineStroke, "", 24)
	}
	if hasDiamond {
		add("diamond", labels["diamond"], sc.Theme.SpineStroke, "", 18)
	}
	if hasFork {
		add("fork", labels["fork"], sc.Theme.ForkBarFill, "", 24)
	}
	if hasLoop {
		add("loop", labels["loop"], loopColor, loopDash, 28)
	}
	if hasSkip {
		add("skip", labels["skip"], skipColor, skipDash, 28)
	}
	if hasLink {
		add("link", labels["link"], linkColor, linkDash, 28)
	}

	if len(entries) == 0 {
		return nil
	}
	return &LegendLayout{Y: bottomY + 18.0, Entries: entries}
}

func legendTotalWidth(lg *LegendLayout) float64 {
	if lg == nil || len(lg.Entries) == 0 {
		return 0
	}
	gap := 20.0
	total := 0.0
	for i, e := range lg.Entries {
		total += e.Width
		if i > 0 {
			total += gap
		}
	}
	return total
}

func centerLegend(lg *LegendLayout, canvasW float64) {
	total := legendTotalWidth(lg)
	x := (canvasW - total) / 2.0
	if x < 14.0 {
		x = 14.0
	}
	gap := 20.0
	for i := range lg.Entries {
		lg.Entries[i].X = x
		x += lg.Entries[i].Width + gap
	}
}

func recordBoxes(sc *Scene) {
	for _, ph := range sc.Phases {
		sc.Boxes = append(sc.Boxes, BBox{
			Kind: "phase_header",
			ID:   ph.ID,
			Rect: Rect{
				X: ph.TitleX,
				Y: ph.TitleY - phaseTitleSize,
				W: ph.HeaderW,
				H: ph.HeaderH,
			},
		})
	}
	for _, pn := range sc.Nodes {
		switch pn.Type {
		case "step":
			sc.Boxes = append(sc.Boxes, BBox{
				Kind: "step", ID: pn.ID,
				Rect: Rect{X: pn.X, Y: pn.Y, W: pn.W, H: pn.H},
			})
		case "decision", "choice":
			sc.Boxes = append(sc.Boxes, BBox{
				Kind: "diamond", ID: pn.ID,
				Rect: Rect{X: pn.X, Y: pn.Y, W: pn.W, H: pn.H},
			})
		case "fork":
			if pn.ForkBar != nil {
				sc.Boxes = append(sc.Boxes, BBox{Kind: "fork", ID: pn.ID + ":fork", Rect: *pn.ForkBar})
			}
			if pn.JoinBar != nil {
				sc.Boxes = append(sc.Boxes, BBox{Kind: "join", ID: pn.ID + ":join", Rect: *pn.JoinBar})
			}
		case "start", "end":
			sc.Boxes = append(sc.Boxes, BBox{
				Kind: pn.Type, ID: pn.ID,
				Rect: Rect{X: pn.X, Y: pn.Y, W: pn.W, H: pn.H},
			})
		}
	}
	for _, nt := range sc.Notes {
		sc.Boxes = append(sc.Boxes, BBox{
			Kind: "note", ID: nt.NodeID,
			Rect: nt.Box,
		})
	}
	for idx, txt := range sc.Texts {
		if txt.Kind != "guard" {
			continue
		}
		w := measure.TextWidth(txt.Text, txt.FontSize, txt.Bold)
		x := txt.X
		switch txt.Anchor {
		case "middle":
			x -= w / 2.0
		case "end":
			x -= w
		}
		sc.Boxes = append(sc.Boxes, BBox{
			Kind: "guard_text",
			ID:   fmt.Sprintf("%s#%d", txt.OwnerID, idx),
			Rect: Rect{
				X: x,
				Y: txt.Y - txt.FontSize,
				W: w,
				H: txt.FontSize + 2.0,
			},
		})
	}
}

func fmtNum(v float64) string {
	rounded := math.Round(v*100) / 100
	if rounded == 0 {
		return "0"
	}
	s := fmt.Sprintf("%.2f", rounded)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}
