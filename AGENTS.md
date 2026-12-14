# AGENTS.md — drawing-activity-flows

## Mission & Scope
- Single responsibility: compile declarative YAML control flows into pure-vector, overlap-free UML activity diagrams via `actflow`.
- Core deliverables: `actflow` Go CLI (`src/`), `SKILL.md`, `reference/`, `examples/`, bilingual docs, and `actflow` diagrams.
- Source of truth: modify layout/UML lint/SVG rendering in `src/` and syntax guidance in `SKILL.md`; keep `evals/eval-record.json` current.

## Non-Goals (Out of Scope)
- Do not convert SVGs to borderless `.vsd` Visio files (use `using-visio`) or assemble full thesis documents (use `writing-thesis`).
- Do not model non-control-flow graphs such as general network topologies or arbitrary DAG state-transition maps.
- Move extended YAML recipes and edge layout samples to `examples/` or `reference/` instead of bloating `SKILL.md`.

## Engineering & Hygiene Red Lines
- Run `go vet ./...` and `go test -race -count=1 ./...` in `src/` before pushing.
- Run `skill-lint check . --profile oss-skill --git-log --strict` (zero Emoji, zero PII, zero `Co-Authored-By`).
- Never push binaries or machine-local paths; keep `SKILL.md` concise and `PATH`-based.
