# actflow YAML DSL 完整規格

## 目錄

- [頂層欄位](#頂層欄位)
- [階段泳帶（phases）](#階段泳帶phases)
- [節點類型（nodes）](#節點類型nodes)
- [側邊註記（note）](#側邊註記note)
- [跨階段連線（links）](#跨階段連線links)
- [內建主題與莫蘭迪色盤](#內建主題與莫蘭迪色盤)
- [CLI 指令與旗標](#cli-指令與旗標)
- [視覺衛生與撰寫建議](#視覺衛生與撰寫建議)

## 頂層欄位

一份 `actflow` 流程定義檔為 UTF-8 編碼的 YAML。`phases` 與 `nodes` 二擇一使用：有分階段泳帶時寫 `phases`，單段簡易流程直接寫 `nodes`。

| 欄位 | 型別 | 預設值 | 說明 |
|---|---|---|---|
| `title` | string | `""` | 寫入 SVG `<title>` 的圖表標題 |
| `theme` | string | `thesis` | 視覺主題：`thesis`、`clean` 或 `bw` |
| `lang` | string | `auto` | 圖例與預設守衛語系：`auto`（自動依內文偵測中英文）、`zh` 或 `en` |
| `legend` | bool | `true` | 是否在底部顯示自動精簡圖例（僅列出圖中實際出現的符號） |
| `compact` | bool | `false` | 單行活動方塊緊湊模式（`true` 時方塊高度由 `44px` 縮減為 `34px`） |
| `phase_style` | string | `band` | 階段分組外觀：`band`（淡色泳帶＋左側 4px 色條）或 `dashed`（純白底圓角虛線群組框 `7,4`） |
| `font_family` | string | 主題預設 | 覆寫 SVG 字型堆疊；設為 `inherit` 時省略 `<text>` 的 `font-family` 屬性以繼承外部網頁字型 |
| `box_width` | int | `0` | 統一的活動方塊寬度（px）；`0` 代表依全圖最長文字自動計算 |
| `width_mm` | float | `0` | 實體寬度（公釐，供論文排版對齊）；`0` 代表使用 px 單位 |
| `phases` | list | 無 | 階段泳帶清單，與頂層 `nodes` 擇一 |
| `nodes` | list | 無 | 無泳帶時的頂層節點清單 |
| `links` | list | `[]` | 額外的跨階段外軌連線 |

## 階段泳帶（phases）

每個元素代表一條由上而下排列的全寬泳帶，帶有淡色底色、左側 4px 色條、水平分隔線與左上角標題：

```yaml
phases:
  - id: phase_init
    title: 階段一：初始化
    subtitle: 建立地圖與初始解
    color: slate
    nodes:
      - type: start
      - type: step
        id: build_map
        label: 建立合法列地圖
```

| 欄位 | 型別 | 必填 | 說明 |
|---|---|---|---|
| `id` | string | 否 | 泳帶識別碼 |
| `title` | string | 是 | 左上角粗體階段主標 |
| `subtitle` | string | 否 | 階段主標下方的精簡副標 |
| `color` | string | 否 | 色票鍵名（`slate`、`teal`、`blue`、`amber`、`charcoal`）或 `#RRGGBB` |
| `nodes` | list | 是 | 此階段內的節點序列 |

## 節點類型（nodes）

所有節點皆透過 `type` 欄位明確宣告。所有需要被 `goto` 或 `links` 參照的節點必須提供全圖唯一的 `id`。

### 1. `start`（起點）與 `end`（終點）

- `start`：UML 實心黑圓（`r=7`）。
- `end`：UML 雙圈靶心圓（外圈 `r=9`、內圓 `r=5`）。
- 兩者皆可省略 `id`（引擎會自動生成），若需被 `goto` 指向則填寫明確 `id`。

```yaml
- type: start
  id: start
- type: end
  id: end
```

### 2. `step`（活動步驟）

圓角矩形（`rx=7`）。全圖所有 `step` 方塊自動統一寬高（最小 `190x44`，含副標時最小 `190x48`，或依 `box_width` 鎖定）。

| 欄位 | 型別 | 必填 | 說明 |
|---|---|---|---|
| `type` | string | 是 | 固定為 `step` |
| `id` | string | 是 | 全圖唯一節點識別碼 |
| `label` | string | 是 | 粗體主文字，建議以動作動詞開頭 |
| `sub` | string | 否 | 柔和灰副標題，用於補充說明 |
| `color` | string | 否 | 邊框強調色覆寫（莫蘭迪鍵名或 `#RRGGBB`） |
| `fill` | string | 否 | 方塊底色覆寫（`#RRGGBB`） |
| `note` | object | 否 | 側邊弧線註記，見下方「側邊註記」一節 |

### 3. `choice`（選擇分流）

UML 決策菱形將主軸分流為 2 至 3 條平行垂直分支，分支內可自由巢狀放入 `step`、`decision`、`choice` 與 `fork`。

| 欄位 | 型別 | 必填 | 說明 |
|---|---|---|---|
| `type` | string | 是 | 固定為 `choice` |
| `id` | string | 否 | 節點識別碼（若被 `goto` 指向則必填） |
| `label` | string | 否 | 決策問句 |
| `merge` | bool | 否 | 預設 `true`；自動對齊不等高分支並在底部繪製匯合菱形回到主軸（若某分支以 `end` 結尾，該分支會乾淨終止而不匯回） |
| `branches` | list | 是 | 2 至 3 個分支物件，每項含 `guard`（如 `"[是]"`）與 `nodes` 清單 |
| `note` | object | 否 | 側邊弧線註記，見下方「側邊註記」一節 |

```yaml
- type: choice
  id: route_gate
  label: 符合快取條件？
  merge: true
  branches:
    - guard: "[是]"
      nodes:
        - type: step
          id: read_cache
          label: 讀取既有快取結果
    - guard: "[否]"
      nodes:
        - type: step
          id: compute_fresh
          label: 重新執行核心運算
```

### 4. `decision`（條件決策）

單軸 UML 決策菱形。主控制流沿中軸直下，條件支線水平引出至左側或右側通道軌道，以圓角折線與實心箭頭連至目標節點。

| 欄位 | 型別 | 預設值 | 說明 |
|---|---|---|---|
| `type` | string | 必填 | 固定為 `decision` |
| `id` | string | 必填 | 節點識別碼 |
| `label` | string | 必填 | 條件問句 |
| `pass_guard` | string | 依語系自動（`"[是]"` / `"[Yes]"`） | 沿主軸直下的守衛標籤 |
| `branch_guard` | string | 依語系自動（`"[否]"` / `"[No]"`） | 走側邊軌道支線的守衛標籤 |
| `goto` | string | 必填 | 支線目標節點 `id` |
| `rail` | string | 自動 | `left` 或 `right`；往回折返預設 `left`，往前跳轉預設 `right` |
| `rail_label` | string | `""` | 標註於軌道旁的簡短說明文字 |
| `rail_style` | string | `solid` | 軌道線型：`solid` 或 `dashed` |
| `rail_color` | string | 自動 | 軌道色票鍵名或 `#RRGGBB` |
| `note` | object | 否 | 側邊弧線註記，見下方「側邊註記」一節 |

### 5. `fork`（平行分叉／匯合）

UML 平行同步橫條（頂部 Fork 粗黑橫條與底部 Join 粗黑橫條），支援 2 至 4 條獨立由上而下執行的平行軌道，並自動對齊不等長分支。

| 欄位 | 型別 | 必填 | 說明 |
|---|---|---|---|
| `type` | string | 是 | 固定為 `fork` |
| `id` | string | 否 | 節點識別碼（若被 `goto` 指向則必填） |
| `label` | string | 否 | 分叉條上方的簡短標題 |
| `branches` | list | 是 | 2 至 4 個平行軌道，每項含 `label`（選填軌道名）與 `nodes` 清單 |
| `note` | object | 否 | 側邊弧線註記，見下方「側邊註記」一節 |

```yaml
- type: fork
  id: parallel_eval
  label: 同步執行三組管線
  branches:
    - label: 管線一
      nodes:
        - type: step
          id: pipe_a
          label: 執行靜態語法檢查
    - label: 管線二
      nodes:
        - type: step
          id: pipe_b
          label: 執行單元測試套件
```

## 側邊註記（note）

可附掛在 `step`、`choice`、`decision` 或 `fork` 節點內，於左側或右側留白區繪製彩色圓點、二次貝茲曲線與對齊文字，不與階段標題或軌道重疊：

```yaml
note:
  side: right
  text: "僅保留最優候選\n並清空舊記憶"
```

- `side`：`left` 或 `right`。
- `text`：說明文字，可用 `\n` 明確換行。

## 跨階段連線（links）

用於額外的跨階段折返或資訊交接弧線，自動配置於最外側軌道槽位，不與 `decision` 軌道或側邊 `note` 碰撞：

```yaml
links:
  - from: export_report
    to: load_suite
    rail: right
    style: dashed
    color: slate
    label: 回饋新配置至下一輪
```

| 欄位 | 型別 | 預設值 | 說明 |
|---|---|---|---|
| `from` | string | 必填 | 起點節點 `id` |
| `to` | string | 必填 | 終點節點 `id` |
| `rail` | string | `right` | 走 `left` 或 `right` 外側通道 |
| `style` | string | `dashed` | 線型：`solid` 或 `dashed` |
| `color` | string | 自動 | 色票鍵名或 `#RRGGBB` |
| `label` | string | `""` | 連線說明文字 |

## 內建主題與莫蘭迪色盤

### 主題（`theme`）

| 主題 | 字型堆疊 | 適用情境 |
|---|---|---|
| `thesis`（預設） | `DFKai-SB, 'Times New Roman', serif` | 中文碩博士論文、學術報告（標楷體配莫蘭迪低彩度色盤） |
| `clean` | `'Microsoft JhengHei', 'Noto Sans TC', 'Segoe UI', sans-serif` | 系統架構文件、工程手冊與簡報 |
| `bw` | 灰階 `#111111` / `#444444` / `#F7F7F7` 搭配多組虛線樣式 | 黑白紙本列印與審查影印 |

### 莫蘭迪色票鍵名（`color`）

| 鍵名 | 強調邊框色 | 對應淡色底 | 常見用途 |
|---|---|---|---|
| `slate` | `#475569` | `#F8FAFC` | 準備與初始化階段 |
| `teal` | `#0F766E` | `#F2FBF9` | 主要探索、主迴圈折返 |
| `blue` | `#1D4ED8` | `#F5F8FF` | 核心求解、全域重組 |
| `amber` | `#B45309` | `#FFFDF7` | 跨輪交接、回饋更新與關鍵警訊 |
| `charcoal` | `#334155` | `#F8FAFC` | 彙整、中止與收尾階段 |

## CLI 指令與旗標

```bash
actflow init   <out.yaml> [--template minimal|swimlane] [--force]
actflow check  <in.yaml>  [--strict-uml] [--lang auto|zh|en]
actflow render <in.yaml>  [-o out.svg] [--png] [--scale 2] [--open] \
                          [--theme thesis|clean|bw] [--lang auto|zh|en] \
                          [--compact] [--phase-style band|dashed] \
                          [--font-family <stack|inherit>] [--width-mm N]
actflow --version
```

- `init`：輸出範本檔；目標檔已存在時除非指定 `--force`，否則拒絕覆蓋。
- `check`：檢查 YAML 結構、必要欄位、重複 `id`、無效 `goto`/`links` 目標、缺少 `start`/`end`、無效 `theme`/`lang`/`phase_style`、分支數不足與過長文字；加 `--strict-uml` 時額外檢查 `step` 動詞開頭與 `[...]` 守衛括號。
- `render`：預設於輸入檔同目錄輸出 `<stem>.svg`；加 `--png` 時同步輸出 `<stem>.png`（預設縮放倍率 `--scale 2`，跨平台依序嘗試 PyMuPDF → `resvg` → `rsvg-convert` → 無頭瀏覽器）；加 `--open` 時自動開啟產出檔案。

## 視覺衛生與撰寫建議

1. **步驟一律動詞開頭**：例如寫「建立可行索引」「接收查詢並過濾雜訊」，避免寫成純名詞短語（「資料處理模組」「演算法狀態」）。
2. **維持概念層級，不塞長公式**：方塊主標控制在 6 至 14 個中文字內，副標作為單行補充；數學符號細節留在正文，圖面只呈現控制流與階段分工。
3. **簡短雙行註記**：`note.text` 建議 1 至 2 行、每行 8 至 14 字，透過 `\n` 手動斷行，保持左右留白緊湊美觀；附掛在 `choice` 時引擎會自動將錨點移至水平分支臂外側，避免壓到守衛標籤。
4. **善用對稱分支與少軌道**：單一 `choice` 維持 2 至 3 條分支、`fork` 維持 2 至 4 條軌道；盡量將往回迴圈放在 `left` 軌、提早結束或跨階段回饋放在 `right` 軌，左右分流最易閱讀。
5. **前測迴圈（while-loop）表達法**：`decision` 往回折返自然表達「先做再判斷（do-while）」；若需表達「先檢查才進迴圈」，在迴圈本體之前放置一個往前跳轉至迴圈後的 `decision` 節點即可。
6. **YAML 特殊字元加引號**：若 `label`、`sub`、`title` 或 `guard` 中包含 ` #`、`: `，或開頭為 `[`、`{`、`*` 等 YAML 保留字元，請務必使用雙引號包覆，避免內容被當成註解吃掉或觸發語法錯誤。
7. **固定輸出純淨度**：所有由 `actflow` 產出的 SVG 皆以白底 `<rect>` 置頂並只使用屬性樣式（零 `<style>`、`<marker>`、`<foreignObject>` 與 `opacity < 1`），可直接交給 `using-visio` 轉成無邊界 `.vsd`。
