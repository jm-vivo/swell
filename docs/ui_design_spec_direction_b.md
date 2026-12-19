# Swell × 方向 B（场景 / 功能音乐）UI / UX 设计规范

> **设计阶段**：Phase 3（UI / 视觉与交互设计规范，基于已确认的 [product_proposal_direction_b.md](file:///Users/zbin/.t3/projects/zbin/docs/product_proposal_direction_b.md) 全部 8 项默认决议 D1–D8）  
> **配套高保真交互稿**：[ui_design_preview.html](file:///Users/zbin/.t3/projects/zbin/docs/ui_design_preview.html)（含 S1–S7 全状态可交互演示、中英双语切换、实时波纹画布、Menu Bar 面板与材质主题预览）  
> **美学基准**：完整承袭现有 [LOOK.md](file:///Users/zbin/.t3/projects/zbin/LOOK.md) 与 [view.go](file:///Users/zbin/.t3/projects/zbin/view.go) 的**黄金时刻枯山水液态玻璃**光学体系与静谧留白精神；**本阶段仅输出设计规范与交互原型，暂不修改源码与 `LOOK.md`**，待用户确认设计稿后再进入 Phase 4 研发落地。

---

## 目录

1. [一、视觉宪法与设计系统（Optical Constitution & Design Tokens）](#一视觉宪法与设计系统optical-constitution--design-tokens)
2. [二、信息架构与主窗空间骨架（Main Window Anatomy）](#二信息架构与主窗空间骨架main-window-anatomy)
3. [三、七大核心界面状态详细规范（S1–S7）](#三七大核心界面状态详细规范s1s7)
4. [四、物理波纹、着色器与材质主题扩展规范（wave.go & glass.kage）](#四物理波纹着色器与材质主题扩展规范wavego--glasskage)
5. [五、响应式、双语（EN/ZH）、快捷键与无障碍规范](#五响应式双语enzh快捷键与无障碍规范)
6. [六、MyGo 工程实现与视觉回归验收映射](#六mygo-工程实现与视觉回归验收映射)

---

## 一、视觉宪法与设计系统（Optical Constitution & Design Tokens）

### 1.1 五条不可违背的光学设计铁律

为了确保方向 B 新增的 5 大声景、3 维调音、底噪叠层、轻计时、呼吸恢复与商业化入口**绝不把 Swell 变成臃肿的“控制面板/仪表盘”**，所有界面必须遵守以下 5 条宪法：

1. **守卫底部 36% 物理波纹圣地（Sacred Ripple Stage）**：主卡左右两栏内容严格收敛于上半部 **60%–64%** 高度内（右侧动态列表区硬性限制 `max-height ≤ 216 DIP`），底部至少 **36%** 保持绝对通透留白，让左栏黑曜石高光涟漪与右栏枯山水玄武岩折射波纹自由呼吸。
2. **单一强调色克制（Single-Accent Discipline）**：整张卡片有且仅有 **1 个彩色强调色**——暖琥珀金 `#fdbc75`。仅用于：① 活跃 9 点 FFT 脉冲；② 主计时数字；③ 当前激活态指示点/细边框；④ 键盘焦点外环。禁止引入任何高饱和蓝/绿/红通知角标或霓虹渐变。
3. **静默纯净，意图即现（Quiet at Rest, Alive on Intent）**：默认静息态只展示最必要的核心心流信息；次级入口（文件夹导入、桌搭纯净切换、授权/设置、单行操作）采用超薄幽灵胶囊（`stHoverPill` / `stGlassPill`），鼠标悬停或明确点击时才柔和浮现，避免视觉噪音。
4. **原地替换，克制弹窗（Inline Morph Over Modal Popups）**：模式切换（声景 ↔ 曲库）、3 维微调（Sculpt & Bed）、专注统计均在右侧透明玻璃区的**同一动态舞台槽位**内通过平滑淡换完成，**绝不堆叠多层悬浮模态窗**（仅“透明授权/买断页”使用单层烟熏黑曜石浮层，且不打断当前音频播放）。
5. **零商业焦虑与零暗黑模式（Zero Dark Patterns）**：Pro 专属声景与材质在 Free 态下仅以 `9.5px` 低对比微标温和提示，点击即享**3 分钟无阻断即时试听**，底部出现柔和的细长预览条而非冰冷锁屏弹窗。

---

### 1.2 颜色与光学材质 Token（100% 对齐 `view.go` + 方向 B 增量）

| Token 名 | 色值 / 材质公式 | 用途 | 适用表面 |
| :--- | :--- | :--- | :--- |
| `colAmber` | `#fdbc75` | 唯一品牌强调色：主计时器、FFT 活跃脉冲、激活指示点、焦点环 | 黑曜石 / 透明玻璃 / Menu Bar |
| `colAmberBorder` | `rgba(253, 188, 117, 0.45)` | 激活态胶囊边框、3 分钟试听提示条微光边 | 透明玻璃 / 浮层 |
| `colAmberSoft` | `rgba(253, 188, 117, 0.14)` | 激活态微暖底色（仅用于激活芯片与呼吸核心光晕） | 黑曜石 / Menu Bar |
| `colObsidian` | `#070707` | 左侧 `0–33.5%` 实心黑曜石镜面基底（`33.5%–44.5%` 羽化过渡） | L2 着色器 |
| `colWhite` | `#ffffff` | 播放大圆钮底色、主标题、活跃列表项标题、滑块圆珠 | 全表面 |
| `colWhite92` | `rgba(255, 255, 255, 0.92)` | 次级标题、分区标题、传输辅助图标、当前时长 | 全表面 |
| `colWhite82` | `rgba(255, 255, 255, 0.82)` | 副标题、元数据文字与图标、常规胶囊文字 | 全表面 |
| `colWhite72` | `rgba(255, 255, 255, 0.72)` | `NOW LISTENING` / `SOUNDSCAPE` 眉标、列表辅助元信息 | 全表面 |
| `colWhite52` | `rgba(255, 255, 255, 0.52)` | 次要时间刻度、滑块两端标尺、弱提示文案 | 黑曜石 / 玻璃 |
| `colTrackBg` | `rgba(255, 255, 255, 0.24)` | 进度条、音量条、3 维调音与底噪滑块未填充轨道 | 全表面 |
| `colProgressFg` | `#f4f2f2` | 滑块已填充轨道（略暖于纯白，防刺眼） | 全表面 |
| `colDivider` | `rgba(255, 255, 255, 0.22)` | 列表项间 `0.75 DIP` 极细玻璃分隔线 | 右侧玻璃 |
| `colPillBg` | `rgba(12, 13, 15, 0.28)` | 常规玻璃胶囊底色（配 `0.75px` `rgba(255,255,255,0.16)` 描边） | 右侧玻璃 |
| `colPillBgActive` | `rgba(12, 13, 15, 0.48)` | 激活胶囊底色（配 `colAmberBorder` 描边与 `colAmber` 文字） | 右侧玻璃 |
| `colSurfaceSheet` | `rgba(10, 11, 13, 0.82)` | Menu Bar 弹出面板与透明授权浮层基底（配高斯模糊与 `1px` `rgba(255,255,255,0.14)` 亮沿） | 浮层 / 托盘 |
| `glassTextShadow` | `0 1px 10px rgba(0, 0, 0, 0.44)` | 右侧透明玻璃上所有文字的防亮沙脊泛白可读阴影 | 右侧玻璃 |
| `obsidianTextShadow` | `0 1px 8px rgba(0, 0, 0, 0.85)` | 左侧黑曜石上文字阴影，抵御高光涟漪划过文字底部的反光 | 左侧黑曜石 |

---

### 1.3 字体阶梯与中英双语排版（EN / ZH）

- **字体栈**：macOS 原生 `SF Pro Display / SF Pro Text` + `PingFang SC`；Windows 原生 `Segoe UI Variable` + `Microsoft YaHei UI`；所有时间、百分比与采样率强制开启 `font-feature-settings: "tnum"`（等宽数字，避免计时跳动抖屏）。

| 语义角色 | 字号 / 字重 | 行高 / 字距 | 英文示例 | 中文示例 |
| :--- | :--- | :--- | :--- | :--- |
| **琥珀主计时（Hero Timer）** | `34 DIP` / Semibold (600) | `1.05` / `-0.6px` / `tnum` | `44:12` / `0:48` | `44:12` / `0:48` |
| **场景/曲目主标题（Hero Title）** | `34–36 DIP` / Bold (700) | `1.12` / `-0.7px`（中文 `-0.2px`） | `Deep Work` | `深度攻坚` |
| **副标题（Subtitle）** | `13.5 DIP` / Medium (500) | `1.3` | `Procedural DSP · Endless` | `程序化声景 · 无限演进` |
| **分区标题 / 列表主名** | `12.5 DIP` / Semibold–Medium | `1.25` | `Soundscapes` / `Light Flow` | `专注声景` / `轻度心流` |
| **元数据 / 时长 / 滑块值** | `12 DIP` / Medium–Semibold | `1.25` / `tnum` | `Rain 22% · Warm Low-Pass` | `细雨 22% · 暖低通` |
| **胶囊与芯片文字（Pills）** | `10.5 DIP` / Medium (500) | `1.15` | `Soundscapes` · `Library` | `声景` · `曲库` |
| **眉标（Eyebrow）** | `9.5 DIP` / Semibold (600) | `1.2` / `+1.5px`（中文 `+1.0px`） | `SOUNDSCAPE` / `LOCAL LOSSLESS` | `无限声景` / `本地无损` |

---

### 1.4 图标系统规范（统一 `1.25–1.35 DIP` 细线风）

承袭 [icons.go](file:///Users/zbin/.t3/projects/zbin/icons.go) 的圆角端点线性美学：
- **直接复用（14 个）**：`iconPlay`、`iconPause`、`iconRewind`、`iconForward`、`iconVolume`、`iconVolumeMute`、`iconSpeaker`、`iconHiRes`、`iconPlus`、`iconDisc`、`iconFolder`、`iconAlbums`、`iconClose`、`iconRefresh`、`iconBack`（实为 15 个）。
- **方向 B 新增（11 个，全部遵循 `16×16` viewBox、`stroke-width="1.25–1.35"`、`round` 端点）**：
  1. `iconWave`（声景模式标：三道极简柔波）
  2. `iconSliders`（3 维微调 Sculpt 标：三条带圆点的横线）
  3. `iconRain`（环境底噪层标：两滴斜落微雨）
  4. `iconTimer`（轻番茄钟/心流计时标：极简圆表与 1/4 弧）
  5. `iconBreathe`（Reset 呼吸模式标：双层同心淡环）
  6. `iconZenEye`（桌搭纯净态切换标：极简四角取景框）
  7. `iconChart`（本地专注统计标：4 根高低有序极简细竖条）
  8. `iconSpark`（大师材质主题/Pro 标：极简四角星芒）
  9. `iconKey`（授权激活码标：极简细线钥匙）
  10. `iconPin`（专辑记忆底噪标：细线图钉/锁扣）
  11. `iconMenuBar`（系统托盘图标：`18×18` 模板单色图标——单滴液态涟漪环，播放时中心微亮）

---

## 二、信息架构与主窗空间骨架（Main Window Anatomy）

### 2.1 主窗几何与分区职责（默认 `1280×800`，卡片 `720×654` / `56.3% × 81.7%`）

```text
┌────────────────────────────── 1280 × 800 Karesansui Stage ──────────────────────────────┐
│  ● ● ●   (TitleBarHiddenInset · 顶部 48px 透明拖窗带，无任何冗余标题栏文字)              │
│                                                                                         │
│                  ┌─────────────────── 720 × 654 Liquid-Glass Card ──────────────────┐   │
│                  │  LEFT OBSIDIAN (39.2% · ~282px) │ RIGHT CLEAR GLASS (60.8% ~438) │   │
│                  │  Padding: 48 28 40 32           │ Padding: 42 36 40 42           │   │
│                  │                                 │                                │   │
│                  │  [|||||||||] 9-FFT   [45m ▾]    │ SOUNDSCAPE   [声景 | 曲库]  [◎]│   │
│                  │  44:12  (#fdbc75 Amber 34px)    │ Deep Work  (36px Bold White)   │   │
│                  │  ━━━━━━━━━━━━───────────        │ Procedural DSP · Endless · 48k │   │
│                  │  Focus · 45m       Today 2h15m  │                                │   │
│                  │                                 │ [🔈] Den speakers · [💧Rain22%]│   │
│                  │         ⏮   ( ❚❚ )   ⏭          │ [〰] Density 38·Warm 72·Pulse45│   │
│                  │                                 │                                │   │
│                  │  [🔊] Volume 58%    [+Rain 22%] │ ── Dynamic Stage (≤216px) ─── │   │
│                  │  Every note lands on the glass  │  • S1: 5 Soundscapes List      │   │
│                  │  ━━━━━━━━━━●━━━━━━━━            │  • S2: 3D Sculpt & Ambient Bed │   │
│                  │                                 │  • S3: Local Albums / Up Next  │   │
│                  │                                 │  • S7b: Local Focus Summary    │   │
│                  │                                 │ ────────────────────────────── │   │
│                  │   ~~~ Sacred 36% Open Area ~~~  │  ~~~ Sacred 36% Open Area ~~~  │   │
│                  │   (Obsidian Specular Ripples)   │  (Refracted Basalt & Caustics) │   │
│                  └─────────────────────────────────┴────────────────────────────────┘   │
│  [微弱 Hover 角落工具带：中/EN · 材质预览 · 授权，静息态 0% 透明度完全隐身]               │
└─────────────────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 左右双栏的心智分工（零认知摩擦）

| 区域 | 职责定义 | 为什么这样放 |
| :--- | :--- | :--- |
| **左栏 · 黑曜石时间与触感控制面（`39.2%`）** | **时间、启停、音量与底噪快捷杠杆**：9 点 FFT + 计时胶囊 + 琥珀主时钟 + 进度/心流轨 + 传输三键 + 主音量与底噪快捷切换 | 延续原有 `playing.png` 的肌肉记忆——视线落在黑曜石深底上，高对比度读数一目了然，不会因背后沙脊明暗干扰时间读取。 |
| **右栏 · 透明玻璃场景与空间画布（`60.8%`）** | **模式、状态、微调与曲库舞台**：顶部双核分段胶囊（`声景` \| `曲库`）+ 主标题 + 2 行可点击元数据（点击直达底噪或 3 维调音）+ 下半部原位切换的 216px 动态舞台 | 将 5 大声景、3 维调音、底噪纹理、本地专辑架与本地统计全部收纳在同一受限槽位内，**严格保证无论切换何种视图，底部 36% 玻璃与玄武岩永远通透**。 |

---

## 三、七大核心界面状态详细规范（S1–S7）

### S1 · 无限声景主态（Default Soundscape View — 首次打开 0ms 即播）

- **进入路径**：应用首次启动默认态（彻底取代原 `itunes.go` 的《范特西》远程默认加载），或点击顶部双核胶囊的 `Soundscapes / 声景`。
- **左栏表现**：
  - 顶行左侧为 9 点 FFT 脉冲（`86×14 DIP`），右侧齐平一颗极轻计时胶囊 **`45m ▾`**（未开启倒计时时显示 **`∞ Flow`**，文字 `colWhite52`；开启倒计时后带 `5px` `#fdbc75` 微点）。点击就地展开 1 行紧凑计时选择条（`∞` · `25m` · `45m` · `60m` · `90m`），选定即平滑合拢。
  - 琥珀金主数字：倒计时态显示剩余时间（`44:12`）；正向心流态显示已专注时长（`0:48` / `1:12:04`）。
  - 细轨（`3 DIP` 高）：倒计时态显示平滑推进条，左下角 `Focus · 45m`，右下角 `Today 2h 15m`（悬停卡片可点击跳至本地统计视图）；正向心流态轨面呈柔和呼吸高亮段，不制造“进度焦虑”。
  - 传输三键：保持 `34px` 左键（上一声景）+ `62px` 纯白圆钮（播放/暂停）+ `34px` 右键（下一声景），间距 `26px`。
  - 音量区：保留 `Volume 58%` 与副文案 `Every note lands on the glass`；右侧对齐一颗紧凑胶囊 **`Rain 22%`**（未开启底噪时显示 `+ Bed`，`opacity: 0.65`），点击可直接一键静音/恢复底噪或跳至 S2 精调。
- **右栏表现**：
  - 顶行：眉标 `SOUNDSCAPE` + 右侧紧凑分段胶囊 **`[ Soundscapes | Library ]`** + 两个静息半隐（`0.55` → Hover `1.0`）圆形微图标：**`◎`（3m 呼吸 Reset）**、**`⛶`（桌搭纯净态）**、**`✦`（Pro/材质/设置）**。
  - 主标题：`Deep Work`（`36px` Bold）；副标题：`Procedural DSP · Endless · 48 kHz`。
  - 2 行交互式元数据（与原有视觉 100% 同构，但赋予轻交互）：
    1. `[🔈] Den speakers` · `·` · `[💧] Rain 22%`（点击该微胶囊直接滑入 S2 底噪区）
    2. `[〰] Density 38% · Warmth 72% · Pulse 45%`（右侧带极细 `Tune ›` 提示，整行可点击直接切入 S2 3 维调音台）
  - 下半部动态舞台（`max-height: 212px`，最多展示 5 项，无需滚动或极轻滚动）：
    - 分区头：`Soundscapes`（左侧）+ `Sculpt`（点击进 S2）+ `Reset 3m`（点击进 S4）两枚极简胶囊。
    - 5 行高度 `38–40 DIP` 的轻盈列表（配 `0.75px` `colDivider` 玻璃线）：
      1. `Focus` — *Warm felt & steady flow*（Free，标配）
      2. `Deep Work` — *Minimal dark harmonic bed*（Free，当前激活带 `6px` `#fdbc75` 圆点 + 微暗玻璃底 `rgba(12,13,15,0.24)`）
      3. `Light Flow` — *Open pentatonic drift*（Pro，未购用户行尾呈极弱 `Pro` 微字，点击即刻触发 3 分钟无阻断试听）
      4. `Calm Reading` — *Low-density soft mask*（Pro）
      5. `Reset · Breathe` — *3 min guided wave pause*（点击直接进入 S4 呼吸圣所）

---

### S2 · 3 维调音与环境底噪叠层抽屉（Sculpt & Ambient Bed Inline Studio）

- **进入路径**：在 S1 点击 `Sculpt` 胶囊、点击第 2 行元数据（`Density / Warmth / Pulse`），或在左栏点击 `Rain 22%` 胶囊。
- **核心设计原则**：**原地替换右侧下半部动态舞台（总高严格 ≤ `216 DIP`），不弹出新窗口、不挤占底部 36% 物理波纹**。
- **内部布局（上下两块紧凑雕塑感模块）**：
  - 顶部标题行：`‹ Soundscapes` 返回微胶囊 + `Sculpt & Ambient Bed` + 右侧 `Reset Defaults` 极弱重置文字。
  - **上半块 · 3 维声景实时微调（3 条等宽水平极简玻璃滑轨，间距 `10px`）**：
    - `Density（密度）` — 左侧极细标签，右侧等宽数字 `38%`，`3px` 轨道 + `10px` 纯白圆珠（拖拽即时作用于 Audio Engine v2，并触发细微水波涟漪反馈）。
    - `Warmth（暖度）` — `72%`（低值清透、高值暖暗包裹）。
    - `Pulse（脉动）` — `45%`（控制低频呼吸包络深度）。
    - *注：Free 用户调节任一滑块同样可实时听感预览 3 分钟，绝不硬锁滑块让用户“干看不能拖”。*
  - **下半块 · 环境纹理 / 有色噪声叠层（Ambient Bed）**：
    - 1 行横向胶囊芯片（支持滚轮/左右轻扫）：`Off` · `Pink` · `Brown` · **`Rain`**（选中为 `colPillBgActive` + `#fdbc75` 字与边框）· `Wind` · `Stream` · `Ember`。
    - 芯片下方 1 条双联精简滑轨：`Bed Level 22%`（底噪混合占比）+ `Tone 65%`（柔和低通明暗，隐藏在窄宽端可仅显示 Level）。

---

### S3 · 模式二：本地无损 × 环境底噪叠层（Local Lossless + Continuous Bed）

- **进入路径**：点击顶部双核分段胶囊 `Library / 曲库`，或直接将音频文件/专辑文件夹拖放到玻璃面上（保留现有 `stDropOverlay` 琥珀虚线提示）。
- **彻底净化**：100% 移除所有 `itunes.go` 痕迹——无歌手筛选 Chip（`All · 周杰倫 · Beyond`）、无 `30s` 远程后缀、无 `Apple Music · 30s preview` 文案。
- **左栏表现**：
  - 琥珀主时钟自动切回**曲目进度态**（如 `1:12`），下方为可拖拽 Scrub 的 `3px` 轨道（`1:12` / `-3:17`），保留 `playing.png` 与 `albums.png` 全部细节。
  - 音量区旁的 **`Rain 22%`** 快捷底噪胶囊**持续保留并高亮**——明确传达“你正在听自己的无损专辑，同时有 22% 细雨在底层无缝铺垫”。
- **右栏表现**：
  - 眉标切为 `LOCAL LOSSLESS`，分段胶囊 `Library` 激活（琥珀描边）。
  - 主标题：`Merry Christmas Mr. Lawrence`（本地曲目名）；副标题：`Ryuichi Sakamoto · 1996`。
  - 2 行元数据：
    1. `[🔈] Den speakers` · `[💧 Rain 22% · Continuous]`（高亮提示底噪在切歌间隙不断流，点击可切底噪纹理或调节比例）
    2. `[〰] FLAC · 24-bit / 96 kHz · ReplayGain`
  - **常驻极细底噪叠层条（Ambient Bed Strip，`32 DIP` 高，嵌入列表头上方或与列表头融合）**：
    - 左侧：`Ambient Bed · Rain 22%`（带微滑条或快速切纹理芯片 `Off / Pink / Rain / Wind`）
    - 右侧：极简图钉开关 **`[📌 Album Mix]`**（开启后自动记住“本专辑默认叠 22% 细雨”，下次切回该专辑自动恢复）。
  - **下方曲目 / 专辑列表（`max-height: 184px`）**：在 `Up next`（当前专辑曲目列表）与 `Albums`（本地专辑架，保留 `↻` 重扫、`Folder`、`+ Files` 按钮与悬停移除按钮）间丝滑切换。

---

### S4 · Reset / Breathe 呼吸微恢复态（3–5 分钟同心波纹圣所）

- **进入路径**：点击声景列表第 5 项 `Reset · Breathe`、点击顶栏 `◎` 图标、Menu Bar 一键触发，或按下全局快捷键 `⌃⌥R`。
- **转场动效**：`320ms` 优雅降噪——左栏传输/音量控件与右栏标题/列表平滑淡出至 `opacity: 0`（不突兀消失），整张 `720×654` 液态玻璃卡片进入极简通透状态；同时音频引擎平滑交叉淡化至呼吸锁相潮汐声景。
- **视觉构成（极度克制，整屏仅 4 个元素）**：
  1. **全卡物理同心波纹（[wave.go](file:///Users/zbin/.t3/projects/zbin/wave.go) `BreathePulse()` 驱动）**：以卡片光学视觉中心（略偏右清玻璃区 `u=0.56, v=0.50`）为圆心，随呼吸周期持续向四周涌出温润的折射水波纹，穿过羽化边界在左侧黑曜石上反射出缓慢滑动的液态银光。
  2. **呼吸引导微光环与单行节奏提示（居中偏上，不遮挡下半部波纹）**：
     - 轻盈细环（直径随吸气 `4s` 柔和扩大、屏息 `4s` 悬浮微颤、呼气 `6s` 缓慢收拢）
     - 中央简短平静指引文字：`Inhale · 吸气`（`24px` Light 白色）+ 次级秒数 `4s`（`colWhite72`）
  3. **底部极简琥珀剩余时间与节律切换（黑曜石左下角安静停留）**：`2:48`（`20px` `#fdbc75` `tnum`）+ 悬停可见节律胶囊 `4-4-6 · 4-7-8 · 4-4-4-4`。
  4. **退出出口**：卡片右上角悬停显现极轻胶囊 `End Reset (Esc)`；倒计时归零时伴随一声温润颂钵渐出，自动平稳切回之前的专注声景（或静音）。

---

### S5 · 系统菜单栏 / 托盘常驻弹出面板（macOS Menu Bar / Windows Tray）

- **设计目标**：让工程师/设计师在 IDE、Figma、终端全屏工作时**无需 `⌘Tab` 切窗**，1 秒盲操完成日常 90% 的高频动作。
- **触发图标**：系统顶部菜单栏单色模板图标（极简液态涟漪单环；专注计时进行中可在图标旁可选显示极简等宽剩余分钟 `44m`，默认可开关）。
- **面板几何**：固定宽度 `312 DIP`，自适应内容高度约 `384–408 DIP`，圆角 `16 DIP`，材质为烟熏黑曜石毛玻璃（`rgba(10,11,13,0.86)` + 系统原生 Vibrancy 模糊 + `1px` `rgba(255,255,255,0.14)` 边缘高光），顶部带系统箭头指向托盘图标。
- **自上而下 5 层结构（零冗余）**：
  1. **当前状态头（`62 DIP`）**：左侧 9 点微缩 FFT + 当前标题（`Deep Work` 或当前 FLAC 曲名）+ 副行琥珀色计时/模式标（`44:12 · Endless`）；右侧 `36px` 纯白圆形 Play/Pause 按钮。
  2. **双核快切与 5 大声景矩阵（`84 DIP`）**：紧凑 2×3 玻璃芯片网格——`Focus`、`Deep Work`（激活态带 `#fdbc75` 细边）、`Light Flow`、`Calm Reading`、`Reset 3m`、`Local Library ›`。
  3. **主音量 + 环境底噪双滑轨（`88 DIP`）**：
     - 轨道 1：`Volume` 图标 + 细滑轨 + `58%`
     - 轨道 2：`Bed · Rain` 快捷切换芯片 + 细滑轨 + `22%`（支持一键静音底噪，在 Local Library 模式下同样有效）
  4. **轻专注计时快启栏（`44 DIP`）**：`Timer` 标签 + 4 个紧凑时间段胶囊 `∞` · `25m` · `45m` · `60m`（带暂停/重置）。
  5. **极简底栏（`38 DIP`，顶部分隔线 `0.75px`）**：左侧 `Today 2h 15m`（纯本地今日统计）；右侧 `Open Window (⌘0)` + `⚙` + `Quit`。

---

### S6 · 透明授权、上下文 3 分钟试听条、零暗黑模式 Pro/买断浮层与 v1.5 材质主题预览

1. **上下文 3 分钟无阻断试听条（Contextual Preview Ribbon）**：
   - 当 Free 用户在 S1/S2 点击任意 Pro 声景（如 `Light Flow`）、高级自然纹理（如 `Ember`）或拖拽 3 维调音时，**声音立刻平滑响起，绝不弹框打断**。
   - 仅在主卡底部中央安全留白底缘上方 `14 DIP` 处，柔和浮现一条细长胶囊（高 `32 DIP`，宽自适配，`rgba(10,11,13,0.72)` + `colAmberBorder`）：
     `Previewing Light Flow · 2:44 left  |  [ Start 7-Day Free Trial ]  [ Unlock Pro ]`
   - 试听 3 分钟结束后，平滑交叉淡化回到之前的免费声景，保持优雅体面。
2. **透明授权与权益对比浮层（Transparent Licensing Sheet）**：
   - 入口：点击主窗 `✦ Pro` 胶囊、试听条 `Unlock Pro` 或菜单栏设置。
   - 容器：卡片内居中浮层（`620×530 DIP`，圆角 `24 DIP`，`colSurfaceSheet` 烟熏黑曜石毛玻璃，透出背后缓慢流动的枯山水波纹，不中断音乐播放）。
   - 结构：
     - **顶部信任宣言**：`Simple, transparent pricing — no surprise renewals.` / `透明定价，绝无隐藏自动续费`。
     - **3 张极简等高卡片（无诱导闪烁高亮，仅在推荐项给克制琥珀细边）**：
       1. `Free Forever ($0 / ¥0)`：Focus & Deep Work 无限时长 · 完整本地无损播放 · 粉红噪 & 细雨 · 零广告。
       2. `Pro Annual ($39/yr · Early Bird $29 | ¥88/年 · 早鸟 ¥68)`：全部 5 大声景 + 3 维调音 + 全部自然纹理 + 本地专辑专属底噪记忆 + 菜单栏高阶控制与本地统计 · 3 台设备。
       3. `Pro Lifetime v1 ($79 · Early Bird $49 | ¥128 · 早鸟 ¥98)`：一次性买断 v1.x 全量功能，永久保有不回撤，3 台设备离线授权。
     - **免绑卡试用条**：醒目而克制的单行承诺按钮——`Start 7-Day Full Access · No Credit Card Required`（7 天后自动降级回 Free，不绑卡不扣费）。
     - **底部直通激活区**：内联 `Have a License Key?` 折叠输入框（支持输入 Paddle / 少数派 / 数码荔枝 Ed25519 激活码，即时离线验证显示激活状态与设备槽位 `1 / 3 devices`）。
3. **v1.5 大师级桌面材质主题选择器（Material Theme Strip）**：
   - 位于同一设置/外观标签页，展示 4 张 `124×78 DIP` 圆角缩略预览卡（支持实时一键切换主窗背景与着色器色温体验）：
     - `Golden Karesansui（黄金枯山水）` — 标配旗舰主题
     - `Kyoto Moss Rain（京都雨夜青苔）` — Pro / 材质包
     - `Nordic Frost（北欧雾凇玻璃）` — Pro / 材质包
     - `Obsidian Dusk（暮色黑曜竹林）` — Pro / 材质包

---

### S7 · 桌搭纯净态（Zen Presentation Mode `⌘⇧Z`）与本地专注统计（S7b）

1. **S7a · 桌搭纯净态（`⌘⇧Z` 或点顶栏 `⛶` 图标）**：
   - 专治双屏/副屏桌搭常驻与小红书/Product Hunt 录屏传播需求。
   - 启动后，主卡内所有胶囊按钮、列表、滑块、元数据均在 `320ms` 内淡出隐藏，全卡仅保留：
     - 左侧黑曜石顶部：9 点呼吸 FFT + `44:12` 琥珀主时钟（柔和减亮至 90% 不抢副屏余光）
     - 右侧透明玻璃顶部：`Deep Work`（或当前 FLAC 曲名）与极细一行 `Procedural DSP · Rain 22%`
     - 其余 **75%+ 面积全部交还给流动的枯山水液态玻璃与实时 FFT 音乐雨滴**。
   - 鼠标移入卡片边缘或按 `Esc` / `⌘⇧Z` 立即柔和恢复完整交互态。
2. **S7b · 纯本地专注统计（Session Summary）**：
   - 入口：点击左栏 `Today 2h 15m` 或右栏 `📊` 微图标，原地替换右侧 `212px` 动态舞台。
   - 展示内容（100% 端侧本地数据，零打卡连胜施压）：
     - 顶部 3 枚等宽静谧数据项：`Today 2h 15m` · `This Week 14h 40m` · `Sessions 19`
     - 中部 **7 日极简圆点矩阵（Mon–Sun）**：每日用 1 根细长胶囊柱展示专注时长（今日以 `#fdbc75` 琥珀填充，其余以 `rgba(255,255,255,0.45)` 呈现），无红叉、无断签警告。
     - 底部轻量单行入口：`Export Calm Card`（v1.5 导出无水印枯山水专注回顾卡）+ `100% Stored Locally` 隐私说明。

---

## 四、物理波纹、着色器与材质主题扩展规范（`wave.go` & `glass.kage`）

### 4.1 `wave.go` 扩展交互物理反馈

| 触发源 | 物理波纹行为 | 视觉目的 |
| :--- | :--- | :--- |
| **正常声景/本地音乐播放** | 保持现有 256 点 FFT 谱通量双阈值雨滴（低频大涟漪 + 高频细水珠） | 维持“每一颗音符落在玻璃上”的核心触觉仪式感 |
| **Ambient Bed 细雨叠层开启** | 当开启 `Rain` 纹理且播放中时，叠加极低振幅、随机微弱表面细雨滴（幅度为音乐雨滴的 25%–35%，绝不遮挡文字） | 让用户不仅听到雨声，更能看见玻璃面上的微雨质感 |
| **3 维参数（Density / Warmth / Pulse）拖拽** | 拖动滑块时在玻璃中轴产生 1 道柔和横向扩散波纹，随参数松手后自然衰减归于平静 | 提供“用手抚平声场”的实体物理反馈 |
| **Reset / Breathe 模式 (`BreathePulse`)** | 停用随机高频雨滴；以 `u=0.56, v=0.50` 为中心按正弦缓动在吸气期注入缓慢扩张的低频同心波环，屏息期维持平缓起伏，呼气期阻尼归零 | 零文字压迫的生理呼吸同步引导 |
| **系统 `ReduceMotion` 开启 / 暂停静默** | 立即冻结波纹注入，`wave.go` 触发 `waveSleepEps` 自动休眠，**保持 0% 静默 GPU 承诺** | 兼顾无障碍与笔记本长续航 |

### 4.2 `glass.kage` 参数化主题矩阵（v1.5 材质包规格）

为复用现有 `glass.kage` 的 4×4 三次 B 样条光学折射与羽化管线，将其中的硬编码色温与底色抽离为 `ThemeSpec` Uniform 结构体：

| 主题 ID | 主题名（EN / ZH） | L0 背景意象 | 左栏羽化底色 | 暖光着色偏移 | 定向边缘高光色 | 唯一强调色 |
| :--- | :--- | :--- | :---: | :---: | :---: | :---: |
| `karesansui`（标配） | Golden Karesansui / 黄金枯山水 | 夕阳斜照砂纹与黑玄武岩（`assets/garden.jpg`） | `#070707` | 暖金斜射 | `#fff7eb` | `#fdbc75` |
| `moss_rain`（v1.5） | Kyoto Moss Rain / 京都雨夜青苔 | 雨湿庭院深绿苔石与浅水池 | `#060908` | 微冷青玉 | `#e2f2ea` | `#d8c593`（温润古铜金） |
| `nordic_frost`（v1.5） | Nordic Frost / 北欧雾凇玻璃 | 冬晨冰湖冷灰冰裂与低斜晨光 | `#080a0e` | 冰蓝霜银 | `#ebf4ff` | `#f2c68f`（暖炉琥珀） |
| `obsidian_dusk`（v1.5） | Obsidian Dusk / 暮色黑曜竹林 | 暮色暗影竹影与深灰石板 | `#050506` | 低饱和炭金 | `#e8e4dc` | `#fdbc75` |

---

## 五、响应式、双语（EN/ZH）、快捷键与无障碍规范

### 5.1 响应式窗口断点

| 断点尺寸 | 卡片表现策略 |
| :--- | :--- |
| **标准桌面（`1280×800` 及以上）** | 卡片居中 `56.3% × 81.7%`（aspect `1.101`，圆角 `32px`），完整保留四周枯山水视差留白与底部 36% 波纹区。 |
| **紧凑窗口（`840×640` – `1100×720`）** | 卡片宽度按 `MaxWidth(92%)` / `MaxHeight(84%)` 自适应微缩，左右内边距由 `42/36px` 收缩至 `28/24px`，主标题由 `36px` 平滑降至 `28px`，保持 `39% / 61%` 比例不变。 |
| **最小窗口（`760×600`）** | 右侧列表 `max-height` 降至 `168px` 并启用平滑底部渐隐遮罩（复用 `scrollFadeMask`），确保不挤压底部波纹且绝不发生文字换行裁切。 |

### 5.2 中英双语（i18n）关键文案安全边界

- 顶部双核分段胶囊严控字数：**英文 `Soundscapes | Library`** ↔ **中文 `声景 | 曲库`**（确保在最小宽度下不撞击右侧微图标）。
- 5 大声景名称定稿：**`Focus / 日常专注`**、**`Deep Work / 深度攻坚`**、**`Light Flow / 轻度心流`**、**`Calm Reading / 静谧阅读`**、**`Reset · Breathe / 呼吸重置`**。
- 3 维调音标签定稿：**`Density / 密度`**、**`Warmth / 暖度`**、**`Pulse / 脉动`**；底噪层定稿：**`Ambient Bed / 环境底噪`**（`Pink 粉红` · `Brown 棕噪` · `Rain 细雨` · `Wind 山风` · `Stream 溪流` · `Ember 微火`）。
- 严守[product_proposal_direction_b.md 第 6.3 节](file:///Users/zbin/.t3/projects/zbin/docs/product_proposal_direction_b.md#L444-L452)非医疗化红线：界面内绝不出现“疗愈/治失眠/提升智商/脑波干预”等违禁字眼。

### 5.3 完整快捷键矩阵（窗内 + 全局热键）

| 快捷键 | 作用域 | 动作 |
| :--- | :---: | :--- |
| `Space` | 窗内 | 播放 / 暂停（平滑淡入淡出） |
| `⌃⌥Space`（Win: `Ctrl+Alt+Space`） | **全局** | 无需切出 IDE，全局启停 Swell |
| `⌘1` – `⌘5` | 窗内 | 直达 5 大声景（`⌘5` 启动 `Reset · Breathe`） |
| `⌘L` | 窗内 | 切换双核模式（`Soundscapes ↔ Library`） |
| `⌘T` | 窗内 | 展开/收起 `Sculpt & Ambient Bed` 3 维微调台 |
| `⌘B` | 窗内 | 快速开关当前环境底噪叠层（在声景与本地无损模式下均有效） |
| `⌃⌥R` | **全局** | 一键唤起 3 分钟 `Reset / Breathe` 呼吸微恢复态 |
| `⌘⇧Z` | 窗内 | 切换桌搭纯净态（Zen Presentation Mode） |
| `⌘0` / `⌃⌥S` | **全局** | 唤出或隐藏主窗 |
| `⌘O` / `⌘⇧O` | 窗内 | 导入本地音频文件 / 导入整棵专辑文件夹 |
| `⌘←` / `⌘→`、`↑` / `↓`、`M`、`Esc` | 窗内 | 切换上一/下一声景或曲目、音量 ±5%、静音、退出子态/Reset |

### 5.4 无障碍与键盘导航

- 所有可交互控件保留现有 `ui.RoleButton` / `ui.RoleSlider` 语义与 `Focusable()`，键盘聚焦时统一呈现 `1.5–2px` `#fdbc75` 琥珀金外环（`stPlayBtn` / `stTransportSide` 既有标准）。
- 所有透明玻璃上的正文文字对比度叠加 `glassTextShadow` 确保 ≥ 4.5:1 可读性。

---

## 六、MyGo 工程实现与视觉回归验收映射

进入 Phase 4 编码阶段时，设计规范直接映射到以下 Go/MyGo 模块：

| 工程文件 | 新增 / 改造要点 |
| :--- | :--- |
| **[main.go](file:///Users/zbin/.t3/projects/zbin/main.go)** | 彻底剥离 `itunes` 协程；新增核心 `ui.Signal`：`activeCoreMode` (`soundscape`/`library`)、`activeSoundscape` (`0..4`)、`rightSubView` (`main`/`sculpt`/`albums`/`stats`)、`sculptDensity/Warmth/Pulse`、`bedKind/bedLevel/bedTone`、`focusTimerMode/Remaining`、`resetActive`、`zenMode`、`showLicenseModal`、`locale` (`en`/`zh`)、`activeTheme`。 |
| **[view.go](file:///Users/zbin/.t3/projects/zbin/view.go)** | 保留 `stStage`、`stCard`、`stLeftCol`、`stRightCol` 精确尺寸；按 S1–S7 拆分 `buildSoundscapeList()`、`buildSculptBedPanel()`、`buildLocalLibraryWithBed()`、`buildResetSanctuary()`、`buildSessionStats()`、`buildLicenseOverlay()`；清理所有 iTunes 歌手筛选 Chip 与 `30s` 标记。 |
| **[icons.go](file:///Users/zbin/.t3/projects/zbin/icons.go)** | 追加第 1.4 节定义的 11 枚线性 SVG 图标。 |
| **[wave.go](file:///Users/zbin/.t3/projects/zbin/wave.go) & [glass.kage](file:///Users/zbin/.t3/projects/zbin/glass.kage)** | `wave.go` 新增 `BreathePulse()` 与微雨滴注入通道；`glass.kage` 为 v1.5 预留 `ThemeSpec` 色温/羽化色 Uniform。 |
| **新增 `tray.go` & `hotkeys.go`** | 承接 S5 系统菜单栏（macOS Menu Bar / Windows Tray）与全局热键（按 Sprint 0 Tech Spike 结果采用 MyGo 原生或 `purego` 轻量桥接）。 |
| **[snap.go](file:///Users/zbin/.t3/projects/zbin/snap.go) 视觉验收门禁** | 扩展 `-tags snap` 无头 GPU 截图套件，覆盖 7 张黄金基准图：`s1_soundscape.png`、`s2_sculpt_bed.png`、`s3_local_bed.png`、`s4_reset_breathe.png`、`s5_menubar.png`、`s6_license_themes.png`、`s7_zen_mode.png` + `compact_840.png` 紧凑屏回归验证。 |
