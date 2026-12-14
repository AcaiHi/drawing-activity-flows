# Changelog

本檔案記錄 `drawing-activity-flows`（`actflow`）從 2026-11-25 誕生為原生 Go UML 活動圖編譯引擎，歷經多專案實戰取證後於 `v1.1.0` 完成雙語化、防碰撞強化、彈性外觀選項與跨平台發佈管線的完整演進歷程。

---

## [1.1.1] - 2026-12-14

接入跨倉庫靜態品質守門員 `AcaiHi/skill-ci`（`skill-hygiene.yml@v1`）並消除技能文件本機路徑耦合（#11）。

### Changed
- **CI 接入 `hygiene` 品質閘道**：於 `.github/workflows/ci.yml` 新增獨立 `hygiene` job，對每次 push 與 PR 自動執行開源 Skill 衛生檢查。
- **跨平台 `PATH` 命令契約**：移除 `SKILL.md` 與 `README.md` 中的 `$EXE` 與個人技能中樞路徑探測樣板，改以 `actflow` 直接呼叫，並於 `README.md` / `README.en.md` 補齊 `go install` 與加入 `PATH` 標準安裝指南。

---

## [1.1.0] - 2026-12-11

透過 `/evolving-workflows` 盤點跨專案 41 個真實使用 session（涵蓋學術論文演算法圖、程式教學網站數十題流程提示圖、開源專案雙語架構圖），將現場捕獲的 5 類高訊號缺陷與需求拆分為獨立 Issue 與 PR，全數經 Red → Green 回歸測試與 CI 綠燈驗證後合併（#1–#10）。

### 為什麼這樣改
- 繪製英文架構圖時開啟 `legend: true`，底部圖例仍硬寫中文（`初始／終止`、`活動節點` 等）且 `decision` 預設守衛亦硬寫 `[是]`/`[否]`，導致英文圖被迫手動關圖例（#1）。
- `--strict-uml` 的中文動詞白名單偏窄且重複列入「鎖定」，漏掉大量實戰動詞（`接收`、`列出`、`抽取`、`過濾`、`移除`、`擷取`、`加入`、`往`、`看`、`把`、`猜`、`讓`），促使下游專案被迫棄用 `--strict-uml`（#3）。
- 在 `choice` 節點附掛 `note` 時，錨點原落在菱形邊緣而非水平分支臂外側，導致弧線與註記文字壓過 `[是]`/`[否]` 守衛標籤，且既有幾何測試未涵蓋 guard text bbox 而漏抓（#3）。
- 論文與網頁嵌入場景需要「純白底虛線分組框」、「緊湊單行方塊」與「省略 `font-family` 繼承網頁字型」，同時原有 PNG fallback 僅支援 Windows Edge，無法在 Linux/macOS 優雅運作（#5）。
- 既有三個內部套件（`measure`、`theme`、`template`）覆蓋率為 0%、缺乏可重跑 Benchmark，且文件尚未記載 while-loop 表達法與 YAML ` #` 引號規則（#7）。

### Fixed
- **雙語／自動語系圖例與守衛預設（#1 / PR #2）**：新增頂層 `lang: auto | zh | en` 與 CLI `--lang` 旗標；`auto` 依內文 CJK 偵測自動切換英文圖例（`Start / End`、`Activity`、`Decision / Merge`、`Fork / Join`、`Loop`、`Conditional Jump`、`Cross-Phase Link`）、英文預設守衛（`[Yes]`/`[No]`）與英文優先字型堆疊；同步將 SVG 內部 XML 註解標準化為英文，確保英文圖輸出零中文殘留。
- **`--strict-uml` 中文動詞檢核強化（#3 / PR #4）**：移除 `cjkVerbPrefixes` 中重複的「鎖定」，系統補齊 100+ 個實戰高頻中文動詞前綴，使 12 句真實歷史誤報步驟全數通過，同時保留對純名詞短語（如「資料處理模組」「演算法狀態」）的準確警示。
- **`choice` 附掛 `note` 防碰撞修復（#3 / PR #4）**：於 `PlacedNode` 記錄 `ChoiceArmLeftX` / `ChoiceArmRightX`，將 `choice` 的側邊註記錨點外移至分支水平臂外側，並將所有 `guard` 文字框納入 `recordBoxes()`，讓 `assertNoBoxOverlap()` 永久鎖死文字碰撞不回歸。

### Added
- **彈性版面與字型客製選項（#5 / PR #6）**：新增 `compact` / `--compact`（34px 單行緊湊活動方塊）、`phase_style: band | dashed` / `--phase-style`（支援純白底圓角虛線群組框 `7,4`）與 `font_family` / `--font-family`（支援自訂字型或 `inherit` 省略 SVG `font-family` 屬性）。
- **四層跨平台 PNG 渲染偵測鏈（#5 / PR #6）**：`internal/render/png.go` 依序探測內聯 `python -c` + `pymupdf` → `resvg` → `rsvg-convert` → OS 專屬無頭瀏覽器（Windows Edge/Chrome、macOS Chrome/Edge/Chromium、Linux Chromium/Chrome/Edge）。
- **自動化版號注入（#5 / PR #6）**：將 `cmd/actflow/main.go` 的 `version` 改為 `var`，配合 GitHub Actions Release 以 `-ldflags "-s -w -X main.version=${TAG}"` 自動注入版號。
- **完整測試覆蓋與微基準測試（#7 / PR #8）**：補齊 `internal/measure`（90.0%）、`internal/theme`（86.9%）、`internal/template`（100.0%）單元測試與 `src/internal/render/bench_test.go`（最小圖 93.1 us/op、複雜三階段圖 366.5 us/op、嚴格驗證 7.88 us/op）。
- **雙語文件、自家架構圖與評測歸檔（#9 / PR #10）**：以新版 `actflow --theme clean --strict-uml`（0 warnings）繪製中英文雙版架構圖（`docs/diagrams/architecture-{zh,en}.{yaml,svg,png}`），新增親切場景導向 `README.md`、`README.en.md`、`CHANGELOG.md` 與 `evals/eval-record.json`。

### Changed
- 更新 `SKILL.md` 與 `reference/dsl-spec.md`：補齊跨平台完整執行檔路徑、新選項說明、前測迴圈（while-loop）前置 `decision` 模式與 YAML ` #` 引號規則，並剝離單一專案專屬視覺段落以維持通用平台層純淨度。

---

## [1.0.0] - 2026-11-25

首次發佈：針對「Mermaid 版面難控且不適合 Visio、手刻 SVG 改一節點就要重算全部座標」的核心痛點，以純 Go 建置宣告式 UML 活動圖編譯引擎與跨平台 Agent Skill。

### Added
- 實作原生 Go CLI `actflow`（`init`、`check`、`render` 三大子命令，零執行期依賴），支援 6 種 UML 節點（`start`、`end`、`step`、`choice`、`decision`、`fork`）、`phases` 階段泳帶、貝茲曲線側邊 `note` 與跨階段 `links`。
- 實作 CJK 感知字寬計算、全圖等寬等高步驟方塊、多軌道區間著色分流與長階段標題防碰撞機制（含回歸測試 `TestPhaseHeaderNeverCollidesWithForkOrEntryDiamond`）。
- 內建 `thesis`、`clean`、`bw` 三套視覺主題與 `--width-mm` 物理公釐尺寸輸出，並透過 `assertSVGPurity` 強制保證純呈現屬性 Visio 安全 SVG 輸出。
- 建立 MIT `LICENSE`、`.github/workflows/ci.yml`（Ubuntu + Windows 跑 `go vet` / `go test -race` 與四平台交叉編譯）及 `.github/workflows/release.yml` 自動化跨平台發佈管線。
