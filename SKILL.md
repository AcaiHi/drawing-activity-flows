---
name: drawing-activity-flows
description: 使用內建 Go 工具 actflow 將宣告式 YAML 流程定義編譯為純向量、無重疊且可匯入 Visio 的 UML 活動圖 SVG 與高解析度 PNG，支援階段泳帶（swimband）、條件分流（choice）、單軸決策迴圈（decision）、平行分叉／匯合（fork/join）、側邊註記與跨階段連線。當使用者要求繪製「流程圖」「活動圖」「泳道圖」「泳帶圖」「畫流程」「fork/join」「actflow」「activity diagram」「flowchart」，或要將演算法與系統工作流程視覺化為發表級圖表時使用。邊界：SVG 轉無邊界 Visio .vsd 使用 using-visio；碩士論文 Word 與 PDF 組裝使用 writing-thesis；非控制流結構（例如 DAG 狀態轉移圖或網路拓樸圖）不在本技能範圍內。
---

# 繪製 UML 活動圖與流程圖

以宣告式 YAML 描述控制流，由原生編譯的 `bin/actflow.exe` 自動排版並產出純向量、零重疊、可安全匯入 Visio 的 UML 活動圖（SVG 與 PNG）。`$SKILL` 指本檔所在目錄；`bin/actflow.exe` 直接執行即可，無需讀取其原始碼。

## 依賴說明

- **SVG 產出**：`$SKILL/bin/actflow.exe` 為原生 Go 執行檔，零執行期依賴。
- **PNG 產出（`--png`）**：需本機 Python 並安裝 `pymupdf`（`pip install pymupdf`）；若未安裝則自動退回 Microsoft Edge 無頭模式。兩者皆不可用時會回傳非零結束碼與明確錯誤訊息。

## 快速上手

```bash
# 1. 建立起步範本（--template 支援 minimal 或 swimlane）
$SKILL/bin/actflow.exe init flow.yaml --template swimlane

# 2. 靜態檢查 YAML 語法、節點參照與 UML 撰寫規範
$SKILL/bin/actflow.exe check flow.yaml --strict-uml

# 3. 產出純向量 SVG 與高解析度 PNG，並於系統開啟預覽
$SKILL/bin/actflow.exe render flow.yaml --png --open
```

## 工作流程

複製此清單並逐項完成：

```text
- [ ] 1. 釐清階段與控制結構，撰寫流程 YAML（或以 init 產生骨架）
- [ ] 2. 執行靜態驗證：actflow.exe check <file.yaml> --strict-uml
- [ ] 3. 輸出圖檔：actflow.exe render <file.yaml> --png
- [ ] 4. 實際檢視產出的 PNG，確認無文字溢位、遮擋或軌道衝突
- [ ] 5. 若驗證失敗或視覺有瑕疵，修正 YAML 並重跑第 2 至 4 步，通過才交付
```

1. **撰寫 YAML**：先決定是否需要階段泳帶（`phases`）；簡易流程可直接寫在頂層 `nodes`。完整欄位查閱 [reference/dsl-spec.md](reference/dsl-spec.md)。
2. **靜態驗證**：執行 `$SKILL/bin/actflow.exe check <file.yaml> --strict-uml`。有任何錯誤或未解決的命名警告，先修正 YAML 再重跑，**驗證通過才能進入產圖**。
3. **產出圖檔**：執行 `$SKILL/bin/actflow.exe render <file.yaml> --png`（預設主題為 `thesis`；需要現代無襯線風格加 `--theme clean`，黑白列印加 `--theme bw`，論文固定實體寬度加 `--width-mm 150`）。
4. **視覺檢核**：實際讀取或開啟生成的 `.png` 逐區確認：所有活動方塊等寬等高、決策與分流守衛可讀、左右折返軌道不穿越文字、側邊註記位置乾淨。
5. **交付**：確認無誤後交付 `.svg` 與 `.png` 路徑；若使用者需要無邊界 Visio `.vsd`，改交由 `using-visio` 轉換。

## 語法速查表

### 六種核心 UML 節點（`type`）

| 節點 `type` | 圖示與語意 | 關鍵欄位 |
|---|---|---|
| `start` | 起點（實心黑圓） | `id`（選填） |
| `end` | 終點（雙圈靶心圓） | `id`（選填） |
| `step` | 活動步驟（全圖統一寬高的圓角矩形） | `id`、`label`（動詞開頭）、`sub`、`color`、`fill`、`note` |
| `choice` | 選擇分流（菱形分出 2–3 條垂直分支） | `id`、`label`、`merge`（預設 `true`）、`branches[{guard, nodes}]` |
| `decision` | 條件決策（單軸菱形，支線走左／右軌道） | `id`、`label`、`pass_guard`、`branch_guard`、`goto`、`rail`、`rail_label` |
| `fork` | 平行分叉／匯合（上下粗黑同步橫條） | `id`、`label`、`branches[{label, nodes}]`（2–4 條平行軌道） |

### 兩種選用視覺元素

- **`phases`（階段泳帶）**：以淡色底帶、左側 4px 色條、水平分隔線與左上標題分群節點；與頂層 `nodes` 擇一使用。
- **`note` 與 `links`（側邊註記與跨階段連線）**：在 `step` 內設定 `note: {side: left|right, text: "..."}` 加上弧線標註；在頂層設定 `links` 繪製跨階段外軌連線，自動錯開決策軌道避免重疊。

## 繪圖規範

- 每個 `step` 的 `label` 一律以動作動詞開頭（如「建立」「執行」「更新」「輸出」），維持概念層次描述，避免把長數學式塞進方塊。
- 守衛條件一律以方括號包覆（如 `[是]`、`[否]`、`[否：軌 A]`），確保 `--strict-uml` 檢查通過。
- 產出的 SVG 內建白底矩形置頂，且不含 `<style>`、`<marker>`、`<foreignObject>`、漸層與半透明屬性，可直接安全匯入 Visio。

## 進階參考與範例

- **完整 YAML 規格、主題色盤與排版建議**：[reference/dsl-spec.md](reference/dsl-spec.md)
- **最簡流程範例（無泳帶、`clean` 主題）**：[examples/minimal.yaml](examples/minimal.yaml)
- **雙軌演算法三階段泳帶範例（`thesis` 主題）**：[examples/dual-pipeline.yaml](examples/dual-pipeline.yaml)
- **平行分叉／匯合與跨階段連線範例**：[examples/parallel-fork-join.yaml](examples/parallel-fork-join.yaml)
