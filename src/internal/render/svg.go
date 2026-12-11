package render

import (
	"fmt"
	"math"
	"strings"

	"actflow/internal/layout"
)

// ToSVG emits a pure Visio-safe SVG string for the given laid-out Scene.
// Strict purity guarantees:
// - First child inside <svg> is ALWAYS <rect x="0" y="0" width="..." height="..." fill="#FFFFFF"/>
// - Presentation attributes only: zero <style>, class, <marker>, <foreignObject>,
//   <linearGradient>, <filter>, <clipPath>, <mask>, <tspan>, or opacity < 1.
// - All arrowheads are explicit filled <polygon> elements.
// - Every text line is its own <text> element.
func ToSVG(sc *layout.Scene) string {
	var b strings.Builder
	th := sc.Theme

	// Root <svg> header with optional physical mm sizing.
	if sc.WidthMM > 0 && sc.Width > 0 {
		hMM := sc.Height * sc.WidthMM / sc.Width
		fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="0 0 %s %s">`,
			f(sc.WidthMM), f(hMM), f(sc.Width), f(sc.Height))
	} else {
		fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`,
			f(sc.Width), f(sc.Height), f(sc.Width), f(sc.Height))
	}
	b.WriteByte('\n')

	// MANDATORY: First element inside <svg> is solid white background rect.
	fmt.Fprintf(&b, `<rect x="0" y="0" width="%s" height="%s" fill="%s"/>`+"\n",
		f(sc.Width), f(sc.Height), th.Background)

	if strings.TrimSpace(sc.Title) != "" {
		fmt.Fprintf(&b, "<title>%s</title>\n", esc(sc.Title))
	}

	// 1. Phase swimbands or dashed group frames.
	if len(sc.Phases) > 0 {
		if sc.PhaseStyle == "dashed" {
			b.WriteString("\n<!-- Phase dashed group frames -->\n")
			for _, ph := range sc.Phases {
				insetY := ph.Y + 4.0
				insetH := math.Max(20.0, ph.H-8.0)
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="6" fill="none" stroke="#8A969E" stroke-width="1.2" stroke-dasharray="7,4"/>`+"\n",
					f(ph.X+2.0), f(insetY), f(ph.W-4.0), f(insetH))
			}
		} else {
			b.WriteString("\n<!-- Phase swimband fills -->\n")
			for _, ph := range sc.Phases {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`+"\n",
					f(ph.X), f(ph.Y), f(ph.W), f(ph.H), ph.Fill)
			}
			b.WriteString("<!-- Phase left accent bars -->\n")
			for _, ph := range sc.Phases {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="4" height="%s" fill="%s"/>`+"\n",
					f(ph.X), f(ph.Y), f(ph.H), ph.Color)
			}
			b.WriteString("<!-- Phase dividers -->\n")
			fmt.Fprintf(&b, `<g stroke="%s" stroke-width="1">`+"\n", th.DividerStroke)
			for _, ph := range sc.Phases {
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s"/>`+"\n",
					f(ph.X), f(ph.DividerY), f(ph.X+ph.W), f(ph.DividerY))
			}
			b.WriteString("</g>\n")
		}
	}

	// 2. Main spine & branch control-flow lines + explicit polygon arrowheads.
	if len(sc.FlowEdges) > 0 {
		b.WriteString("\n<!-- Control flow edges -->\n")
		for _, e := range sc.FlowEdges {
			fmt.Fprintf(&b, `<path d="%s" stroke="%s" stroke-width="%s" fill="none"/>`+"\n",
				e.PathD, e.Stroke, f(e.Width))
		}
		for _, e := range sc.FlowEdges {
			if e.HasArrow {
				fmt.Fprintf(&b, `<polygon points="%s" fill="%s"/>`+"\n",
					polyPts(e.ArrowHead[:]), e.Stroke)
			}
		}
	}

	// 3. Left/Right orthogonal rails (decision loops/skips + cross-stage links).
	if len(sc.Rails) > 0 {
		b.WriteString("\n<!-- Side rails -->\n")
		for _, r := range sc.Rails {
			dashAttr := ""
			if r.Dash != "" {
				dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, r.Dash)
			}
			fmt.Fprintf(&b, `<path d="%s" stroke="%s" stroke-width="%s"%s fill="none"/>`+"\n",
				r.PathD, r.Stroke, f(r.Width), dashAttr)
			fmt.Fprintf(&b, `<polygon points="%s" fill="%s"/>`+"\n",
				polyPts(r.ArrowHead[:]), r.Stroke)
		}
	}

	// 4. UML Nodes (start, end, step, decision, choice, fork/join bars).
	b.WriteString("\n<!-- UML nodes -->\n")
	for _, pn := range sc.Nodes {
		switch pn.Type {
		case "start":
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="7" fill="%s"/>`+"\n",
				f(pn.CX), f(pn.CY), th.StartEndFill)
		case "end":
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="9" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
				f(pn.CX), f(pn.CY), th.Background, th.StartEndFill)
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="5" fill="%s"/>`+"\n",
				f(pn.CX), f(pn.CY), th.StartEndFill)
		case "step":
			fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="7" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
				f(pn.X), f(pn.Y), f(pn.W), f(pn.H), pn.Fill, pn.Stroke)
		case "decision", "choice":
			writeDiamond(&b, layout.DiamondShape{
				CX: pn.CX, CY: pn.CY,
				HalfW: pn.W / 2.0, HalfH: pn.H / 2.0,
				Stroke: pn.Stroke, Fill: pn.Fill,
			})
		case "fork":
			if pn.ForkBar != nil {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="2.5" fill="%s"/>`+"\n",
					f(pn.ForkBar.X), f(pn.ForkBar.Y), f(pn.ForkBar.W), f(pn.ForkBar.H), pn.Fill)
			}
			if pn.JoinBar != nil {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="2.5" fill="%s"/>`+"\n",
					f(pn.JoinBar.X), f(pn.JoinBar.Y), f(pn.JoinBar.W), f(pn.JoinBar.H), pn.Fill)
			}
		}
	}

	// 5. Merge diamonds (choice merges & rail-entry merges).
	if len(sc.MergeDiamonds) > 0 {
		b.WriteString("\n<!-- Merge nodes -->\n")
		for _, dm := range sc.MergeDiamonds {
			writeDiamond(&b, dm)
		}
	}

	ffAttr := fontAttr(th.FontFamily)

	// 6. Step labels and subtitles (each line as its own <text> element).
	b.WriteString("\n<!-- Step labels -->\n")
	for _, pn := range sc.Nodes {
		if pn.Type != "step" {
			continue
		}
		hasSub := len(pn.SubLines) > 0
		if !hasSub {
			// Vertically center label lines inside the step box.
			lineH := 14.0
			totalH := float64(len(pn.LabelLines)) * lineH
			startY := pn.Y + (pn.H-totalH)/2.0 + 10.5
			for i, line := range pn.LabelLines {
				fmt.Fprintf(&b, `<text x="%s" y="%s" text-anchor="middle"%s font-size="11" font-weight="bold" fill="%s">%s</text>`+"\n",
					f(pn.CX), f(startY+float64(i)*lineH), ffAttr, th.TextMain, esc(line))
			}
		} else {
			labelStartY := pn.Y + 20.0
			for i, line := range pn.LabelLines {
				fmt.Fprintf(&b, `<text x="%s" y="%s" text-anchor="middle"%s font-size="11" font-weight="bold" fill="%s">%s</text>`+"\n",
					f(pn.CX), f(labelStartY+float64(i)*14.0), ffAttr, th.TextMain, esc(line))
			}
			subStartY := labelStartY + float64(len(pn.LabelLines))*15.0 + 1.0
			for i, line := range pn.SubLines {
				fmt.Fprintf(&b, `<text x="%s" y="%s" text-anchor="middle"%s font-size="9" fill="%s">%s</text>`+"\n",
					f(pn.CX), f(subStartY+float64(i)*12.0), ffAttr, th.TextSub, esc(line))
			}
		}
	}

	// 7. Guards, decision questions, choice/fork labels, and fork branch pills.
	if len(sc.Texts) > 0 {
		b.WriteString("\n<!-- Guard and branch labels -->\n")
		for _, t := range sc.Texts {
			if t.Pill != nil {
				pf := t.PillFill
				if pf == "" {
					pf = th.Background
				}
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="3" fill="%s"/>`+"\n",
					f(t.Pill.X), f(t.Pill.Y), f(t.Pill.W), f(t.Pill.H), pf)
			}
			weightAttr := ""
			if t.Bold {
				weightAttr = ` font-weight="bold"`
			}
			anchorAttr := ""
			if t.Anchor != "" && t.Anchor != "start" {
				anchorAttr = fmt.Sprintf(` text-anchor="%s"`, t.Anchor)
			}
			fmt.Fprintf(&b, `<text x="%s" y="%s"%s%s font-size="%s"%s fill="%s">%s</text>`+"\n",
				f(t.X), f(t.Y), anchorAttr, ffAttr, f(t.FontSize), weightAttr, t.Fill, esc(t.Text))
		}
	}

	// 8. Rail labels.
	for _, r := range sc.Rails {
		if r.Label == "" {
			continue
		}
		anchorAttr := ""
		if r.LabelAnchor != "" && r.LabelAnchor != "start" {
			anchorAttr = fmt.Sprintf(` text-anchor="%s"`, r.LabelAnchor)
		}
		fmt.Fprintf(&b, `<text x="%s" y="%s"%s%s font-size="9.5" fill="%s">%s</text>`+"\n",
			f(r.LabelX), f(r.LabelY), anchorAttr, ffAttr, r.Stroke, esc(r.Label))
	}

	// 9. Phase titles & subtitles.
	if len(sc.Phases) > 0 {
		b.WriteString("\n<!-- Phase headers -->\n")
		for _, ph := range sc.Phases {
			fmt.Fprintf(&b, `<text x="%s" y="%s"%s font-size="12" font-weight="bold" fill="%s">%s</text>`+"\n",
				f(ph.TitleX), f(ph.TitleY), ffAttr, ph.Color, esc(ph.Title))
			if strings.TrimSpace(ph.Subtitle) != "" {
				fmt.Fprintf(&b, `<text x="%s" y="%s"%s font-size="10" fill="%s">%s</text>`+"\n",
					f(ph.TitleX), f(ph.SubY), ffAttr, th.TextSub, esc(ph.Subtitle))
			}
		}
	}

	// 10. Callout notes (colored dot + quadratic Bezier arc + multi-line text).
	if len(sc.Notes) > 0 {
		b.WriteString("\n<!-- Callout notes -->\n")
		for _, nt := range sc.Notes {
			dashAttr := ""
			if nt.Dash != "" {
				dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, nt.Dash)
			}
			fmt.Fprintf(&b, `<path d="%s" stroke="%s" stroke-width="1"%s fill="none"/>`+"\n",
				nt.PathD, nt.Stroke, dashAttr)
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="3.2" fill="%s"/>`+"\n",
				f(nt.DotX), f(nt.DotY), nt.Stroke)
			anchorAttr := ""
			if nt.Anchor != "" && nt.Anchor != "start" {
				anchorAttr = fmt.Sprintf(` text-anchor="%s"`, nt.Anchor)
			}
			for li, line := range nt.Lines {
				fmt.Fprintf(&b, `<text x="%s" y="%s"%s%s font-size="9.5" fill="%s">%s</text>`+"\n",
					f(nt.TextX), f(nt.FirstLineY+float64(li)*nt.LineHeight), anchorAttr, ffAttr, th.TextNote, esc(line))
			}
		}
	}

	// 11. Bottom dynamic legend.
	if sc.Legend != nil && len(sc.Legend.Entries) > 0 {
		b.WriteString("\n<!-- Legend -->\n")
		cy := sc.Legend.Y
		for _, entry := range sc.Legend.Entries {
			x := entry.X
			var textX float64
			switch entry.Kind {
			case "start_end":
				fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="5" fill="%s"/>`+"\n", f(x+5), f(cy), entry.Color)
				fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="6.5" fill="%s" stroke="%s" stroke-width="1.2"/>`+"\n", f(x+22), f(cy), th.Background, entry.Color)
				fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="3.5" fill="%s"/>`+"\n", f(x+22), f(cy), entry.Color)
				textX = x + 36
			case "step":
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="24" height="14" rx="4" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
					f(x), f(cy-7), th.StepFill, entry.Color)
				textX = x + 30
			case "diamond":
				pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
					f(x+9), f(cy-7), f(x+18), f(cy), f(x+9), f(cy+7), f(x), f(cy))
				fmt.Fprintf(&b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
					pts, th.DiamondFill, entry.Color)
				textX = x + 24
			case "fork":
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="24" height="4.5" rx="2" fill="%s"/>`+"\n",
					f(x), f(cy-2.25), entry.Color)
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.1"/>`+"\n",
					f(x+6), f(cy+2.25), f(x+6), f(cy+7), entry.Color)
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.1"/>`+"\n",
					f(x+18), f(cy+2.25), f(x+18), f(cy+7), entry.Color)
				textX = x + 30
			case "loop", "skip", "link":
				dashAttr := ""
				if entry.Dash != "" {
					dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, entry.Dash)
				}
				sw := "1.6"
				if entry.Kind == "loop" {
					sw = "1.8"
				} else if entry.Kind == "link" {
					sw = "1.4"
				}
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="%s"%s/>`+"\n",
					f(x), f(cy), f(x+21.5), f(cy), entry.Color, sw, dashAttr)
				pts := fmt.Sprintf("%s,%s %s,%s %s,%s",
					f(x+28), f(cy), f(x+20.5), f(cy-3.8), f(x+20.5), f(cy+3.8))
				fmt.Fprintf(&b, `<polygon points="%s" fill="%s"/>`+"\n", pts, entry.Color)
				textX = x + 34
			}
			fmt.Fprintf(&b, `<text x="%s" y="%s"%s font-size="9.5" fill="%s">%s</text>`+"\n",
				f(textX), f(cy+3.5), ffAttr, th.TextNote, esc(entry.Label))
		}
	}

	b.WriteString("</svg>\n")
	return b.String()
}

func writeDiamond(b *strings.Builder, dm layout.DiamondShape) {
	pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
		f(dm.CX), f(dm.CY-dm.HalfH),
		f(dm.CX+dm.HalfW), f(dm.CY),
		f(dm.CX), f(dm.CY+dm.HalfH),
		f(dm.CX-dm.HalfW), f(dm.CY),
	)
	fmt.Fprintf(b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
		pts, dm.Fill, dm.Stroke)
}

func polyPts(pts []layout.Point) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = fmt.Sprintf("%s,%s", f(p.X), f(p.Y))
	}
	return strings.Join(parts, " ")
}

func f(v float64) string {
	rounded := math.Round(v*100) / 100
	if rounded == 0 {
		return "0"
	}
	s := fmt.Sprintf("%.2f", rounded)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func esc(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return r.Replace(s)
}

func fontAttr(fontFamily string) string {
	if strings.TrimSpace(fontFamily) == "" {
		return ""
	}
	return fmt.Sprintf(` font-family="%s"`, escAttr(fontFamily))
}

func escAttr(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
	)
	return r.Replace(s)
}
