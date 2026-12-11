package theme

import "strings"

// Swatch pairs a stroke accent color with a light background tint.
type Swatch struct {
	Stroke string
	Fill   string
}

// Theme defines all visual styling tokens for an activity flow diagram.
type Theme struct {
	Name            string
	FontFamily      string
	Background      string
	SpineStroke     string
	DividerStroke   string
	ForkBarFill     string
	TextMain        string
	TextSub         string
	TextNote        string
	TextGuard       string
	StartEndFill    string
	StepFill        string
	DiamondFill     string
	DefaultLoopCol  string
	DefaultSkipCol  string
	DefaultLinkCol  string
	LoopDash        string
	SkipDash        string
	LinkDash        string
	NoteDash        string
	Palette         map[string]Swatch
	PhaseOrder      []string
	IsBW            bool
}

var themes = map[string]Theme{
	"thesis": {
		Name:           "thesis",
		FontFamily:     "DFKai-SB, 'Times New Roman', serif",
		Background:     "#FFFFFF",
		SpineStroke:    "#334155",
		DividerStroke:  "#DBE3EC",
		ForkBarFill:    "#1E293B",
		TextMain:       "#000000",
		TextSub:        "#475569",
		TextNote:       "#334155",
		TextGuard:      "#000000",
		StartEndFill:   "#000000",
		StepFill:       "#FFFFFF",
		DiamondFill:    "#FFFFFF",
		DefaultLoopCol: "#0F766E",
		DefaultSkipCol: "#1D4ED8",
		DefaultLinkCol: "#B45309",
		LoopDash:       "",
		SkipDash:       "",
		LinkDash:       "5,3.5",
		NoteDash:       "",
		Palette: map[string]Swatch{
			"slate":    {Stroke: "#475569", Fill: "#F8FAFC"},
			"teal":     {Stroke: "#0F766E", Fill: "#F2FBF9"},
			"blue":     {Stroke: "#1D4ED8", Fill: "#F5F8FF"},
			"amber":    {Stroke: "#B45309", Fill: "#FFFDF7"},
			"charcoal": {Stroke: "#334155", Fill: "#F8FAFC"},
		},
		PhaseOrder: []string{"slate", "teal", "blue", "charcoal", "amber"},
		IsBW:       false,
	},
	"clean": {
		Name:           "clean",
		FontFamily:     "'Microsoft JhengHei', 'Noto Sans TC', 'Segoe UI', sans-serif",
		Background:     "#FFFFFF",
		SpineStroke:    "#334155",
		DividerStroke:  "#E2E8F0",
		ForkBarFill:    "#0F172A",
		TextMain:       "#0F172A",
		TextSub:        "#64748B",
		TextNote:       "#334155",
		TextGuard:      "#0F172A",
		StartEndFill:   "#0F172A",
		StepFill:       "#FFFFFF",
		DiamondFill:    "#FFFFFF",
		DefaultLoopCol: "#0D9488",
		DefaultSkipCol: "#2563EB",
		DefaultLinkCol: "#D97706",
		LoopDash:       "",
		SkipDash:       "",
		LinkDash:       "5,3.5",
		NoteDash:       "",
		Palette: map[string]Swatch{
			"slate":    {Stroke: "#475569", Fill: "#F8FAFC"},
			"teal":     {Stroke: "#0D9488", Fill: "#F0FDFA"},
			"blue":     {Stroke: "#2563EB", Fill: "#EFF6FF"},
			"amber":    {Stroke: "#D97706", Fill: "#FFFBEB"},
			"charcoal": {Stroke: "#1E293B", Fill: "#F8FAFC"},
		},
		PhaseOrder: []string{"slate", "teal", "blue", "charcoal", "amber"},
		IsBW:       false,
	},
	"bw": {
		Name:           "bw",
		FontFamily:     "DFKai-SB, 'Times New Roman', serif",
		Background:     "#FFFFFF",
		SpineStroke:    "#111111",
		DividerStroke:  "#CCCCCC",
		ForkBarFill:    "#111111",
		TextMain:       "#000000",
		TextSub:        "#444444",
		TextNote:       "#222222",
		TextGuard:      "#000000",
		StartEndFill:   "#111111",
		StepFill:       "#FFFFFF",
		DiamondFill:    "#FFFFFF",
		DefaultLoopCol: "#111111",
		DefaultSkipCol: "#333333",
		DefaultLinkCol: "#444444",
		LoopDash:       "",
		SkipDash:       "6,3",
		LinkDash:       "2,2",
		NoteDash:       "2,2",
		Palette: map[string]Swatch{
			"slate":    {Stroke: "#222222", Fill: "#F7F7F7"},
			"teal":     {Stroke: "#111111", Fill: "#FFFFFF"},
			"blue":     {Stroke: "#333333", Fill: "#F4F4F4"},
			"amber":    {Stroke: "#444444", Fill: "#FAFAFA"},
			"charcoal": {Stroke: "#111111", Fill: "#F7F7F7"},
		},
		PhaseOrder: []string{"slate", "teal", "blue", "charcoal", "amber"},
		IsBW:       true,
	},
}

// Get returns a named theme, defaulting to "thesis".
func Get(name string) (Theme, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		key = "thesis"
	}
	t, ok := themes[key]
	return t, ok
}

// ValidNames returns all supported theme names.
func ValidNames() []string {
	return []string{"thesis", "clean", "bw"}
}

// FontFamilyForLang selects an English-friendly font stack when lang is "en"
// while preserving CJK-first stacks for "zh".
func (t Theme) FontFamilyForLang(lang string) string {
	if strings.EqualFold(strings.TrimSpace(lang), "en") {
		if t.Name == "clean" {
			return "'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
		}
		return "'Times New Roman', Georgia, serif"
	}
	return t.FontFamily
}

// PhaseSwatch resolves a phase's swatch by explicit color key/hex or index fallback.
func (t Theme) PhaseSwatch(colorKey string, idx int) Swatch {
	key := strings.ToLower(strings.TrimSpace(colorKey))
	if key == "" {
		key = t.PhaseOrder[idx%len(t.PhaseOrder)]
	}
	if sw, ok := t.Palette[key]; ok {
		if t.IsBW && idx%2 == 1 {
			// Alternate subtle background in BW so adjacent phases stay visually separated.
			sw.Fill = "#FFFFFF"
		} else if t.IsBW && idx%2 == 0 {
			sw.Fill = "#F7F7F7"
		}
		return sw
	}
	if strings.HasPrefix(colorKey, "#") && !t.IsBW {
		return Swatch{Stroke: colorKey, Fill: "#F8FAFC"}
	}
	return t.Palette[t.PhaseOrder[idx%len(t.PhaseOrder)]]
}

// ResolveStroke resolves a named palette key or hex color to a stroke color.
// In bw theme, chromatic keys/hex are mapped to grayscale for print safety.
func (t Theme) ResolveStroke(colorKey string, fallback string) string {
	key := strings.TrimSpace(colorKey)
	if key == "" {
		return fallback
	}
	if sw, ok := t.Palette[strings.ToLower(key)]; ok {
		return sw.Stroke
	}
	if strings.HasPrefix(key, "#") {
		if t.IsBW {
			return "#333333"
		}
		return key
	}
	return fallback
}

// ResolveFill resolves a named palette key or hex color to a fill tint.
func (t Theme) ResolveFill(fillKey string, fallback string) string {
	key := strings.TrimSpace(fillKey)
	if key == "" {
		return fallback
	}
	if sw, ok := t.Palette[strings.ToLower(key)]; ok {
		return sw.Fill
	}
	if strings.HasPrefix(key, "#") {
		if t.IsBW {
			return "#F7F7F7"
		}
		return key
	}
	return fallback
}

// ResolveRailDash returns the SVG stroke-dasharray for a rail given its style and kind.
func (t Theme) ResolveRailDash(style string, isLink bool, isLoop bool) string {
	s := strings.ToLower(strings.TrimSpace(style))
	if t.IsBW {
		if s == "dashed" {
			if isLink {
				return "2,2"
			}
			return "6,3"
		}
		if isLink {
			return t.LinkDash
		}
		if !isLoop {
			return t.SkipDash
		}
		return t.LoopDash
	}
	if s == "dashed" {
		return "5,3.5"
	}
	if s == "solid" {
		return ""
	}
	if isLink {
		return t.LinkDash
	}
	return ""
}
