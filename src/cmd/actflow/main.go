package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"actflow/internal/layout"
	"actflow/internal/model"
	"actflow/internal/render"
	"actflow/internal/template"
	"actflow/internal/theme"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 2
	}
	switch args[0] {
	case "render":
		return cmdRender(args[1:])
	case "check":
		return cmdCheck(args[1:])
	case "init":
		return cmdInit(args[1:])
	case "-h", "--help", "help":
		printUsage()
		return 0
	case "-v", "--version", "version":
		fmt.Printf("actflow %s\n", version)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n\n", args[0])
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Fprint(os.Stderr, `actflow - UML activity flow SVG generator (pure Visio-safe SVG)

Usage:
  actflow render <in.yaml> [-o out.svg] [--png] [--scale 2] [--open] [--theme thesis|clean|bw] [--lang auto|zh|en] [--compact] [--phase-style band|dashed] [--font-family <stack|inherit>] [--width-mm N]
  actflow check  <in.yaml> [--strict-uml] [--lang auto|zh|en]
  actflow init   <out.yaml> [--template minimal|swimlane] [--force]
`)
}

func cmdRender(args []string) int {
	var inPath, outPath, themeOverride, langOverride, phaseStyleOverride, fontFamilyOverride string
	var emitPNG, openAfter, compactOverride bool
	scale := 2.0
	widthMM := -1.0

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stderr, "Usage: actflow render <in.yaml> [-o out.svg] [--png] [--scale 2] [--open] [--theme thesis|clean|bw] [--lang auto|zh|en] [--compact] [--phase-style band|dashed] [--font-family <stack|inherit>] [--width-mm N]")
			return 0
		case a == "-o" || a == "--output":
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "error: %s requires a value\n", a)
				return 2
			}
			i++
			outPath = args[i]
		case strings.HasPrefix(a, "-o="):
			outPath = strings.TrimPrefix(a, "-o=")
		case strings.HasPrefix(a, "--output="):
			outPath = strings.TrimPrefix(a, "--output=")
		case a == "--png":
			emitPNG = true
		case a == "--open":
			openAfter = true
		case a == "--scale":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --scale requires a float value")
				return 2
			}
			i++
			v, err := strconv.ParseFloat(args[i], 64)
			if err != nil || v <= 0 {
				fmt.Fprintf(os.Stderr, "error: invalid --scale %q\n", args[i])
				return 2
			}
			scale = v
		case strings.HasPrefix(a, "--scale="):
			raw := strings.TrimPrefix(a, "--scale=")
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil || v <= 0 {
				fmt.Fprintf(os.Stderr, "error: invalid --scale %q\n", raw)
				return 2
			}
			scale = v
		case a == "--theme":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --theme requires a value (thesis|clean|bw)")
				return 2
			}
			i++
			themeOverride = args[i]
		case strings.HasPrefix(a, "--theme="):
			themeOverride = strings.TrimPrefix(a, "--theme=")
		case a == "--lang":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --lang requires a value (auto|zh|en)")
				return 2
			}
			i++
			langOverride = args[i]
		case strings.HasPrefix(a, "--lang="):
			langOverride = strings.TrimPrefix(a, "--lang=")
		case a == "--compact":
			compactOverride = true
		case a == "--phase-style":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --phase-style requires a value (band|dashed)")
				return 2
			}
			i++
			phaseStyleOverride = args[i]
		case strings.HasPrefix(a, "--phase-style="):
			phaseStyleOverride = strings.TrimPrefix(a, "--phase-style=")
		case a == "--font-family":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --font-family requires a value")
				return 2
			}
			i++
			fontFamilyOverride = args[i]
		case strings.HasPrefix(a, "--font-family="):
			fontFamilyOverride = strings.TrimPrefix(a, "--font-family=")
		case a == "--width-mm":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --width-mm requires a float value")
				return 2
			}
			i++
			v, err := strconv.ParseFloat(args[i], 64)
			if err != nil || v < 0 {
				fmt.Fprintf(os.Stderr, "error: invalid --width-mm %q\n", args[i])
				return 2
			}
			widthMM = v
		case strings.HasPrefix(a, "--width-mm="):
			raw := strings.TrimPrefix(a, "--width-mm=")
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil || v < 0 {
				fmt.Fprintf(os.Stderr, "error: invalid --width-mm %q\n", raw)
				return 2
			}
			widthMM = v
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "error: unknown flag %q\n", a)
			return 2
		default:
			if inPath != "" {
				fmt.Fprintf(os.Stderr, "error: unexpected positional argument %q\n", a)
				return 2
			}
			inPath = a
		}
	}

	if inPath == "" {
		fmt.Fprintln(os.Stderr, "error: render requires an input YAML file")
		return 2
	}

	diag, err := model.LoadFile(inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if themeOverride != "" {
		diag.Theme = strings.ToLower(strings.TrimSpace(themeOverride))
	}
	if langOverride != "" {
		diag.ApplyLang(langOverride)
	}
	if compactOverride {
		diag.Compact = true
	}
	if phaseStyleOverride != "" {
		diag.PhaseStyle = strings.ToLower(strings.TrimSpace(phaseStyleOverride))
	}
	if fontFamilyOverride != "" {
		diag.FontFamily = strings.TrimSpace(fontFamilyOverride)
	}
	if widthMM >= 0 {
		diag.WidthMM = widthMM
	}

	res := model.Check(diag, false)
	for _, w := range res.Warnings {
		fmt.Fprintln(os.Stderr, w.String())
	}
	if !res.OK() {
		for _, e := range res.Errors {
			fmt.Fprintln(os.Stderr, e.String())
		}
		return 1
	}

	th, ok := theme.Get(diag.Theme)
	if !ok {
		fmt.Fprintf(os.Stderr, "error: unknown theme %q\n", diag.Theme)
		return 1
	}

	sc, err := layout.Build(diag, th)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: layout failed: %v\n", err)
		return 1
	}

	if outPath == "" {
		ext := filepath.Ext(inPath)
		stem := strings.TrimSuffix(inPath, ext)
		outPath = stem + ".svg"
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil && filepath.Dir(outPath) != "." {
		fmt.Fprintf(os.Stderr, "error: create output directory: %v\n", err)
		return 1
	}

	svgContent := render.ToSVG(sc)
	if err := os.WriteFile(outPath, []byte(svgContent), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error: write svg: %v\n", err)
		return 1
	}
	fmt.Printf("SVG written: %s (%.0fx%.0f, step=%.0fx%.0f)\n", outPath, sc.Width, sc.Height, sc.StepW, sc.StepH)

	openTarget := outPath
	if emitPNG {
		ext := filepath.Ext(outPath)
		pngPath := strings.TrimSuffix(outPath, ext) + ".png"
		if err := render.RenderPNG(outPath, pngPath, scale, sc.Width, sc.Height); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		fmt.Printf("PNG written: %s (scale=%.2gx)\n", pngPath, scale)
		openTarget = pngPath
	}

	if openAfter {
		if err := render.OpenFile(openTarget); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not open %s: %v\n", openTarget, err)
		}
	}
	return 0
}

func cmdCheck(args []string) int {
	var inPath, langOverride string
	var strictUML bool

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stderr, "Usage: actflow check <in.yaml> [--strict-uml] [--lang auto|zh|en]")
			return 0
		case a == "--strict-uml":
			strictUML = true
		case a == "--lang":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --lang requires a value (auto|zh|en)")
				return 2
			}
			i++
			langOverride = args[i]
		case strings.HasPrefix(a, "--lang="):
			langOverride = strings.TrimPrefix(a, "--lang=")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "error: unknown flag %q\n", a)
			return 2
		default:
			if inPath != "" {
				fmt.Fprintf(os.Stderr, "error: unexpected positional argument %q\n", a)
				return 2
			}
			inPath = a
		}
	}

	if inPath == "" {
		fmt.Fprintln(os.Stderr, "error: check requires an input YAML file")
		return 2
	}

	diag, err := model.LoadFile(inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR [yaml]: %v\n", err)
		return 1
	}
	if langOverride != "" {
		diag.ApplyLang(langOverride)
	}

	res := model.Check(diag, strictUML)
	for _, w := range res.Warnings {
		fmt.Fprintln(os.Stderr, w.String())
	}
	for _, e := range res.Errors {
		fmt.Fprintln(os.Stderr, e.String())
	}
	if !res.OK() {
		fmt.Fprintf(os.Stderr, "FAIL: %s (%d error(s), %d warning(s))\n", inPath, len(res.Errors), len(res.Warnings))
		return 1
	}
	fmt.Printf("OK: %s (0 errors, %d warning(s))\n", inPath, len(res.Warnings))
	return 0
}

func cmdInit(args []string) int {
	var outPath string
	tmplName := "minimal"
	var force bool

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			fmt.Fprintln(os.Stderr, "Usage: actflow init <out.yaml> [--template minimal|swimlane] [--force]")
			return 0
		case a == "--template" || a == "-t":
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "error: %s requires a value (minimal|swimlane)\n", a)
				return 2
			}
			i++
			tmplName = args[i]
		case strings.HasPrefix(a, "--template="):
			tmplName = strings.TrimPrefix(a, "--template=")
		case a == "--force" || a == "-f":
			force = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "error: unknown flag %q\n", a)
			return 2
		default:
			if outPath != "" {
				fmt.Fprintf(os.Stderr, "error: unexpected positional argument %q\n", a)
				return 2
			}
			outPath = a
		}
	}

	if outPath == "" {
		fmt.Fprintln(os.Stderr, "error: init requires an output YAML file path")
		return 2
	}

	if !force {
		if _, err := os.Stat(outPath); err == nil {
			fmt.Fprintf(os.Stderr, "error: %s already exists (use --force to overwrite)\n", outPath)
			return 1
		}
	}

	body, err := template.Get(tmplName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error: create directory: %v\n", err)
			return 1
		}
	}
	if err := os.WriteFile(outPath, []byte(body), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error: write %s: %v\n", outPath, err)
		return 1
	}
	fmt.Printf("Template (%s) written: %s\n", tmplName, outPath)
	return 0
}
