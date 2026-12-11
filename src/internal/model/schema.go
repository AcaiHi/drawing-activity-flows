package model

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Diagram is the root YAML specification for an activity flow chart.
type Diagram struct {
	Title      string   `yaml:"title"`
	Theme      string   `yaml:"theme"`
	Lang       string   `yaml:"lang"`        // auto | zh | en (default auto)
	Legend     *bool    `yaml:"legend"`
	Compact    bool     `yaml:"compact"`     // true -> 34px single-line step boxes
	PhaseStyle string   `yaml:"phase_style"` // band | dashed (default band)
	FontFamily string   `yaml:"font_family"` // custom CSS font stack or "inherit"
	BoxWidth   int      `yaml:"box_width"`
	WidthMM    float64  `yaml:"width_mm"`
	Phases     []*Phase `yaml:"phases"`
	Nodes      []*Node  `yaml:"nodes"`
	Links      []*Link  `yaml:"links"`
}

// Phase defines a horizontal swimband grouping nodes.
type Phase struct {
	ID       string  `yaml:"id"`
	Title    string  `yaml:"title"`
	Subtitle string  `yaml:"subtitle"`
	Color    string  `yaml:"color"`
	Nodes    []*Node `yaml:"nodes"`
}

// Note attaches a curved callout annotation to a node.
type Note struct {
	Side string `yaml:"side"` // "left" | "right"
	Text string `yaml:"text"`
}

// Branch defines one parallel or conditional column inside a choice or fork node.
type Branch struct {
	Guard string  `yaml:"guard"`
	Label string  `yaml:"label"`
	Nodes []*Node `yaml:"nodes"`
}

// Node represents one UML activity diagram element.
type Node struct {
	Type  string `yaml:"type"` // start | end | step | choice | decision | fork
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Sub   string `yaml:"sub"`
	Color string `yaml:"color"`
	Fill  string `yaml:"fill"`
	Note  *Note  `yaml:"note"`

	// decision fields
	PassGuard   string `yaml:"pass_guard"`
	BranchGuard string `yaml:"branch_guard"`
	Goto        string `yaml:"goto"`
	Rail        string `yaml:"rail"`       // left | right
	RailLabel   string `yaml:"rail_label"` // optional label along rail
	RailStyle   string `yaml:"rail_style"` // solid | dashed
	RailColor   string `yaml:"rail_color"` // palette key or #RRGGBB

	// choice / fork fields
	Branches []*Branch `yaml:"branches"`
	Merge    *bool     `yaml:"merge"` // choice only, default true

	// Internal metadata populated during normalization.
	AutoID          bool `yaml:"-"`
	AutoPassGuard   bool `yaml:"-"`
	AutoBranchGuard bool `yaml:"-"`
	PhaseIndex      int  `yaml:"-"`
}

// Link defines an explicit cross-stage rail arc between two nodes.
type Link struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Rail  string `yaml:"rail"`  // left | right (default right)
	Style string `yaml:"style"` // solid | dashed (default dashed)
	Color string `yaml:"color"`
	Label string `yaml:"label"`
}

// ShowLegend returns whether the bottom legend should be drawn (default true).
func (d *Diagram) ShowLegend() bool {
	if d.Legend == nil {
		return true
	}
	return *d.Legend
}

// ShouldMerge returns whether a choice node draws a bottom merge diamond (default true).
func (n *Node) ShouldMerge() bool {
	if n.Merge == nil {
		return true
	}
	return *n.Merge
}

// LoadFile reads and parses a YAML diagram file.
func LoadFile(path string) (*Diagram, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return ParseYAML(data)
}

// ParseYAML decodes YAML bytes into a normalized Diagram with strict field checking.
func ParseYAML(data []byte) (*Diagram, error) {
	var d Diagram
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	d.Normalize()
	return &d, nil
}

// Normalize fills defaults and auto-generates missing node IDs.
func (d *Diagram) Normalize() {
	if strings.TrimSpace(d.Theme) == "" {
		d.Theme = "thesis"
	} else {
		d.Theme = strings.ToLower(strings.TrimSpace(d.Theme))
	}
	d.Lang = strings.ToLower(strings.TrimSpace(d.Lang))
	d.PhaseStyle = strings.ToLower(strings.TrimSpace(d.PhaseStyle))
	d.FontFamily = strings.TrimSpace(d.FontFamily)

	autoSeq := 0
	var normNodes func(nodes []*Node, phaseIdx int)
	normNodes = func(nodes []*Node, phaseIdx int) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			n.Type = strings.ToLower(strings.TrimSpace(n.Type))
			n.ID = strings.TrimSpace(n.ID)
			n.PhaseIndex = phaseIdx
			if n.ID == "" {
				autoSeq++
				n.ID = fmt.Sprintf("__auto_%s_%d", n.Type, autoSeq)
				n.AutoID = true
			}
			if n.Note != nil {
				n.Note.Side = strings.ToLower(strings.TrimSpace(n.Note.Side))
				if n.Note.Side == "" {
					n.Note.Side = "right"
				}
			}
			if n.Type == "decision" {
				if strings.TrimSpace(n.PassGuard) == "" {
					n.AutoPassGuard = true
				}
				if strings.TrimSpace(n.BranchGuard) == "" {
					n.AutoBranchGuard = true
				}
				n.Rail = strings.ToLower(strings.TrimSpace(n.Rail))
				n.RailStyle = strings.ToLower(strings.TrimSpace(n.RailStyle))
				n.Goto = strings.TrimSpace(n.Goto)
			}
			for _, br := range n.Branches {
				if br == nil {
					continue
				}
				normNodes(br.Nodes, phaseIdx)
			}
		}
	}

	if len(d.Phases) > 0 {
		for idx, p := range d.Phases {
			if p == nil {
				continue
			}
			normNodes(p.Nodes, idx)
		}
	}
	if len(d.Nodes) > 0 {
		normNodes(d.Nodes, -1)
	}

	for _, lk := range d.Links {
		if lk == nil {
			continue
		}
		lk.From = strings.TrimSpace(lk.From)
		lk.To = strings.TrimSpace(lk.To)
		lk.Rail = strings.ToLower(strings.TrimSpace(lk.Rail))
		if lk.Rail == "" {
			lk.Rail = "right"
		}
		lk.Style = strings.ToLower(strings.TrimSpace(lk.Style))
		if lk.Style == "" {
			lk.Style = "dashed"
		}
	}

	d.applyAutoGuards()
}

// EffectiveLang resolves the diagram's display language to "zh" or "en".
// When Lang is empty or "auto", it inspects diagram text for CJK runes.
func (d *Diagram) EffectiveLang() string {
	switch strings.ToLower(strings.TrimSpace(d.Lang)) {
	case "en":
		return "en"
	case "zh":
		return "zh"
	}
	if d.hasCJKText() {
		return "zh"
	}
	return "en"
}

// ApplyLang overrides Diagram.Lang and refreshes auto-filled decision guards accordingly.
func (d *Diagram) ApplyLang(lang string) {
	d.Lang = strings.ToLower(strings.TrimSpace(lang))
	d.applyAutoGuards()
}

func (d *Diagram) applyAutoGuards() {
	passDef, branchDef := "[是]", "[否]"
	if d.EffectiveLang() == "en" {
		passDef, branchDef = "[Yes]", "[No]"
	}
	d.WalkNodes(func(n *Node) {
		if n.Type != "decision" {
			return
		}
		if n.AutoPassGuard {
			n.PassGuard = passDef
		}
		if n.AutoBranchGuard {
			n.BranchGuard = branchDef
		}
	})
}

func (d *Diagram) hasCJKText() bool {
	if containsCJK(d.Title) {
		return true
	}
	for _, p := range d.Phases {
		if p != nil && (containsCJK(p.Title) || containsCJK(p.Subtitle)) {
			return true
		}
	}
	found := false
	d.WalkNodes(func(n *Node) {
		if found {
			return
		}
		if containsCJK(n.Label) || containsCJK(n.Sub) || containsCJK(n.RailLabel) {
			found = true
			return
		}
		if !n.AutoPassGuard && containsCJK(n.PassGuard) {
			found = true
			return
		}
		if !n.AutoBranchGuard && containsCJK(n.BranchGuard) {
			found = true
			return
		}
		if n.Note != nil && containsCJK(n.Note.Text) {
			found = true
			return
		}
		for _, br := range n.Branches {
			if br != nil && (containsCJK(br.Guard) || containsCJK(br.Label)) {
				found = true
				return
			}
		}
	})
	if found {
		return true
	}
	for _, lk := range d.Links {
		if lk != nil && containsCJK(lk.Label) {
			return true
		}
	}
	return false
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			return true
		}
	}
	return false
}

// WalkNodes visits every non-nil node in pre-order across phases/nodes/branches.
func (d *Diagram) WalkNodes(fn func(n *Node)) {
	var walk func(nodes []*Node)
	walk = func(nodes []*Node) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			fn(n)
			for _, br := range n.Branches {
				if br != nil {
					walk(br.Nodes)
				}
			}
		}
	}
	for _, p := range d.Phases {
		if p != nil {
			walk(p.Nodes)
		}
	}
	walk(d.Nodes)
}
