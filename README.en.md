# drawing-activity-flows (`actflow`): Declarative YAML to Zero-Overlap UML Activity Diagrams

[![CI](https://github.com/AcaiHi/drawing-activity-flows/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/drawing-activity-flows/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/drawing-activity-flows)](https://github.com/AcaiHi/drawing-activity-flows/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

[繁體中文](README.md) | **English**

Drawing architecture or algorithm flowcharts usually traps you between two extremes: Mermaid is fast to write but hard to control for print or Visio imports, while hand-crafted SVGs look sharp until inserting a single step forces you to recalculate every coordinate by hand.

`drawing-activity-flows` is a **native Go CLI compiler (`actflow`)** and **Agent Skill** built around a clean separation of concerns: **describe control flow in declarative YAML (`start`, `step`, `choice`, `decision`, `fork/join`, `end`, `phases`, `note`, `links`), and let the deterministic Go layout engine handle CJK/Latin text measurement, uniform box sizing, multi-rail slot routing, and pure Visio-safe SVG emission**.

**Contents**: [What It Can Draw](#what-it-can-draw) · [How It Works](#how-it-works) · [Evidence-Driven Evolution & Benchmarks](#evidence-driven-evolution--benchmarks) · [CLI Quick Reference](#cli-quick-reference) · [FAQ](#faq) · [Project Layout](#project-layout) · [Installation](#installation) · [Changelog](CHANGELOG.md)

---

## What It Can Draw

| Goal | Ask your agent naturally |
|---|---|
| Flowchart with retry loop | "Draw an API validation and cache retry flowchart with a loopback rail, and export SVG + PNG." |
| Bilingual README diagrams | "Compile Chinese and English UML architecture diagrams for this repo using the clean theme." |
| Multi-stage swimbands & fork/join | "Create a 3-stage swimband activity diagram with 3 parallel pipelines in Stage 2." |
| Print / thesis ready layout | "Render a compact 3-stage diagram with dashed white group frames and a fixed 150mm physical width." |
| Web-embedded SVG | "Compile this workflow with `font_family: inherit` so our docs site applies its own typography." |
| Strict UML linting | "Run `--strict-uml` to check start/end nodes, goto targets, bracketed guards, and verb-led step labels." |

---

## How It Works

Instead of asking an LLM to eyeball raw SVG pixel coordinates, `actflow` compiles declarative YAML through a deterministic Go pipeline (~2.89 MB static binary, single pure-Go dependency `gopkg.in/yaml.v3`).

The diagram below was compiled directly by `actflow` from [docs/diagrams/architecture-en.yaml](docs/diagrams/architecture-en.yaml):

![actflow Declarative UML Activity Diagram Compiler](docs/diagrams/architecture-en.png)

> Compiled via `actflow render --theme clean --png --scale 2` with `actflow check --strict-uml` passing at 0 errors and 0 warnings ([Vector SVG](docs/diagrams/architecture-en.svg) · [YAML Spec](docs/diagrams/architecture-en.yaml)). Also used to compile the bilingual architecture diagrams in [AcaiHi/parsing-sessions](https://github.com/AcaiHi/parsing-sessions).

### Engine Guarantees
- **Uniform activity boxes & CJK/Latin width metrics**: calculates widths across mixed CJK/ASCII labels and subtitles so every `step` box shares identical dimensions (or 34px single-line height with `compact: true`).
- **Interval-colored multi-rail routing**: overlapping left loops, right skips, and cross-phase `links` receive strictly distinct horizontal slots (shorter spans inside, longer spans outside) with rounded orthogonal corners.
- **Auto-detected bilingual legends & guards (`lang: auto | zh | en`)**: automatically detects CJK vs. English text and emits matching legends (`Start / End`, `Activity`, `Decision / Merge`, `Fork / Join`, `Loop`), default decision guards (`[Yes]`/`[No]` vs `[是]`/`[否]`), and English-friendly font stacks.
- **Visio-safe pure SVG contract**: always opens with a solid white background `<rect>`, draws arrowheads as explicit `<polygon>` elements, and emits zero `<style>`, `<marker>`, `<foreignObject>`, `<tspan>`, gradients, or `opacity < 1`.

---

## Evidence-Driven Evolution & Benchmarks

`actflow` has been battle-tested across academic algorithm diagrams, dozens of interactive coding-platform hint flowcharts, and bilingual open-source READMEs across **40+ real agent sessions**. For `v1.1.0`, every production friction point was locked behind Red -> Green unit/layout tests and shipped via focused Issues and PRs (see [CHANGELOG.md](CHANGELOG.md) and [evals/eval-record.json](evals/eval-record.json)):

| Area | v1.0.0 (Baseline) | v1.1.0 (Candidate) | Shipped In |
|---|---|---|---|
| English legends & default guards | Hardcoded 7 Chinese legend labels and `[是]`/`[否]` guards | `lang: auto\|zh\|en` switches legends, guards, and font stacks automatically | Issue #1 / PR #2 |
| `--strict-uml` Chinese verb lint | Narrow whitelist with duplicate entry missed high-frequency verbs | Deduplicated & expanded verb coverage (12 real verbs pass, noun phrases still warned) | Issue #3 / PR #4 |
| `choice` node with `note` callout | Note anchor overlapped `[Yes]`/`[No]` guard labels and bypassed bbox checks | Anchors outside branch horizontal arms; `recordBoxes()` enforces guard-text clearance | Issue #3 / PR #4 |
| Styling & cross-platform PNG | Fixed swimbands only; PNG fallback limited to Windows Edge | Added `compact`, `phase_style: dashed`, `font_family: inherit`, and 4-tier cross-platform PNG chain | Issue #5 / PR #6 |
| Test coverage & benchmarks | `measure`, `theme`, `template` at 0% coverage; no benchmarks | All 7 packages tested (`layout` 90.1%, `measure` 90.0%, `template` 100%) + micro-benchmarks | Issue #7 / PR #8 |

### Micro-Benchmarks

Measured on Intel Core i7-14700F (Windows amd64, Go 1.24). Reproduce via `cd src && go test -run '^$' -bench . -benchmem ./internal/render`:

| Benchmark | Workload | Latency | Throughput / Allocs |
|---|---|---|---|
| `BenchmarkBuildAndRenderMinimalSVG` | Minimal YAML parse + layout + Visio-safe SVG emit | **93.1 us/op** (0.09 ms) | **46.56 MB/s** (1,354 allocs/op) |
| `BenchmarkBuildAndRenderComplexSVG` | 3-stage swimband + `choice` + 3-way `fork/join` + loop + `note` + `links` | **366.5 us/op** (0.37 ms) | **34.91 MB/s** (4,782 allocs/op) |
| `BenchmarkCheckStrictUML` | Full structural & strict-UML static check on complex diagram | **7.88 us/op** | 1,986 B/op (59 allocs/op) |
| Stripped binary size (`-ldflags "-s -w"`) | Single Windows amd64 executable | **2.89 MB** | — |

---

## CLI Quick Reference

```bash
# 1. Scaffold a starter YAML template (minimal or swimlane)
actflow init flow.yaml --template swimlane

# 2. Run static validation + strict UML conventions
actflow check flow.yaml --strict-uml [--lang auto|zh|en]

# 3. Compile pure vector SVG + 2x high-DPI PNG
actflow render flow.yaml --theme clean --png --scale 2

# 4. Customize framing, density, typography, or physical print width
actflow render flow.yaml --theme thesis --phase-style dashed --compact --width-mm 150 --png
actflow render flow.yaml --theme clean --font-family inherit --lang en -o flow-web.svg

# 5. Version info
actflow --version
```

See [reference/dsl-spec.md](reference/dsl-spec.md) and [SKILL.md](SKILL.md) for the complete YAML schema, color palettes, and authoring tips (including pre-test while-loop patterns and YAML quoting rules).

---

## FAQ

**Q: Can I import the generated SVG into Microsoft Visio without broken arrows or clipped text?**
Yes. Every release runs automated `assertSVGPurity` checks guaranteeing a solid white background `<rect>` first, explicit `<polygon>` arrowheads, single-line `<text>` nodes, and zero CSS `<style>`, `<marker>`, `<foreignObject>`, `<tspan>`, or semi-transparent attributes.

**Q: Does `--png` require Python?**
SVG compilation requires zero external dependencies. When `--png` is requested, `actflow` automatically probes four cross-platform backends in order: inline `python -c` + `pymupdf` -> `resvg` -> `rsvg-convert` -> headless Chromium/Chrome/Edge (Windows, macOS, and Linux).

**Q: Which platforms are supported?**
Prebuilt binaries for Windows (`amd64`), macOS (`arm64` / `amd64`), and Linux (`amd64`) are published on [GitHub Releases](https://github.com/AcaiHi/drawing-activity-flows/releases) with SHA-256 `checksums.txt`.

---

## Project Layout

```text
drawing-activity-flows/
├── README.md              Traditional Chinese guide
├── README.en.md           English guide (this file)
├── CHANGELOG.md           Full evolution history (v1.0.0 -> v1.1.0)
├── LICENSE                MIT License
├── SKILL.md               Agent skill definition & quick workflow
├── .github/workflows/     CI (Ubuntu + Windows + 4-target build) & automated Releases
├── docs/diagrams/         Bilingual architecture diagrams compiled by actflow (YAML / SVG / 2x PNG)
├── reference/             Full YAML DSL specification & palette guide (dsl-spec.md)
├── examples/              Production examples (minimal, dual-pipeline, parallel-fork-join)
├── evals/                 Regression scenarios (evals.json) & archived eval records (eval-record.json)
└── src/                   Pure-Go compiler, geometric overlap tests & micro-benchmarks
    ├── cmd/actflow/       CLI entrypoint & end-to-end workflow tests
    └── internal/          model / measure / theme / template / layout / render packages
```

---

## Installation

### Option 1: Prebuilt Binary on `PATH` from GitHub Releases (No Go Required)

1. Download the binary for your OS/arch from [GitHub Releases](https://github.com/AcaiHi/drawing-activity-flows/releases), rename it to `actflow` (`actflow.exe` on Windows), place it in a directory on your `PATH` (such as `~/.local/bin` on macOS/Linux or `%USERPROFILE%\bin` on Windows), and verify with `actflow --version`.
2. Clone the skill into your agent skills directory:
   ```bash
   git clone https://github.com/AcaiHi/drawing-activity-flows.git ~/.claude/skills/drawing-activity-flows
   ```

### Option 2: Install from Source into `PATH` (Go 1.24+)

```bash
git clone https://github.com/AcaiHi/drawing-activity-flows.git ~/.claude/skills/drawing-activity-flows
cd ~/.claude/skills/drawing-activity-flows/src

# Installs `actflow` into $(go env GOPATH)/bin (ensure it is on your PATH)
go install -ldflags "-s -w -X main.version=v1.1.1" ./cmd/actflow

# Optional: run full test suite with race detector
go test -race -cover ./...
```
