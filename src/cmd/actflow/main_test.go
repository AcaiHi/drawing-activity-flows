package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIInitCheckRenderWorkflow(t *testing.T) {
	tmp := t.TempDir()

	for _, tmpl := range []string{"minimal", "swimlane"} {
		t.Run(tmpl, func(t *testing.T) {
			yamlPath := filepath.Join(tmp, tmpl+".yaml")
			if code := run([]string{"init", yamlPath, "--template", tmpl}); code != 0 {
				t.Fatalf("init %s failed with code %d", tmpl, code)
			}
			// Refuses overwrite without --force.
			if code := run([]string{"init", yamlPath, "--template", tmpl}); code == 0 {
				t.Fatalf("expected init without --force to fail on existing file")
			}
			// Succeeds with --force.
			if code := run([]string{"init", yamlPath, "--template", tmpl, "--force"}); code != 0 {
				t.Fatalf("init --force failed with code %d", code)
			}
			// Check with --strict-uml.
			if code := run([]string{"check", yamlPath, "--strict-uml"}); code != 0 {
				t.Fatalf("check %s failed with code %d", tmpl, code)
			}
			// Render default SVG path.
			if code := run([]string{"render", yamlPath}); code != 0 {
				t.Fatalf("render %s failed with code %d", tmpl, code)
			}
			svgPath := filepath.Join(tmp, tmpl+".svg")
			data, err := os.ReadFile(svgPath)
			if err != nil {
				t.Fatalf("expected SVG at %s: %v", svgPath, err)
			}
			if !strings.Contains(string(data), `<rect x="0" y="0"`) {
				t.Fatalf("missing white background rect in %s", svgPath)
			}
			// Render with --theme bw --width-mm 150.
			bwPath := filepath.Join(tmp, tmpl+"-bw.svg")
			if code := run([]string{"render", yamlPath, "-o", bwPath, "--theme", "bw", "--width-mm", "150"}); code != 0 {
				t.Fatalf("render bw failed with code %d", code)
			}
			bwData, err := os.ReadFile(bwPath)
			if err != nil {
				t.Fatalf("read bw svg: %v", err)
			}
			if !strings.Contains(string(bwData), `width="150mm"`) {
				t.Fatalf("expected width=\"150mm\" in %s", bwPath)
			}
		})
	}
}

func TestCLIDestructiveInvalidInputs(t *testing.T) {
	tmp := t.TempDir()
	badYAML := filepath.Join(tmp, "bad.yaml")
	if err := os.WriteFile(badYAML, []byte("nodes:\n  - type: decision\n    id: d\n    label: ok?\n    goto: nowhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"check", badYAML}); code == 0 {
		t.Fatalf("expected non-zero exit code for invalid YAML")
	}
	if code := run([]string{"render", badYAML}); code == 0 {
		t.Fatalf("expected non-zero exit code for rendering invalid YAML")
	}
}

func TestCLILangOverride(t *testing.T) {
	tmp := t.TempDir()
	yamlPath := filepath.Join(tmp, "mixed.yaml")
	yml := `title: Mixed 範例
nodes:
  - type: start
  - type: step
    id: s1
    label: Process data
  - type: decision
    id: d1
    label: Ready?
    goto: s1
  - type: end
`
	if err := os.WriteFile(yamlPath, []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	svgPath := filepath.Join(tmp, "en.svg")
	if code := run([]string{"render", yamlPath, "-o", svgPath, "--lang", "en"}); code != 0 {
		t.Fatalf("render --lang en failed with code %d", code)
	}
	raw, err := os.ReadFile(svgPath)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(raw)
	if !strings.Contains(svg, "Start / End") || !strings.Contains(svg, "[Yes]") || strings.Contains(svg, "初始／終止") {
		t.Fatalf("expected --lang en to force English legend and guards")
	}
	if code := run([]string{"check", yamlPath, "--lang", "invalid"}); code == 0 {
		t.Fatalf("expected invalid --lang to fail check")
	}
}

func TestCLILayoutOptionsAndVersion(t *testing.T) {
	if code := run([]string{"--version"}); code != 0 {
		t.Fatalf("--version failed with code %d", code)
	}
	tmp := t.TempDir()
	yamlPath := filepath.Join(tmp, "phased.yaml")
	yml := `title: Phased Flow
phases:
  - id: p1
    title: "Phase 1: Init"
    nodes:
      - type: start
      - type: step
        id: s1
        label: Initialize config
      - type: end
`
	if err := os.WriteFile(yamlPath, []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	svgPath := filepath.Join(tmp, "out.svg")
	if code := run([]string{"render", yamlPath, "-o", svgPath, "--compact", "--phase-style", "dashed", "--font-family", "inherit"}); code != 0 {
		t.Fatalf("render with layout options failed with code %d", code)
	}
	raw, err := os.ReadFile(svgPath)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(raw)
	if !strings.Contains(svg, `height="34" rx="7"`) || !strings.Contains(svg, `stroke-dasharray="7,4"`) || strings.Contains(svg, `font-family=`) {
		t.Fatalf("CLI layout options not reflected in SVG output")
	}
}
