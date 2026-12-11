package theme_test

import (
	"strings"
	"testing"

	"actflow/internal/theme"
)

func TestGetAndValidNames(t *testing.T) {
	names := theme.ValidNames()
	if len(names) != 3 {
		t.Fatalf("expected 3 valid themes, got %v", names)
	}
	def, ok := theme.Get("")
	if !ok || def.Name != "thesis" {
		t.Fatalf("default theme = %q (ok=%v), want thesis", def.Name, ok)
	}
	for _, n := range names {
		th, ok := theme.Get(strings.ToUpper(n))
		if !ok || th.Name != n {
			t.Fatalf("Get(%q) = %q (ok=%v)", n, th.Name, ok)
		}
	}
	if _, ok := theme.Get("unknown-theme"); ok {
		t.Fatalf("expected unknown theme to return ok=false")
	}
}

func TestFontFamilyForLang(t *testing.T) {
	clean, _ := theme.Get("clean")
	if !strings.Contains(clean.FontFamilyForLang("zh"), "Microsoft JhengHei") {
		t.Errorf("clean zh font missing CJK stack: %s", clean.FontFamilyForLang("zh"))
	}
	if strings.Contains(clean.FontFamilyForLang("en"), "JhengHei") {
		t.Errorf("clean en font should not prioritize CJK font: %s", clean.FontFamilyForLang("en"))
	}
	thesis, _ := theme.Get("thesis")
	if strings.Contains(thesis.FontFamilyForLang("en"), "DFKai-SB") {
		t.Errorf("thesis en font should not prioritize DFKai-SB: %s", thesis.FontFamilyForLang("en"))
	}
}

func TestSwatchStrokeFillAndDashResolution(t *testing.T) {
	thesis, _ := theme.Get("thesis")
	bw, _ := theme.Get("bw")

	// PhaseSwatch named, hex, and fallback.
	swNamed := thesis.PhaseSwatch("teal", 0)
	if swNamed.Stroke == "" || swNamed.Fill == "" {
		t.Fatalf("empty named swatch: %+v", swNamed)
	}
	swHex := thesis.PhaseSwatch("#123456", 0)
	if swHex.Stroke != "#123456" {
		t.Fatalf("hex phase swatch stroke = %q, want #123456", swHex.Stroke)
	}
	swFallback := thesis.PhaseSwatch("nonexistent", 1)
	if swFallback.Stroke == "" {
		t.Fatalf("fallback swatch empty")
	}
	bw0 := bw.PhaseSwatch("", 0)
	bw1 := bw.PhaseSwatch("", 1)
	if bw0.Fill == bw1.Fill {
		t.Fatalf("expected bw adjacent phase fills to alternate, both %q", bw0.Fill)
	}

	// ResolveStroke & ResolveFill in color vs bw themes.
	if got := thesis.ResolveStroke("#AA0000", "#000000"); got != "#AA0000" {
		t.Errorf("thesis ResolveStroke hex = %q", got)
	}
	if got := bw.ResolveStroke("#AA0000", "#000000"); got != "#333333" {
		t.Errorf("bw ResolveStroke hex = %q, want grayscale #333333", got)
	}
	if got := thesis.ResolveFill("blue", "#FFFFFF"); got != thesis.Palette["blue"].Fill {
		t.Errorf("thesis ResolveFill named = %q", got)
	}
	if got := bw.ResolveFill("#FFEEDD", "#FFFFFF"); got != "#F7F7F7" {
		t.Errorf("bw ResolveFill hex = %q, want #F7F7F7", got)
	}
	if got := thesis.ResolveStroke("invalid", "#999999"); got != "#999999" {
		t.Errorf("ResolveStroke fallback = %q", got)
	}
	if got := thesis.ResolveFill("invalid", "#EEEEEE"); got != "#EEEEEE" {
		t.Errorf("ResolveFill fallback = %q", got)
	}

	// ResolveRailDash.
	if d := thesis.ResolveRailDash("dashed", false, false); d == "" {
		t.Errorf("expected dashed pattern")
	}
	if d := thesis.ResolveRailDash("solid", true, false); d != "" {
		t.Errorf("expected solid pattern to be empty, got %q", d)
	}
	if d := thesis.ResolveRailDash("", true, false); d == "" {
		t.Errorf("expected default link dash to be non-empty")
	}
	if d := bw.ResolveRailDash("", false, false); d == "" {
		t.Errorf("expected bw skip rail dash to be non-empty")
	}
	if d := bw.ResolveRailDash("dashed", true, false); d != "2,2" {
		t.Errorf("expected bw dashed link dash 2,2, got %q", d)
	}
}
