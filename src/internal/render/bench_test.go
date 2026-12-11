package render_test

import (
	"testing"

	"actflow/internal/layout"
	"actflow/internal/model"
	"actflow/internal/render"
	"actflow/internal/template"
	"actflow/internal/theme"
)

const complexBenchYAML = `
title: Multi-Stage Parallel & Nested Workflow Benchmark
theme: clean
lang: en
legend: true
phases:
  - id: p1
    title: "Stage 1: Ingestion & Validation"
    subtitle: "Schema check and routing"
    color: slate
    nodes:
      - type: start
        id: start
      - type: step
        id: load
        label: Load input batch and validate schema
        sub: Reject malformed payloads early
        note:
          side: right
          text: "Fail-fast guard\navoids downstream waste"
      - type: choice
        id: route
        label: Full suite mode?
        branches:
          - guard: "[Yes]"
            nodes:
              - type: step
                id: full_plan
                label: Expand full verification matrix
                color: blue
          - guard: "[No]"
            nodes:
              - type: step
                id: fast_plan
                label: Select high-signal smoke subset
                color: teal
  - id: p2
    title: "Stage 2: Parallel Execution"
    subtitle: "Three concurrent pipelines"
    color: teal
    nodes:
      - type: fork
        id: par
        label: Dispatch parallel pipelines
        branches:
          - label: Unit
            nodes:
              - type: step
                id: unit
                label: Run unit tests with race detector
                color: teal
          - label: Integration
            nodes:
              - type: step
                id: integ
                label: Run end-to-end verification
                color: blue
          - label: Benchmark
            nodes:
              - type: step
                id: bench
                label: Run micro-benchmarks
                color: amber
  - id: p3
    title: "Stage 3: Aggregation & Release"
    color: charcoal
    nodes:
      - type: step
        id: agg
        label: Aggregate cross-pipeline metrics
      - type: decision
        id: gate
        label: All quality gates passed?
        goto: par
        rail: left
        rail_label: Retry failed pipeline
      - type: step
        id: ship
        label: Publish release artifacts
      - type: end
        id: end
links:
  - from: ship
    to: load
    rail: right
    style: dashed
    color: slate
    label: Archive baseline for next run
`

func BenchmarkBuildAndRenderMinimalSVG(b *testing.B) {
	raw, err := template.Get("minimal")
	if err != nil {
		b.Fatal(err)
	}
	data := []byte(raw)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d, err := model.ParseYAML(data)
		if err != nil {
			b.Fatal(err)
		}
		th, _ := theme.Get(d.Theme)
		sc, err := layout.Build(d, th)
		if err != nil {
			b.Fatal(err)
		}
		svg := render.ToSVG(sc)
		b.SetBytes(int64(len(svg)))
	}
}

func BenchmarkBuildAndRenderComplexSVG(b *testing.B) {
	data := []byte(complexBenchYAML)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d, err := model.ParseYAML(data)
		if err != nil {
			b.Fatal(err)
		}
		th, _ := theme.Get(d.Theme)
		sc, err := layout.Build(d, th)
		if err != nil {
			b.Fatal(err)
		}
		svg := render.ToSVG(sc)
		b.SetBytes(int64(len(svg)))
	}
}

func BenchmarkCheckStrictUML(b *testing.B) {
	d, err := model.ParseYAML([]byte(complexBenchYAML))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res := model.Check(d, true)
		if !res.OK() {
			b.Fatal("unexpected check error")
		}
	}
}
