# drawing-activity-flows（`actflow`）：寫幾行 YAML，秒出零重疊的發表級 UML 活動圖

[![CI](https://github.com/AcaiHi/drawing-activity-flows/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/drawing-activity-flows/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/drawing-activity-flows)](https://github.com/AcaiHi/drawing-activity-flows/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**繁體中文** | [English](README.en.md)

寫技術文件、系統架構或學術論文的時候，流程圖常常卡在兩難：用 Mermaid 寫很快，但排版很難控、文字偶爾切邊、貼進 Word 或 Visio 常跑版；反過來自己手刻 SVG 雖然漂亮，但只要多插一個步驟，整張圖的座標就得重算一次，一不小心線條就穿過文字。

這個專案同時是一個**原生 Go 單檔 CLI 編譯器（`actflow`）**與 **Agent Skill**，做法很單純：**你只要用宣告式 YAML 把「起點、步驟、分流、決策迴圈、平行分叉、終點」寫清楚，剩下的中文寬度估算、等框對齊、左右折返軌道分流與純向量輸出，全部交給引擎一次算好**。產出的 SVG 不含 `<style>`、`<marker>` 或 `<foreignObject>`，可直接安全匯入 Microsoft Visio，也能轉出高解析 PNG 嵌入文件或網頁。

**目錄**：[它能幫你畫什麼](#它能幫你畫什麼) · [它怎麼運作](#它怎麼運作為什麼保證零重疊) · [實戰演化與實測數據](#實戰演化與實測數據) · [最常用的時機](#最常用的時機) · [下提示的小技巧](#下提示的小技巧) · [進階：自己跑 CLI](#進階自己跑-cli) · [常見問題](#常見問題) · [檔案結構](#檔案結構) · [安裝](#安裝) · [版本演進](CHANGELOG.md)

---

## 它能幫你畫什麼

| 你想做的事 | 直接這樣跟 Agent 說 |
|---|---|
| 畫一張帶重試迴圈的系統流程圖 | 「幫我畫一張 API 請求驗證與快取重試的流程圖，失敗要折返重試，輸出 SVG 和 PNG」 |
| 替 README 畫中英文雙語架構圖 | 「把我們這個專案的資料管線畫成中英文兩版 UML 活動圖，用乾淨無襯線主題」 |
| 畫多階段泳帶與平行管線 | 「畫一張三階段泳帶活動圖，第二階段用 fork/join 跑三條平行分析管線」 |
| 產出適合論文或黑白列印的圖 | 「畫一張論文用的三階段流程圖，改用純白底虛線分組框跟緊湊單行方塊，寬度鎖定 150mm」 |
| 產出可直接嵌進網站繼承字型的 SVG | 「幫我用 `font_family: inherit` 輸出流程圖 SVG，讓網頁直接套用全站字型」 |
| 在產圖前檢查 UML 撰寫規範 | 「幫我跑 `--strict-uml` 檢查這份 YAML 的起終點、跳轉參照、守衛括號跟動詞命名」 |

不用背任何座標或 SVG 語法，平常怎麼跟同事描述流程就怎麼說。Agent 會先把流程寫成 YAML，跑完靜態檢核，再編譯出 SVG 與 2x PNG 並實際檢查畫面。

---

## 它怎麼運作（為什麼保證零重疊）

與其讓 LLM 憑感覺手算 SVG 像素座標，不如把責任切乾淨：**Agent 專心用宣告式 YAML 描述控制流結構，確定性的幾何排版交給原生 Go 編譯器（`actflow`，約 2.89 MB 單一執行檔）**。

下面這張架構圖本身就是由 `actflow` 依 [docs/diagrams/architecture-zh.yaml](docs/diagrams/architecture-zh.yaml) 即時編譯出來的：

![actflow 宣告式 UML 活動圖編譯管線](docs/diagrams/architecture-zh.png)

> 本圖由 `actflow render --theme clean --png --scale 2` 直接編譯，通過 `actflow check --strict-uml`（0 errors, 0 warnings）。另可參考姊妹專案 [AcaiHi/parsing-sessions](https://github.com/AcaiHi/parsing-sessions) 的 README，其雙語架構圖亦由本工具產出（[查看純向量 SVG](docs/diagrams/architecture-zh.svg) · [YAML 流程定義](docs/diagrams/architecture-zh.yaml)）。

### 引擎在背後幫你做好的細節

- **等寬等高與精準 CJK 字寬估算**：內建全形／半形／粗體字寬量測，自動算出整張圖最長標題與副標，讓所有活動方塊維持統一寬高（支援 `compact: true` 縮為 34px 緊湊單行）。
- **多軌道區間著色（Interval Coloring）**：多條左側迴圈折返線、右側條件跳轉線與跨階段 `links` 會自動分配不同槽位，短跨距靠內、長跨距包外，絕不交疊。
- **中英文自動語系切換（`lang: auto | zh | en`）**：自動偵測圖內是否含中文，英文圖自動輸出英文圖例（`Start / End`、`Activity`、`Decision / Merge`、`Fork / Join`、`Loop`）與 `[Yes]`/`[No]` 守衛，無須手動關閉圖例。
- **Visio 安全純淨 SVG 契約**：首個元素固定為實心白底 `<rect>`，所有箭頭皆為顯式 `<polygon>`，每一行文字皆為獨立 `<text>`，零 `<style>`、零 `<marker>`、零 `<foreignObject>`、零 `opacity < 1`，匯入 Visio 或轉檔絕不跑版。

---

## 實戰演化與實測數據

這套工具並非紙上設計，而是實際投入三大場景——學術研究演算法總覽、程式設計教學網站數十題提示流程圖、以及開源專案雙語 README 架構圖——累積超過 **40 個真實對話 session** 的現場回饋後，透過 `/evolving-workflows` 證據驅動流程逐步打磨至 `v1.1.0`（完整脈絡見 [CHANGELOG.md](CHANGELOG.md) 與 [evals/eval-record.json](evals/eval-record.json)）：

| 現場問題與演進項目 | v1.0.0（Baseline） | v1.1.0（Candidate） | 對應驗證 |
|---|---|---|---|
| 英文圖開啟 `legend: true` 與預設守衛 | 硬寫 7 個中文圖例與 `[是]`/`[否]`，英文圖被迫設 `legend: false` | `lang: auto` 自動切換英文圖例、`[Yes]`/`[No]` 守衛與英文字型堆疊 | Issue #1 / PR #2 |
| `--strict-uml` 中文動詞檢核誤報 | 詞表偏窄且重複列入「鎖定」，漏掉「接收、列出、抽取、過濾、移除、擷取、加入」等高頻動詞 | 去重並系統擴充動詞表，12 句實戰步驟 0 誤報，純名詞反例仍精準警示 | Issue #3 / PR #4 |
| `choice` 附掛 `note` 壓到守衛標籤 | `note` 錨點設於菱形邊緣直接壓過 `[是]`/`[否]`，且測試漏檢文字框 | 錨點自動移至分支水平臂外側，`recordBoxes()` 納入 guard text 永鎖防撞 | Issue #3 / PR #4 |
| 外觀客製與跨平台 PNG 渲染 | 僅 3 套寫死泳帶主題，PNG fallback 綁死 Windows Edge | 新增 `compact`、`phase_style: dashed`、`font_family: inherit` 與四層跨平台 PNG 偵測鏈 | Issue #5 / PR #6 |
| 套件覆蓋率與基準量測 | `measure` / `theme` / `template` 覆蓋率皆為 0%，無 Benchmark | 全 7 套件皆納入測試（核心 `layout` 90.1%、`measure` 90.0%、`template` 100%） | Issue #7 / PR #8 |

### 效能基準測試（Go Micro-Benchmarks）

實測環境：Intel Core i7-14700F, Windows amd64, Go 1.24（可於 `src/` 執行 `go test -run '^$' -bench . -benchmem ./internal/render` 重現）：

| Benchmark 項目 | 測試負載 | 單次耗時 | 吞吐量 / 配置 |
|---|---|---|---|
| `BenchmarkBuildAndRenderMinimalSVG` | 簡易流程 YAML 解析＋佈局＋純淨 SVG 輸出 | **93.1 us/op**（0.09 ms） | **46.56 MB/s**（1,354 allocs/op） |
| `BenchmarkBuildAndRenderComplexSVG` | 三階段泳帶＋`choice`＋三軌 `fork/join`＋`decision` 迴圈＋`note`＋跨階段 `links` | **366.5 us/op**（0.37 ms） | **34.91 MB/s**（4,782 allocs/op） |
| `BenchmarkCheckStrictUML` | 複雜三階段流程圖完整靜態與嚴格 UML 驗證 | **7.88 us/op** | 1,986 B/op（59 allocs/op） |
| 編譯後二進位大小（`-ldflags "-s -w"`） | Windows amd64 單一執行檔 | **2.89 MB** | — |

---

## 最常用的時機

### 1. 開源專案 README 雙語架構圖

> 「幫我用 `actflow` 畫中英文兩張專案架構流程圖，用 `--theme clean`，確認 `--strict-uml` 0 警告並產出 2x PNG」

英文圖不需要手動關掉圖例，引擎自動偵測語系切換英文圖例與字型，產出的 2x PNG 在淺色與深色 GitHub 頁面都乾淨清晰。

### 2. 學術報告與論文方法流程圖

> 「畫一張三階段方法總覽圖，用 `thesis` 主題搭配 `--phase-style dashed --compact --width-mm 150`，之後要匯入 Visio」

純白底虛線分組框搭配 34px 單行緊湊方塊，加上物理公釐寬度設定與 Visio 純淨 SVG 契約，直接對應印刷排版需求。

### 3. 網站內嵌流程提示圖

> 「把 `hints/flow.yaml` 用 `--theme clean --font-family inherit` 編譯成 SVG，讓前端頁面繼承全站字型」

不需要再在後端寫正則刪掉 `font-family`，產出的 SVG 原生乾淨可嵌。

---

## 下提示的小技巧

- **直接說出需要的控制結構**：例如「這裡有三條平行管線（fork/join）」「驗證失敗要往左折返重跑」「命中快取直接跳到輸出」。
- **想要緊湊或純白虛線分組就直接講**：「用純白底虛線框（`phase_style: dashed`）跟緊湊單行（`compact: true`）」。
- **提醒 Agent 一定要看 PNG**：產完圖後實際讀取 `.png` 檢查版面，是零溢位交付的最後一道把關。
- **YAML 含 `#` 或特殊符號記得加引號**：如果步驟文字裡有 ` #` 或 `: `，包上雙引號就不會被 YAML 解析器吃掉。

---

## 進階：自己跑 CLI

不透過 Agent 也能直接在終端機獨立執行：

```bash
# 1. 建立起步範本（minimal 或 swimlane）
actflow init flow.yaml --template swimlane

# 2. 靜態與嚴格 UML 驗證（支援 --lang auto|zh|en）
actflow check flow.yaml --strict-uml

# 3. 編譯為純向量 SVG 與 2x 高解析 PNG
actflow render flow.yaml --theme clean --png --scale 2

# 4. 進階外觀覆寫：純白底虛線框＋緊湊單行＋網頁繼承字型＋固定實體寬度
actflow render flow.yaml --theme thesis --phase-style dashed --compact --width-mm 150 --png
actflow render flow.yaml --theme clean --font-family inherit --lang en -o flow-web.svg

# 5. 查看版本
actflow --version
```

完整 YAML 欄位規格、色票鍵名與前測迴圈（while-loop）撰寫技巧請見 [reference/dsl-spec.md](reference/dsl-spec.md) 與 [SKILL.md](SKILL.md)。

---

## 常見問題

**Q：產出的 SVG 可以直接貼進 Microsoft Visio 或 Word 嗎？**
可以。`actflow` 內建嚴格的 SVG 純淨度測試（`assertSVGPurity`），保證白底矩形置頂、零 `<style>`、零 `<marker>`、零 `<foreignObject>`、零 `<tspan>` 與零半透明屬性，匯入 Visio 後每個節點與文字皆可繼續微調編輯。

**Q：執行 `--png` 時一定要裝 Python 嗎？**
不一定。SVG 編譯本身是零依賴的純 Go 執行檔；只有在加 `--png` 時會依序自動偵測：內聯 `python -c` + `pymupdf` → `resvg` → `rsvg-convert` → 系統無頭瀏覽器（Windows Edge/Chrome、macOS Chrome/Edge/Chromium、Linux Chromium/Chrome/Edge），裝有任一項即可成功輸出高解析 PNG。

**Q：如何表達「先檢查條件才進迴圈（while-loop）」？**
`decision` 往回折返自然對應「先做再判斷（do-while）」；要畫「先判斷再進迴圈」，只要在迴圈本體前加一個向前跳轉到迴圈後的 `decision` 節點即可，詳細範例見 [reference/dsl-spec.md](reference/dsl-spec.md)。

**Q：支援哪些作業系統？**
Windows（amd64）、macOS（Apple Silicon arm64 / Intel amd64）與 Linux（amd64）皆可於 [GitHub Releases](https://github.com/AcaiHi/drawing-activity-flows/releases) 直接下載預編譯執行檔，或透過 Go 1.24+ 一條指令編譯。

---

## 檔案結構

```text
drawing-activity-flows/
├── README.md              繁體中文使用與設計說明
├── README.en.md           English documentation
├── CHANGELOG.md           從 v1.0.0 到 v1.1.0 的完整演化與動機紀錄
├── LICENSE                MIT License
├── SKILL.md               給 Agent 載入的核心指令與工作流規範
├── .github/workflows/     自動化 CI（Ubuntu + Windows + 4 平台編譯）與 Release 發佈管線
├── docs/diagrams/         由 actflow 自身編譯的中英文架構流程圖（YAML / SVG / 2x PNG）
├── reference/             完整 YAML DSL 規格、主題色盤與撰寫建議（dsl-spec.md）
├── examples/              三份實戰範例（minimal、dual-pipeline、parallel-fork-join）
├── evals/                 回歸測項（evals.json）與實測證據紀錄（eval-record.json）
└── src/                   純 Go 編譯引擎、幾何防碰撞測試與微基準測試
    ├── cmd/actflow/       CLI 入口與端對端測試
    └── internal/          model / measure / theme / template / layout / render 六大模組
```

---

## 安裝

### 方式一：從 GitHub Releases 下載執行檔並加入 `PATH`（免安裝 Go）

1. 前往 [Releases](https://github.com/AcaiHi/drawing-activity-flows/releases) 下載對應作業系統的二進位檔，重新命名為 `actflow`（Windows 為 `actflow.exe`），放入任一已在系統 `PATH` 中的目錄（例如 Linux/macOS 的 `~/.local/bin` 或 Windows 的 `%USERPROFILE%\bin`），並以 `actflow --version` 確認生效。
2. 將此 skill 放進你的 Agent 技能目錄（例如 `~/.claude/skills/drawing-activity-flows`）：
   ```bash
   git clone https://github.com/AcaiHi/drawing-activity-flows.git ~/.claude/skills/drawing-activity-flows
   ```

### 方式二：從原始碼自行編譯並安裝至 `PATH`（需 Go 1.24+）

```bash
git clone https://github.com/AcaiHi/drawing-activity-flows.git ~/.claude/skills/drawing-activity-flows
cd ~/.claude/skills/drawing-activity-flows/src

# 編譯並安裝至 $(go env GOPATH)/bin（請確認該目錄已加入 PATH）
go install -ldflags "-s -w -X main.version=v1.1.1" ./cmd/actflow

# 選用：執行完整回歸與競態測試
go test -race -cover ./...
```

裝好之後開一個新對話，直接說「幫我把這個流程畫成 UML 活動圖」就能開始用了。
