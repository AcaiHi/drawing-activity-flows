---
name: drawing-activity-flows
description: 使用內建 Go 工具 actflow 將宣告式 YAML 流程定義編譯為純向量、無重疊且可匯入 Visio 的 UML 活動圖 SVG 與高解析度 PNG，支援雙語圖例（lang: auto|zh|en）、階段泳帶與虛線群組框（band|dashed）、緊湊單行模式（compact）、條件分流（choice）、單軸決策迴圈（decision）、平行分叉／匯合（fork/join）、側邊註記與跨階段連線。當使用者要求繪製「流程圖」「活動圖」「泳道圖」「泳帶圖」「畫流程」「fork/join」「actflow」「activity diagram」「flowchart」，或要將演算法與系統工作流程視覺化為發表級圖表時使用。邊界：SVG 轉無邊界 Visio .vsd 使用 using-visio；碩士論文 Word 與 PDF 組裝使用 writing-thesis；非控制流結構（例如 DAG 狀態轉移圖或網路拓樸圖）不在本技能範圍內。
---

# 繪製 UML 活動圖與流程圖（`actflow`）

以宣告式 YAML 描述控制流，由原生編譯的 Go 單檔執行檔 `actflow` 自動排版並產出純向量、零重疊、可安全匯入 Visio 的 UML 活動圖（SVG 與高解析 PNG）。直接執行執行檔即可，無需讀取原始碼。

## 執行檔位置（勿用相對路徑 `bin/actflow.exe`）

代理人的工作目錄通常位於專案根目錄而非本技能目錄，請一律使用完整路徑呼叫：
- **PowerShell (Windows)**：`$EXE = "$HOME\.agents-hub\skills\drawing-activity-flows\bin\actflow.exe"`（若未安裝 `.agents-hub`，改用 `"$HOME\.claude\skills\drawing-activity-flows\bin\actflow.exe"`）
- **Bash / macOS / Linux**：`EXE="$HOME/.claude/skills/drawing-activity-flows/bin/actflow"`

若本機尚無編譯檔，於本技能 `src/` 目錄執行 `go build -ldflags "-s -w" -o ../bin/actflow ./cmd/actflow`（Windows 為 `../bin/actflow.exe`）。

## 依賴說明

- **SVG 產出**：原生 Go 執行檔，零執行期依賴。
- **PNG 產出（`--png`）**：跨平台依序自動偵測 `python -c` + `pymupdf`（`pip install pymupdf`）→ `resvg` → `rsvg-convert` → 系統無頭瀏覽器（Windows Edge/Chrome、macOS Chrome/Edge/Chromium、Linux Chromium/Chrome/Edge）。皆不可用時回傳非零結束碼與安裝指引。

## 快速上手

```powershell
# 1. 建立起步範本（--template 支援 minimal 或 swimlane）
& $EXE init flow.yaml --template swimlane

# 2. 靜態檢查 YAML 語法、節點參照與 UML 撰寫規範
& $EXE check flow.yaml --strict-uml

# 3. 產出純向量 SVG 與 2x 高解析度 PNG
& $EXE render flow.yaml --theme clean --png --scale 2

# 4. 查看版本
& $EXE --version
```

## 工作流程

複製此清單並逐項完成：

```text
- [ ] 1. 釐清階段與控制結構，撰寫流程 YAML（或以 init 產生骨架）
- [ ] 2. 執行靜態驗證：actflow check <file.yaml> --strict-uml
- [ ] 3. 輸出圖檔：actflow render <file.yaml> --png
- [ ] 4. 實際檢視產出的 PNG，確認無文字溢位、遮擋或軌道衝突
- [ ] 5. 若驗證失敗或視覺有瑕疵，修正 YAML 並重跑第 2 至 4 步，通過才交付
```

1. **撰寫 YAML**：有分階段時用 `phases`，簡易流程直接寫頂層 `nodes`；英文圖無須關閉圖例，預設 `lang: auto` 會自動偵測語系切換英文圖例與 `[Yes]`/`[No]` 守衛。完整欄位見 [reference/dsl-spec.md](reference/dsl-spec.md)。
2. **靜態驗證**：執行 `actflow check <file.yaml> --strict-uml`，0 錯誤且無合理警告才進入產圖。
3. **產出圖檔**：執行 `actflow render <file.yaml> --png`（預設主題 `thesis`；工程／文件用 `--theme clean`；黑白列印用 `--theme bw`；純白底虛線分組加 `--phase-style dashed`；單行緊湊方塊加 `--compact`；網頁繼承字型加 `--font-family inherit`；論文固定實體寬度加 `--width-mm 150`）。
4. **視覺檢核**：實際讀取或開啟生成的 `.png` 逐區確認：活動方塊等寬等高、決策與分流守衛可讀、左右折返軌道不穿越文字、側邊註記位置乾淨。
5. **交付**：確認無誤後交付 `.svg` 與 `.png` 路徑；若需無邊界 Visio `.vsd`，改交由 `using-visio` 轉換。

## 語法速查表

### 六種核心 UML 節點（`type`）

| 節點 `type` | 圖示與語意 | 關鍵欄位 |
|---|---|---|
| `start` | 起點（實心黑圓） | `id`（選填） |
| `end` | 終點（雙圈靶心圓） | `id`（選填） |
| `step` | 活動步驟（全圖統一寬高的圓角矩形） | `id`、`label`（動詞開頭）、`sub`、`color`、`fill`、`note` |
| `choice` | 選擇分流（菱形分出 2–3 條垂直分支） | `id`、`label`、`merge`（預設 `true`）、`branches[{guard, nodes}]`、`note` |
| `decision` | 條件決策（單軸菱形，支線走左／右軌道） | `id`、`label`、`pass_guard`、`branch_guard`、`goto`、`rail`、`rail_label` |
| `fork` | 平行分叉／匯合（上下粗黑同步橫條） | `id`、`label`、`branches[{label, nodes}]`（2–4 條平行軌道） |

### 選用外觀與輔助元素

- **`phases`（階段分組）**：預設為淡色泳帶（`phase_style: band`），可切換為純白底圓角虛線框（`phase_style: dashed`）；與頂層 `nodes` 擇一使用。
- **`lang` / `compact` / `font_family`**：`lang: auto|zh|en` 自動切換中英文圖例與預設守衛；`compact: true` 將單行活動方塊縮扁為 34px；`font_family: inherit` 省略 SVG 內嵌字型屬性以利網頁嵌入。
- **`note` 與 `links`**：在節點內設定 `note: {side: left|right, text: "..."}` 加上貝茲弧線標註（`choice` 註記會自動錨定於分支臂外側，避免壓到守衛標籤）；頂層 `links` 繪製跨階段外軌連線。

## 繪圖規範與常見避坑

- 每個 `step` 的 `label` 一律以動作動詞開頭（中英文皆可），維持概念層次描述，避免把長數學式塞進方塊。
- 守衛條件一律以方括號包覆（如 `[是]`、`[否]`、`[Yes]`、`[No]`），確保 `--strict-uml` 檢查通過。
- **YAML 引號規則**：`label`、`sub` 或 `title` 若包含 ` #`、`: ` 或以 `[`、`{`、`*` 開頭，務必以雙引號包覆，避免被 YAML 解析器當成註解或語法符號。
- **前測迴圈（while-loop）寫法**：`decision` 自然對應「先執行再判斷」；若需表達「先檢查條件才進迴圈」，在迴圈本體前加一個向前跳轉至迴圈後的 `decision` 節點即可。
- 產出的 SVG 內建白底矩形置頂，且不含 `<style>`、`<marker>`、`<foreignObject>`、漸層與半透明屬性，可直接安全匯入 Visio。

## 進階參考與範例

- **完整 YAML 規格、主題色盤與排版建議**：[reference/dsl-spec.md](reference/dsl-spec.md)
- **最簡流程範例（無泳帶、`clean` 主題）**：[examples/minimal.yaml](examples/minimal.yaml)
- **雙軌演算法三階段泳帶範例（`thesis` 主題）**：[examples/dual-pipeline.yaml](examples/dual-pipeline.yaml)
- **平行分叉／匯合與跨階段連線範例**：[examples/parallel-fork-join.yaml](examples/parallel-fork-join.yaml)
