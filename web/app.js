/* ==========================================================================
   Swell — Launch & Early Bird Landing Page Runtime
   - Bilingual EN / 中文 switcher + synchronized USD $ / CNY ¥ pricing
   - Lightweight 2D physical water ripple canvas (sleeps at 0% idle CPU/GPU)
   - Switchable real Metal GPU screenshot showcase (16:10 + 4:5 portrait)
   - Paddle.js Checkout integration stub (window.SwellCheckout)
   - Local-validated Early Bird reservation form (zero fake external requests)
   ========================================================================== */

(function () {
  "use strict";

  /* ------------------------------------------------------------------------
     1. Bilingual Copy Dictionary (EN / 中文)
        Strictly follows Section 6.3 non-medical copy redlines.
     ------------------------------------------------------------------------ */
  var I18N = {
    en: {
      pageTitle: "Swell — Native Liquid-Glass Focus Soundscape for Deep Desktop Work",
      "a11y.skip": "Skip to content",
      "nav.features": "Features",
      "nav.craft": "Audio & Craft",
      "nav.pricing": "Pricing",
      "nav.shortcuts": "Shortcuts",
      "nav.earlyBird": "Join Early Bird",
      "nav.download": "Download DMG (8.4 MB)",

      "hero.eyebrow": "PURE GO NATIVE · MACOS · WINDOWS · LINUX",
      "hero.slogan": "The native liquid-glass focus soundscape for deep desktop work.",
      "hero.subtitle":
        "Endless deterministic DSP soundscapes that evolve calmly for hours—and layer seamlessly underneath your lossless local FLAC albums. Zero WebView, zero feeds, zero surprise renewals.",
      "hero.ctaDownload": "Download DMG (8.4 MB)",
      "hero.ctaEarlyBird": "Join Early Bird",
      "hero.ctaPriceHint": "from $29/yr · $49 lifetime",
      "hero.rippleHint": "Glide or click the garden for live ripples · sleeps at 0% idle",

      "badges.go": "Pure Go Native",
      "badges.gpu": "0% Idle GPU",
      "badges.dmg": "8.4 MB DMG",
      "badges.dsp": "100% Offline DSP",
      "badges.dark": "Zero Dark Patterns",

      "shots.s1.tab": "S1 Soundscapes",
      "shots.s2.tab": "S2 3D Sculpt + Dual Bed",
      "shots.s3.tab": "S3 Lossless × Rain Bed",
      "shots.s4.tab": "S4 Reset Breathe",
      "shots.s7.tab": "S7 Zen Desk Mode",
      "shots.recap.tab": "4:5 Recap Card",

      "native.eyebrow": "WHY NATIVE · AUDIO & CRAFT",
      "native.title": "Built to stay beside your IDE for 8 hours—without warming your laptop.",
      "native.lead":
        "Swell is written in pure Go with MyGo native rendering—zero Electron, zero Chromium WebView, zero CGO. When the glass is calm or tucked into the Menu Bar, the GPU shader drops straight to 0%.",

      "compare.colMetric": "Dimension",
      "compare.colSwellSub": "Pure Go + MyGo Native",
      "compare.colElectron": "Electron / Web Ambient Apps",
      "compare.colStreaming": "Mainstream Streaming Apps",
      "compare.r1.k": "App & Installer Footprint",
      "compare.r1.s": "16.3 MB App · 8.4 MB DMG",
      "compare.r1.e": "180 – 380 MB+ bundled Chromium",
      "compare.r1.m": "250 – 650 MB+ desktop client",
      "compare.r2.k": "Idle / Hidden GPU Usage",
      "compare.r2.s": "0% Idle GPU (auto-sleep solver)",
      "compare.r2.e": "Continuous browser compositing & WebGL",
      "compare.r2.m": "Animated feeds, video canvases & telemetry",
      "compare.r3.k": "Memory & Audio CPU",
      "compare.r3.s": "< 80 MB RAM · < 3% DSP CPU",
      "compare.r3.e": "300 – 900 MB across renderer processes",
      "compare.r3.m": "450 MB – 1.2 GB+ resident memory",
      "compare.r4.k": "Offline & Flight Mode",
      "compare.r4.s": "100% Offline DSP & Local FLAC",
      "compare.r4.e": "Cloud audio loops; breaks when tab closes",
      "compare.r4.m": "Online-first DRM cache, expires offline",
      "compare.r5.k": "Cognitive Air-Gap",
      "compare.r5.s": "Zero feeds, zero lyrics, zero nags",
      "compare.r5.e": "Streak pressure & upgrade banners",
      "compare.r5.m": "Comments, recommendations, autoplay hooks",
      "compare.r6.k": "Ownership & Pricing",
      "compare.r6.s": "Free Forever + Annual or One-Time Buy",
      "compare.r6.e": "Subscription-only, opaque trial renewals",
      "compare.r6.m": "Perpetual monthly rent or ad interruptions",

      "craft.c1.kicker": "OPTICAL PHYSICS · GLASS.KAGE",
      "craft.c1.title": "4×4 Cubic B-Spline Liquid Glass",
      "craft.c1.body":
        "A fixed 1/60s 2D damped wave solver (160×146 float32) feeds analytic C¹ gradients into a native Metal/D3D11 shader with restrained 1–2 DIP dispersion and a feathered obsidian left pane—sleeping at 0% GPU the moment ripples settle.",
      "craft.c2.kicker": "DETERMINISTIC DSP · ENGINE V2",
      "craft.c2.title": "Three-Layer Anti-Fatigue Evolution",
      "craft.c2.body":
        "Dual-precision phase accumulators eliminate fixed-length loops. Euclidean/Markov micro-phrasing, ~6-minute meso tidal breath, and ~58-minute harmonic drift keep the soundscape alive without ever pulling you out of flow.",
      "craft.c3.kicker": "PRIVACY-FIRST · ZERO CLOUD",
      "craft.c3.title": "Copyright-Clean & Local by Default",
      "craft.c3.body":
        "Every soundscape is synthesized deterministically on your CPU—no generative AI black boxes, no streaming trackers, no mandatory login, and zero audio paths or focus logs ever uploaded.",

      "workflows.eyebrow": "DUAL-CORE ARCHITECTURE",
      "workflows.title": "Two distinct ways to protect your desk focus. One calm surface.",
      "workflows.lead":
        "Switch in a single keystroke (⌘L) between endless procedural soundscapes and your own lossless albums wrapped in continuous environmental rain or ember warmth.",

      "mode1.pill": "CORE MODE 01 · ENDLESS SOUNDSCAPES",
      "mode1.title": "5 evolving DSP soundscapes, 3D Sculpt & dual ambient beds.",
      "mode1.copy":
        "Shape the acoustic field directly on the glass without touching a single synthesizer knob. Blend two procedural ambient textures simultaneously and save your exact mix as a portable <code>.swellpreset</code> recipe.",
      "mode1.li1":
        "<strong>5 Soundscape Families</strong> — Focus, Deep Work, Light Flow, Calm Reading, and Reset · Breathe, running endlessly with smooth equal-power crossfades.",
      "mode1.li2":
        "<strong>Real-Time 3D Sculpt</strong> — 1-pole smoothed Density, Warmth, and Pulse sliders tuned for zero zipper noise and instant ripple feedback.",
      "mode1.li3":
        "<strong>Dual-Layer Ambient Beds</strong> — Mix 7 procedural textures (Pink, Brown, Rain, Wind, Stream, Ember) two at a time—like Rain 22% + Ember 14%.",
      "mode1.li4":
        "<strong>Shareable <code>.swellpreset</code> Recipes</strong> — Export JSON recipes in one click or drag-and-drop a teammate's file straight onto the glass.",
      "mode1.caption":
        "Real Metal capture · S2 Inline 3D Sculpt, Dual-Layer Ambient Bed & saved .swellpreset recipes",

      "mode2.pill": "CORE MODE 02 · LOCAL LOSSLESS × AMBIENT BED",
      "mode2.title": "Your local FLAC & WAV albums, cushioned by continuous rain.",
      "mode2.copy":
        "Already own instrumental albums you love—Sakamoto, classical, jazz, post-rock, or film scores? Drop your folder onto Swell and layer gentle rain, wind, or brown noise underneath through a unified 48 kHz master bus.",
      "mode2.li1":
        "<strong>Pure-Go Lossless Engine</strong> — Native decoding, embedded artwork, and metadata (UTF-8 / UTF-16 / GB18030) for FLAC, WAV, AIFF, MP3, M4A, and Ogg Vorbis.",
      "mode2.li2":
        "<strong>Continuous Bed Across Track Gaps</strong> — When one track ends and the next begins, your rain or wind bed stays steady so silence never breaks your concentration.",
      "mode2.li3":
        "<strong>ReplayGain Loudness Matching</strong> — Reads track and album ReplayGain tags automatically to prevent jarring volume jumps between releases.",
      "mode2.li4":
        "<strong>Per-Album Mix Memory</strong> — Pin a favorite ambient ratio to any album (e.g., 22% Rain for piano trios) and Swell restores it whenever you return.",
      "mode2.caption":
        "Real Metal capture · S3 24-bit/96 kHz FLAC with continuous 22% Rain overlay, ReplayGain & Album Mix pin",

      "flow.eyebrow": "WORKFLOW EMBEDDING · SHORTCUTS & AUTOMATION",
      "flow.title": "Quiet in the Menu Bar. Scriptable from Shortcuts and Raycast.",
      "flow.lead":
        "Control Swell without leaving full-screen code or design tools. Tuck the window away at 0% GPU, trigger scenes via global keys or <code>swell://</code> URLs, and wrap sessions with a calm 4:5 recap card.",
      "flow.menubar.tag": "NATIVE TRAY & HOTKEYS",
      "flow.menubar.title": "Menu Bar & Zero-Conflict Shortcuts",
      "flow.menubar.body":
        "A monochrome Retina ripple icon lives in your macOS Menu Bar or Windows Tray with an optional live countdown. Built-in shortcuts avoid collisions with VS Code, Cursor, Xcode, and Figma.",
      "flow.kbd.globalPlay": "Global Play / Pause from any app",
      "flow.kbd.globalReset": "Global 3-min Reset / Breathe sanctuary",
      "flow.kbd.globalWin": "Summon or hide window (0% GPU hidden)",
      "flow.kbd.core": "Switch Core · 3D Sculpt · Toggle Ambient Bed",
      "flow.kbd.zen": "Toggle Zen Desk Presentation Mode",

      "flow.auto.tag": "DEEP LINK AUTOMATION",
      "flow.auto.title": "<code>swell://</code> for Shortcuts & Raycast",
      "flow.auto.body":
        "Wire Swell directly into macOS Focus Modes, Apple Shortcuts, Raycast Quicklinks, or shell aliases. Click any command below to copy.",
      "flow.uri.deep": "45m Deep Work + Rain 25% + Ember 14%",
      "flow.uri.reset": "3-minute 4-7-8 Reset Breathe pause",
      "flow.uri.library": "Local lossless album + 22% Rain overlay",
      "flow.uri.zen": "Toggle side-display Zen Presentation Mode",

      "flow.recap.tag": "GENTLE FOCUS RITUALS · 100% LOCAL",
      "flow.recap.title":
        "No streaks, no harsh alarms—just a singing-bowl fade and a watermark-free 4:5 recap card.",
      "flow.recap.body":
        "Choose 25 / 45 / 60 / 90 min countdowns or open-ended ∞ Flow. Sessions close with a soft singing-bowl fadeout, transition cleanly into a 3-minute concentric ripple Reset (4-4-6, 4-7-8, or Box 4-4-4-4), and let you export a crisp 1080×1350 GPU-rendered summary card stored strictly on your machine.",
      "flow.recap.p1": "Auto-pause on Bluetooth disconnect & sleep",
      "flow.recap.p2": "Zero cloud tracking or broken-streak guilt",
      "flow.recap.p3": "1080×1350 PNG export",

      "pricing.eyebrow": "TRANSPARENT PRICING · ZERO DARK PATTERNS",
      "pricing.title": "Honest software pricing. Keep it forever or subscribe lightly.",
      "pricing.lead":
        "Same clear prices everywhere. Start a 7-day full Pro trial with no credit card required—when it ends, Swell quietly returns to Free Forever without touching your local music library.",
      "pricing.trust1": "7-Day Trial · No Credit Card",
      "pricing.trust2": "Auto-Reverts to Free Forever",
      "pricing.trust3": "Up to 3 Personal Computers",
      "pricing.trust4": "Paddle · Mac App Store · Setapp · CN Keys",
      "pricing.earlyTag": "Early Bird",

      "pricing.free.eyebrow": "PERMANENT FREE TIER",
      "pricing.free.name": "Free Forever",
      "pricing.free.period": "forever · no daily limit",
      "pricing.free.note": "No ads, no 90-minute cutoff, no mandatory account.",
      "pricing.free.f1": "Endless Focus & Deep Work DSP soundscapes",
      "pricing.free.f2": "Complete local lossless library (FLAC / WAV / AIFF / M4A / MP3 / Ogg)",
      "pricing.free.f3": "Pink Noise & Rain beds + basic Rain overlay on local music",
      "pricing.free.f4": "25 / 45 min light timer + 3-min Reset Breathe",
      "pricing.free.f5": "Golden Karesansui liquid-glass flagship theme",
      "pricing.free.f6": "Non-blocking 3-minute live previews of any Pro scene",
      "pricing.free.cta": "Download Free (8.4 MB DMG)",

      "pricing.annual.eyebrow": "EARLY BIRD · FLEXIBLE",
      "pricing.annual.name": "Pro Annual",
      "pricing.annual.cta": "Reserve Pro Annual via Paddle",

      "pricing.pro.f1": "All 5 soundscapes + future soundscape families",
      "pricing.pro.f2": "3D Sculpt (Density / Warmth / Pulse) + <code>.swellpreset</code> export",
      "pricing.pro.f3": "All 7 Ambient Beds + Dual-Layer Mixing (e.g. Rain + Ember)",
      "pricing.pro.f4": "Per-Album Mix memory & ReplayGain loudness matching",
      "pricing.pro.f5": "Full Menu Bar, custom global hotkeys, <code>swell://</code> & 4:5 Recap Card",
      "pricing.pro.f6": "4 GPU Material Themes · 3 personal computers · all major updates",

      "pricing.lifetime.eyebrow": "ONE-TIME OWNERSHIP",
      "pricing.lifetime.name": "Pro Lifetime v1",
      "pricing.lifetime.period": "one-time",
      "pricing.lifetime.cta": "Reserve Lifetime v1 via Paddle",

      "pricing.life.f1": "Everything in Pro Annual across all Swell v1.x releases",
      "pricing.life.f2": "Offline Ed25519 license key (<code>SWELL-V1-...</code>) — zero cloud lock-in",
      "pricing.life.f3": "Valid on up to 3 personal macOS / Windows / Linux machines",
      "pricing.life.f4": "Permanent v1 ownership guarantee — zero retroactive paywalls",
      "pricing.life.f5": "50% loyalty discount if you ever upgrade to a future v2.0",
      "pricing.life.f6": "Available via Paddle Direct & CN licensed channels (SSPai / Lizhi)",

      "pricing.proof.tag": "IN-APP REALITY · S6 OVERLAY",
      "pricing.proof.title": "Same honest terms inside the app—plus 4 live GPU material themes.",
      "pricing.proof.body":
        "Activating Swell takes one pasted Ed25519 key with instant local verification. Switch live shader themes on the spot: Golden Karesansui, Kyoto Moss Rain, Nordic Frost, and Obsidian Dusk.",
      "pricing.ch.paddle": "Global Direct · VAT/Tax MoR",
      "pricing.ch.mas": "Sandboxed · Native IAP (Phase 2)",
      "pricing.ch.setapp": "Included Subscription Pool (Phase 2)",
      "pricing.ch.cnTitle": "CN Genuine Keys",
      "pricing.ch.cn": "SSPai / Digital Lizhi Activation",

      "eb.eyebrow": "PHASE 0 / 1 LAUNCH · EARLY BIRD LIST",
      "eb.title": "Lock in Early Bird pricing & get the first notarized build.",
      "eb.desc":
        "Reserve your launch-week Early Bird link ($29/yr · $49 lifetime | ¥68/yr · ¥98 lifetime) and receive release notes when the public DMG drops. One email at launch—no drip marketing sequences.",
      "eb.paddleNote":
        "Paddle.js Checkout hook (<code>window.SwellCheckout</code>) is pre-wired for one-line activation when your live Paddle Price IDs are configured.",
      "eb.emailLabel": "Email address",
      "eb.emailPlaceholder": "you@studio.dev",
      "eb.osLabel": "Primary desktop OS",
      "eb.planLabel": "Preferred option",
      "eb.optLifetime": "Pro Lifetime v1 (Early Bird $49 / ¥98)",
      "eb.optAnnual": "Pro Annual (Early Bird $29/yr / ¥68/yr)",
      "eb.optFree": "Free Forever & Release Notes",
      "eb.noteLabel": "Workflow or audio note (optional)",
      "eb.notePlaceholder": "e.g., FLAC classical library + Rain overlay beside Cursor",
      "eb.submit": "Reserve Early Bird Spot",
      "eb.privacy":
        "Privacy note: This static preview validates and saves your reservation locally in your browser (localStorage) without sending external network requests. Connect your form endpoint or Paddle live IDs before public launch.",
      "eb.successTitle": "Early Bird reservation saved locally",
      "eb.copyReceipt": "Copy Receipt",
      "eb.editAgain": "Edit",
      "eb.errEmailEmpty": "Please enter an email address to save your reservation.",
      "eb.errEmailInvalid": "That does not look like a valid email address.",

      "faq.eyebrow": "TRANSPARENCY · PRIVACY & FAQ",
      "faq.title": "Clear technical principles, honest boundaries.",
      "pledge.p1.title": "Acoustic Utility — Strictly Non-Medical",
      "pledge.p1.body":
        "Swell is a desktop soundscape and acoustic masking utility built to reduce environmental distraction and track-switching friction during desk work. It is not a medical device, health service, or diagnostic tool, and makes no clinical, health, or cognitive-enhancement claims.",
      "pledge.p2.title": "100% On-Device Privacy & Offline DSP",
      "pledge.p2.body":
        "All procedural soundscapes, ambient textures, local FLAC/WAV scanning, and 7-day focus statistics run strictly on your device. No account is required, no library paths leave your machine, and offline Ed25519 keys remain valid in airplane mode.",

      "faq.q1.q": "How does Swell play endlessly offline without generative AI or cloud streaming?",
      "faq.q1.a":
        "Swell runs a deterministic pure-Go DSP engine directly on your CPU at 48 kHz. Dual-precision phase accumulators eliminate fixed track boundaries, while three-layer macro-evolution (Euclidean/Markov phrasing, ~6-minute meso tidal density shifts, and ~58-minute harmonic color arcs) prevents loop fatigue—using under 3% CPU with zero cloud calls and zero generative AI black boxes.",
      "faq.q2.q": "How does Swell achieve 0% idle GPU and an 8.4 MB DMG?",
      "faq.q2.a":
        "Unlike Electron or web-wrapped focus tools that bundle a full Chromium runtime, Swell compiles directly to a native binary in pure Go via MyGo (zero WebView, zero CGO). The 2D liquid-glass wave solver automatically sleeps once surface energy drops below its calm epsilon, and hiding the window to the Menu Bar halts GPU rendering completely.",
      "faq.q3.q": "How do offline Ed25519 license keys and 3-machine activation work?",
      "faq.q3.a":
        "Direct Pro keys (SWELL-V1-...) carry a cryptographically signed Ed25519 payload verified locally inside the app. One license covers up to 3 personal computers across macOS, Windows, and Linux—so your software keeps working offline even on long flights or restricted corporate networks.",
      "faq.q4.q": "What happens after the 7-day Pro trial ends?",
      "faq.q4.a":
        "Direct builds never ask for a credit card to begin the 7-day trial. When day 7 concludes, Swell smoothly reverts to Free Forever: Focus, Deep Work, Pink/Rain beds, and your full local lossless music library continue working without interruption or lockouts.",
      "faq.q5.q": "Are my local FLAC/WAV files, tags, or focus sessions ever uploaded?",
      "faq.q5.a":
        "Never. Folder metadata, ReplayGain tags, saved .swellpreset recipes, and local focus stats stay exclusively in your local application support directory. Optional crash diagnostics are off by default.",
      "faq.q6.q": "Which purchase channels are supported globally and in Mainland China?",
      "faq.q6.a":
        "Global direct purchases are handled by Paddle (Merchant of Record with automatic VAT/GST tax invoices) supporting cards and regional methods. Mac App Store (15% Small Business Program, sandboxed IAP) and Setapp roll out in Phase 2, alongside official Mainland China genuine activation keys via SSPai and Digital Lizhi.",

      "footer.tagline": "Every note lands on the glass.",
      "footer.faq": "FAQ",
      "footer.meta":
        "Pure Go Native · 0% Idle GPU · 100% Offline Deterministic DSP · Non-medical desktop focus soundscape utility.",

      "common.copy": "Copy",
      "common.copied": "Copied",
      "modal.downloadEyebrow": "SWELL V1.0 · NATIVE DESKTOP BUILD",
      "modal.downloadTitle": "Download Swell (8.4 MB DMG)",
      "modal.downloadBody":
        "Pure Go + MyGo native build with zero WebView. Includes Free Forever and an optional 7-day no-card full Pro trial that automatically reverts to Free when complete.",
      "modal.downloadDetails":
        "Package:   Swell-v1.0-macos.dmg (8.4 MB DMG / 16.3 MB .app)\nPlatforms: macOS 13+ (Apple Silicon & Intel) · Windows & Linux native\nAudio:     48 kHz Pure-Go Deterministic DSP + Local FLAC/WAV\nGPU:       Metal / D3D11 / OpenGL · 0% Idle GPU auto-sleep\nStatus:    Phase 0/1 GTM preview — set window.SwellDownload.dmgUrl to point to your signed release CDN.",
      "modal.downloadPrimary": "Reserve First Notarized DMG",
      "modal.downloadDirect": "Start DMG Download",
      "modal.close": "Close",
      "modal.paddleEyebrow": "PADDLE.JS CHECKOUT HOOK",
      "modal.paddleTitle": "Paddle Checkout Ready",
      "modal.paddleBody":
        "This button calls window.SwellCheckout.open(...) and is pre-wired for Paddle Billing. Add your live Paddle clientToken and Price IDs in web/app.js to open the hosted checkout overlay directly.",
      "modal.paddleReserve": "Lock Early Bird Price Now"
    },

    zh: {
      pageTitle: "Swell — 专为桌面深度专注打造的原生液态玻璃声景工作台",
      "a11y.skip": "跳至正文",
      "nav.features": "双核特性",
      "nav.craft": "声学与性能",
      "nav.pricing": "透明定价",
      "nav.shortcuts": "效率与快捷键",
      "nav.earlyBird": "早鸟预约",
      "nav.download": "下载 DMG (8.4 MB)",

      "hero.eyebrow": "纯 GO 原生架构 · MACOS · WINDOWS · LINUX",
      "hero.slogan": "专为桌面深度专注打造的原生液态玻璃声景工作台。",
      "hero.subtitle":
        "100% 端侧无限演进的确定性程序化声景，亦可与你的本地 FLAC/WAV 无损专辑无缝叠层。零 WebView、零信息流打断、零隐藏自动续费。",
      "hero.ctaDownload": "下载 DMG (8.4 MB)",
      "hero.ctaEarlyBird": "预约早鸟席位",
      "hero.ctaPriceHint": "年卡 ¥68 · 买断 ¥98 起",
      "hero.rippleHint": "轻划或点击枯山水背景泛起实时涟漪 · 静默时 0% GPU 休眠",

      "badges.go": "Pure Go 原生",
      "badges.gpu": "0% 静默 GPU",
      "badges.dmg": "8.4 MB DMG",
      "badges.dsp": "100% 离线 DSP",
      "badges.dark": "零暗黑模式",

      "shots.s1.tab": "S1 无限声景",
      "shots.s2.tab": "S2 3D调音+双层底噪",
      "shots.s3.tab": "S3 本地无损×细雨叠层",
      "shots.s4.tab": "S4 Reset 呼吸波纹",
      "shots.s7.tab": "S7 桌搭纯净态",
      "shots.recap.tab": "4:5 回顾卡",

      "native.eyebrow": "为什么坚持原生 · 声学与工艺",
      "native.title": "陪你在 IDE 与设计稿旁静默运行 8 小时，不发热、不抢资源。",
      "native.lead":
        "Swell 采用纯 Go + MyGo 原生渲染管线（零 Electron、零 WebView、零 CGO）。当你暂停播放或将主窗收进菜单栏时，GPU 着色器立即休眠至 0%。",

      "compare.colMetric": "对比维度",
      "compare.colSwellSub": "纯 Go + MyGo 原生应用",
      "compare.colElectron": "Electron / 网页氛围软件",
      "compare.colStreaming": "主流流媒体音乐客户端",
      "compare.r1.k": "安装包与程序体积",
      "compare.r1.s": "16.3 MB 应用 · 8.4 MB DMG",
      "compare.r1.e": "180 – 380 MB+（内置 Chromium）",
      "compare.r1.m": "250 – 650 MB+ 臃肿客户端",
      "compare.r2.k": "静默 / 隐藏窗口 GPU",
      "compare.r2.s": "0% 静默 GPU（波纹自动休眠）",
      "compare.r2.e": "浏览器合成层与 WebGL 持续耗电",
      "compare.r2.m": "动态卡片、视频画布与后台轮询",
      "compare.r3.k": "常驻内存与音频 CPU",
      "compare.r3.s": "< 80 MB 内存 · < 3% DSP CPU",
      "compare.r3.e": "300 – 900 MB 多进程驻留",
      "compare.r3.m": "450 MB – 1.2 GB+ 内存占用",
      "compare.r4.k": "离线与飞航模式",
      "compare.r4.s": "100% 离线 DSP + 本地无损曲库",
      "compare.r4.e": "依赖云端音频流，误关标签即断",
      "compare.r4.m": "强联网 DRM 缓存，离线易失效",
      "compare.r5.k": "认知隔离与防打断",
      "compare.r5.s": "零推荐流、零人声副歌、零弹窗",
      "compare.r5.e": "打卡连胜施压与升级横幅",
      "compare.r5.m": "评论区、歌单推送与自动连播",
      "compare.r6.k": "定价与所有权",
      "compare.r6.s": "永久免费版 + 透明年付 / 可选买断",
      "compare.r6.e": "仅订阅制，试用期暗扣年费高发",
      "compare.r6.m": "持续按月租用或开屏/贴片广告",

      "craft.c1.kicker": "光学物理 · GLASS.KAGE",
      "craft.c1.title": "4×4 三次 B 样条液态玻璃",
      "craft.c1.body":
        "固定 1/60s 的 2D 阻尼波动求解器（160×146 float32）将解析 C¹ 法线送入原生 Metal/D3D11 着色器，呈现克制 1–2 DIP 色散与黑曜石羽化边界；水面平静即自动归零休眠。",
      "craft.c2.kicker": "确定性声学 · AUDIO ENGINE V2",
      "craft.c2.title": "三层宏观防疲劳演进引擎",
      "craft.c2.body":
        "双精度相位累加器彻底消除固定曲长截断；通过欧几里得/马尔可夫微乐句、约 6 分钟织体潮汐呼吸与约 58 分钟泛音缓变，长时间陪伴既不突兀打断，也告别机械复读感。",
      "craft.c3.kicker": "隐私优先 · 零云端依赖",
      "craft.c3.title": "100% 自有算法与端侧本地化",
      "craft.c3.body":
        "所有声景均在本地 CPU 实时确定性合成——不依赖生成式 AI 黑盒，不强迫登录账号，绝不上传你的本地音乐目录或专注统计数据。",

      "workflows.eyebrow": "双核场景与工作流",
      "workflows.title": "两种守护深度专注的方式，收束在同一块静谧玻璃之上。",
      "workflows.lead":
        "按下 ⌘L 一键无缝切换：一边是无限演进的程序化声景，一边是你硬盘里的无损纯音乐专辑叠上细雨或微火底噪。",

      "mode1.pill": "核心模式 01 · 无限程序化声景",
      "mode1.title": "5 大演进声景、3D 实时调音与双层环境底噪。",
      "mode1.copy":
        "无需面对复杂合成器旋钮，在玻璃表面即可直觉微调声场质地；支持同时叠加两层程序化自然底噪，并将配方一键导出为可分享的 <code>.swellpreset</code> 文件。",
      "mode1.li1":
        "<strong>5 大确定性 DSP 声景</strong> — 日常专注、深度攻坚、轻度心流、静谧阅读与呼吸重置，等功率交叉淡化，8 小时以上不断流。",
      "mode1.li2":
        "<strong>实时 3D 调音（Sculpt）</strong> — 密度、暖度、脉动三轴 40ms 单极平滑插值，拖动无爆音并同步触发玻璃涟漪反馈。",
      "mode1.li3":
        "<strong>双层环境底噪混音</strong> — 7 种纯端侧纹理（粉红噪、棕噪、细雨、山风、溪流、微火）支持双层叠加，如「细雨 22% + 微火 14%」。",
      "mode1.li4":
        "<strong>可分享的 <code>.swellpreset</code> 配方</strong> — 一键导出轻量化 JSON 配方，或直接拖放好友分享的配方到窗口即可还原同款声场。",
      "mode1.caption": "真实 Metal GPU 实拍 · S2 3D 实时调音、双层底噪混音与 .swellpreset 配方",

      "mode2.pill": "核心模式 02 · 本地无损 × 连续底噪叠层",
      "mode2.title": "你珍藏的 FLAC / WAV 无损专辑，叠加跨曲不断的细雨底噪。",
      "mode2.copy":
        "硬盘里早已收好坂本龙一、古典、爵士、后摇或影视原声？把文件夹直接拖进 Swell，在统一 48 kHz 混音总线上为本地无损专辑铺一层细雨、山风或棕色噪音。",
      "mode2.li1":
        "<strong>纯 Go 无损曲库解码</strong> — 原生解析 FLAC、WAV、AIFF、MP3（支持 UTF-8 / UTF-16 / GB18030 中文标签）、M4A 与 Ogg Vorbis 及内嵌封面。",
      "mode2.li2":
        "<strong>跨曲目连续底噪掩蔽</strong> — 当专辑切歌出现静音间隙时，底层细雨或山风始终平稳延续，不因突然安静而跳出心流。",
      "mode2.li3":
        "<strong>ReplayGain 响度均衡</strong> — 自动读取音轨与专辑 ReplayGain 标签，告别不同发行版之间惊吓级的音量跳变。",
      "mode2.li4":
        "<strong>专辑专属底噪记忆</strong> — 开启「专辑记忆」后，为特定专辑固定专属底噪配比（例如钢琴三重奏自动叠 22% 细雨），下次切回自动恢复。",
      "mode2.caption": "真实 Metal GPU 实拍 · S3 24-bit/96 kHz 无损播放 × 22% 跨曲连续细雨、ReplayGain 与专辑记忆",

      "flow.eyebrow": "桌面效率嵌入 · 快捷键与自动化",
      "flow.title": "常驻原生菜单栏，原生接入 Shortcuts 与 Raycast。",
      "flow.lead":
        "在全屏编码或设计时无需切出当前窗口：通过菜单栏、全局快捷键或 <code>swell://</code> 自动化指令盲操切换声景，结束时导出纯净 4:5 专注回顾卡。",
      "flow.menubar.tag": "原生菜单栏与全局热键",
      "flow.menubar.title": "Menu Bar 常驻与零冲突快捷键",
      "flow.menubar.body":
        "macOS 菜单栏与 Windows 系统托盘常驻单色 Retina 涟漪图标（可选显示实时倒计时），默认热键避开 VS Code、Cursor、Xcode 与 Figma 高频按键。",
      "flow.kbd.globalPlay": "任意应用内全局播放 / 暂停",
      "flow.kbd.globalReset": "全局一键开启 3 分钟 Reset 呼吸波纹",
      "flow.kbd.globalWin": "呼出或隐藏主窗（隐藏即 0% GPU）",
      "flow.kbd.core": "切换双核模式 · 3D 调音 · 开关底噪",
      "flow.kbd.zen": "切换副屏桌搭纯净态（Zen Mode）",

      "flow.auto.tag": "深度链接自动化",
      "flow.auto.title": "<code>swell://</code> 接入快捷指令与 Raycast",
      "flow.auto.body":
        "可直接绑定至 macOS 专注模式、Apple Shortcuts、Raycast Quicklinks 或终端脚本。点击下方任意命令一键复制。",
      "flow.uri.deep": "45 分钟深度攻坚 + 细雨 25% + 微火 14%",
      "flow.uri.reset": "进入 3 分钟 4-7-8 呼吸微恢复态",
      "flow.uri.library": "切入本地无损曲库并叠加 22% 细雨",
      "flow.uri.zen": "切换副屏极简桌搭纯净展示态",

      "flow.recap.tag": "温和专注仪式 · 100% 本地存储",
      "flow.recap.title": "没有连胜断签焦虑，也没有刺耳闹铃——只有颂钵渐出与无水印 4:5 回顾卡。",
      "flow.recap.body":
        "支持 25 / 45 / 60 / 90 分钟倒计时与正向 ∞ 心流计时；计时结束伴随温润颂钵渐出，可自然转入 3 分钟同心波纹呼吸切换（4-4-6 / 4-7-8 / 4-4-4-4），并一键导出 1080×1350 GPU 渲染的无水印专注回顾卡。",
      "flow.recap.p1": "蓝牙耳机断开与合盖锁屏自动柔和暂停",
      "flow.recap.p2": "零云端打卡与断签焦虑",
      "flow.recap.p3": "一键导出 1080×1350 PNG",

      "pricing.eyebrow": "透明定价 · 零暗黑模式承诺",
      "pricing.title": "明码标价，绝无试用期暗扣。支持按年轻订阅，也支持一次买断。",
      "pricing.lead":
        "官网、端内与各渠道定价透明统一。官网版一键开启 7 天免绑卡完整 Pro 体验，到期自动平滑回归永久免费版，绝不锁死你的本地曲库。",
      "pricing.trust1": "7 天完整体验 · 无需绑卡",
      "pricing.trust2": "到期自动回归永久免费版",
      "pricing.trust3": "支持 3 台个人电脑通用",
      "pricing.trust4": "Paddle · MAS · Setapp · 国内正版激活码",
      "pricing.earlyTag": "早鸟特惠",

      "pricing.free.eyebrow": "永久免费方案",
      "pricing.free.name": "Free Forever 永久免费版",
      "pricing.free.period": "永久免费 · 不限每日时长",
      "pricing.free.note": "零广告、无 90 分钟掐断限制、无需强制注册账号。",
      "pricing.free.f1": "日常专注与深度攻坚 2 大无限演进 DSP 声景",
      "pricing.free.f2": "完整本地无损播放（FLAC / WAV / AIFF / M4A / MP3 / Ogg）",
      "pricing.free.f3": "粉红噪音与细雨底噪 + 本地音乐基础细雨叠层",
      "pricing.free.f4": "25 / 45 分钟轻计时 + 3 分钟基础 Reset 呼吸切换",
      "pricing.free.f5": "标配旗舰「黄金枯山水」液态玻璃主题",
      "pricing.free.f6": "所有 Pro 声景均支持 3 分钟无阻断即时试听",
      "pricing.free.cta": "免费下载 (8.4 MB DMG)",

      "pricing.annual.eyebrow": "早鸟年卡 · 灵活更新",
      "pricing.annual.name": "Pro Annual 年付版",
      "pricing.annual.cta": "通过 Paddle 预约年付早鸟",

      "pricing.pro.f1": "解锁全部 5 大声景及后续新增演进声景家族",
      "pricing.pro.f2": "3D 实时调音（密度/暖度/脉动）+ <code>.swellpreset</code> 配方导出",
      "pricing.pro.f3": "全部 7 种环境底噪 + 双层自由混音（如细雨 + 微火）",
      "pricing.pro.f4": "本地专辑专属底噪记忆 + ReplayGain 响度均衡",
      "pricing.pro.f5": "完整菜单栏控制、自定义全局热键、<code>swell://</code> 与 4:5 回顾卡",
      "pricing.pro.f6": "4 套实时 GPU 材质主题 · 3 台个人电脑 · 订阅期内全版本更新",

      "pricing.lifetime.eyebrow": "一次性买断 · 永久拥有",
      "pricing.lifetime.name": "Pro Lifetime v1 买断版",
      "pricing.lifetime.period": "一次买断",
      "pricing.lifetime.cta": "通过 Paddle 预约 v1 买断",

      "pricing.life.f1": "买断 Swell v1.x 全量 Pro 功能与小版本更新",
      "pricing.life.f2": "离线 Ed25519 加密激活码（<code>SWELL-V1-...</code>），断网永久可用",
      "pricing.life.f3": "个人名下最多 3 台 macOS / Windows / Linux 电脑通用",
      "pricing.life.f4": "老用户权益保护承诺：已购 v1 功能永不回撤",
      "pricing.life.f5": "未来如升级 v2.0 大版本享老用户 50% 专属折扣",
      "pricing.life.f6": "支持海外 Paddle 直购与国内少数派 / 数码荔枝正版激活码",

      "pricing.proof.tag": "端内实景 · S6 授权与主题浮层",
      "pricing.proof.title": "应用内外同一套透明规则，并可实时切换 4 套 GPU 材质主题。",
      "pricing.proof.body":
        "粘贴 Ed25519 密钥即可 0 延迟离线激活，并实时切换黄金枯山水、京都雨夜青苔、北欧雾凇玻璃与暮色黑曜竹林 4 套着色器材质。",
      "pricing.ch.paddle": "全球直付 · 自动税务发票",
      "pricing.ch.mas": "官方沙盒版 · 原生内购（阶段 2）",
      "pricing.ch.setapp": "订阅合集上架规划（阶段 2）",
      "pricing.ch.cnTitle": "国内正版激活码",
      "pricing.ch.cn": "少数派 / 数码荔枝首发核销",

      "eb.eyebrow": "PHASE 0 / 1 发售筹备 · 早鸟预约",
      "eb.title": "锁定早鸟首发价，第一时间获取公证签名安装包。",
      "eb.desc":
        "留下邮箱即可锁定首发早鸟通道（年付 ¥68 / $29 · v1 买断 ¥98 / $49），正式版 DMG 与国内正版激活通道开启时仅发送 1 封通知邮件，零营销轰炸。",
      "eb.paddleNote":
        "已预埋一键接入的 Paddle.js 结账回调（<code>window.SwellCheckout</code>），配置正式 Paddle Price ID 后即可直接唤起官方结账浮层。",
      "eb.emailLabel": "接收通知的电子邮箱",
      "eb.emailPlaceholder": "you@studio.dev",
      "eb.osLabel": "主力桌面系统",
      "eb.planLabel": "意向版本",
      "eb.optLifetime": "Pro Lifetime v1 买断（早鸟 ¥98 / $49）",
      "eb.optAnnual": "Pro Annual 年付（早鸟 ¥68/年 / $29/yr）",
      "eb.optFree": "永久免费版与版本发布通知",
      "eb.noteLabel": "你的使用场景或音频偏好（选填）",
      "eb.notePlaceholder": "例如：在 Cursor 旁听坂本龙一 FLAC 叠 20% 细雨",
      "eb.submit": "提交早鸟预约",
      "eb.privacy":
        "隐私说明：当前静态预演页面仅在你的浏览器本地（localStorage）完成格式校验与预约回执保存，不发送任何虚假外网请求；正式上线前接入后端表单或 Paddle 生产配置即可启用。",
      "eb.successTitle": "早鸟预约已在本地校验并记录",
      "eb.copyReceipt": "复制预约回执",
      "eb.editAgain": "修改信息",
      "eb.errEmailEmpty": "请填写电子邮箱后再提交预约。",
      "eb.errEmailInvalid": "邮箱格式似乎不正确，请检查后再试。",

      "faq.eyebrow": "合规红线 · 隐私承诺与常见问答",
      "faq.title": "克制诚实的技术原则，清晰透明的产品边界。",
      "pledge.p1.title": "声学掩蔽工具定位 · 严格非医疗化承诺",
      "pledge.p1.body":
        "Swell 是一款用于降低环境杂音与切歌打断、协助桌面日常专注切换的声学掩蔽与程序化声景工具。本软件并非医疗器械或健康诊疗产品，不作任何临床、睡眠或认知功效宣称。",
      "pledge.p2.title": "100% 端侧本地隐私 · 纯离线确定性 DSP",
      "pledge.p2.body":
        "所有声景合成、环境纹理、本地 FLAC/WAV 曲库扫描与 7 日专注统计均 100% 在本机运行。无需强制注册账号，本地文件路径与听歌记录永不上传，离线 Ed25519 授权在飞行模式下依然有效。",

      "faq.q1.q": "不用生成式 AI 也不用联网，Swell 是如何做到无限时长演进不腻的？",
      "faq.q1.a":
        "Swell 在本机 CPU 上以 48 kHz 实时运行纯 Go 确定性 DSP 声景引擎：通过双精度相位累加器消除曲长边界，并以「微乐句欧几里得/马尔可夫演化 + 约 6 分钟中观织体潮汐 + 约 58 分钟宏观泛音缓变」三层机制消除机械循环感，CPU 占用低于 3%，100% 版权洁净且无生成式 AI 黑盒。",
      "faq.q2.q": "为什么安装包只有 8.4 MB DMG，静默时 GPU 占用能做到 0%？",
      "faq.q2.a":
        "Swell 不套壳 Electron 或 Chromium 浏览器，而是用纯 Go + MyGo 直接编译为原生桌面程序（零 WebView、零 CGO）。当液态玻璃波纹能量衰减至静默阈值以下，或窗口隐藏至菜单栏时，渲染循环自动休眠，GPU 占用即刻归零。",
      "faq.q3.q": "离线 Ed25519 激活码和 3 台个人电脑授权如何工作？",
      "faq.q3.a":
        "官网直购及国内正版通道发放的激活码（SWELL-V1-...）内置非对称加密签名，在客户端本地离线验签即可激活，支持个人名下最多 3 台 macOS / Windows / Linux 电脑使用，断网或内网开发环境下亦可持续稳定运行。",
      "faq.q4.q": "7 天免绑卡 Pro 体验到期后会发生什么？",
      "faq.q4.a":
        "官网版开启 7 天完整 Pro 体验无需绑定任何银行卡或支付方式；第 7 天结束后，软件会温和地自动回归永久免费版（日常专注、深度攻坚、粉红噪/细雨及全部本地无损曲库均可继续正常使用），绝无暗扣或锁死本地文件。",
      "faq.q5.q": "我的本地无损曲库路径、封面或专注记录会被上传吗？",
      "faq.q5.a":
        "绝不上传。你的目录索引、ReplayGain 标签、.swellpreset 声景配方和本地 7 日专注统计全部保存在本机应用数据目录；可选崩溃诊断默认关闭。",
      "faq.q6.q": "国内和海外分别可以通过哪些正版渠道获取？",
      "faq.q6.a":
        "海外用户可通过独立官网 Paddle（MoR 一站式全球税务与发票）直接购买，阶段 2 同步上架 Mac App Store（15% 小企业计划沙盒原生内购）与 Setapp；国内用户可关注少数派与数码荔枝首发早鸟正版激活码通道。",

      "footer.tagline": "每一颗音符落在玻璃上。",
      "footer.faq": "常见问答",
      "footer.meta":
        "Pure Go 原生架构 · 0% 静默 GPU · 100% 离线确定性 DSP · 非医疗化桌面专注声景工具。",

      "common.copy": "复制",
      "common.copied": "已复制",
      "modal.downloadEyebrow": "SWELL V1.0 · 原生桌面安装包",
      "modal.downloadTitle": "下载 Swell (8.4 MB DMG)",
      "modal.downloadBody":
        "纯 Go + MyGo 原生构建，零 WebView。内置永久免费版及 7 天免绑卡完整 Pro 体验，到期自动回归免费版。",
      "modal.downloadDetails":
        "安装包体：Swell-v1.0-macos.dmg（8.4 MB DMG / 16.3 MB .app）\n支持平台：macOS 13+（Apple Silicon & Intel）· Windows / Linux 原生\n音频引擎：48 kHz 纯 Go 确定性 DSP + 本地 FLAC/WAV 无损\n图形管线：Metal / D3D11 / OpenGL · 静默 0% GPU 自动休眠\n当前状态：Phase 0/1 预演构建 — 在 web/app.js 配置 window.SwellDownload.dmgUrl 即可直连公证分发 CDN。",
      "modal.downloadPrimary": "预约首批公证安装包",
      "modal.downloadDirect": "立即下载 DMG",
      "modal.close": "关闭",
      "modal.paddleEyebrow": "PADDLE.JS 结账接口预留",
      "modal.paddleTitle": "Paddle Checkout 已预接就绪",
      "modal.paddleBody":
        "该按钮已绑定至 window.SwellCheckout.open(...) 占位回调。接入生产环境 Paddle clientToken 与对应 Price ID 后，即可一键拉起官方结账浮层。",
      "modal.paddleReserve": "前往锁定早鸟价"
    }
  };

  /* ------------------------------------------------------------------------
     2. Currency Pricing Matrix (USD $ / CNY ¥)
     ------------------------------------------------------------------------ */
  var PRICING = {
    USD: {
      freeMain: "$0",
      annualEarly: "$29",
      annualUnit: { en: "/ yr", zh: "/ 年" },
      annualStd: "$39/yr",
      annualNote: {
        en: "Standard $39/yr (or $5.99/mo). Transparent renewal notices.",
        zh: "标准价 $39/年（月付 $5.99），透明续费提醒，随时取消。"
      },
      lifetimeEarly: "$49",
      lifetimeStd: "$79",
      lifetimeNote: {
        en: "Standard $79. Own Swell v1.x permanently—never pulled back.",
        zh: "标准价 $79 一次性买断，永久保有 Swell v1.x 全量功能。"
      },
      heroPriceHint: {
        en: "from $29/yr · $49 lifetime",
        zh: "年付 $29 · 买断 $49 起"
      }
    },
    CNY: {
      freeMain: "¥0",
      annualEarly: "¥68",
      annualUnit: { en: "/ yr", zh: "/ 年" },
      annualStd: "¥88/年",
      annualNote: {
        en: "Standard ¥88/yr. Single-year pass—no hidden auto-renewals.",
        zh: "标准价 ¥88/年（早鸟 ¥68），不偷偷自动续费，支持正版激活码。"
      },
      lifetimeEarly: "¥98",
      lifetimeStd: "¥128",
      lifetimeNote: {
        en: "Standard ¥128 one-time. Own Swell v1.x permanently across 3 devices.",
        zh: "标准价 ¥128（早鸟 ¥98）一次买断，3 台设备永久离线保有。"
      },
      heroPriceHint: {
        en: "from ¥68/yr · ¥98 lifetime",
        zh: "年卡 ¥68 · 买断 ¥98 起"
      }
    }
  };

  /* ------------------------------------------------------------------------
     3. Real Metal GPU Screenshot Showcase Catalog
     ------------------------------------------------------------------------ */
  var SHOTS = [
    {
      id: "s1",
      src: "./shots/s1_soundscape.jpg",
      width: 1280,
      height: 800,
      aspect: "landscape",
      badge: {
        en: "REAL METAL GPU CAPTURE · S1 · 1280×800",
        zh: "真实 METAL GPU 实拍 · S1 · 1280×800"
      },
      title: {
        en: "S1 · Endless Procedural Soundscapes",
        zh: "S1 · 无限演进程序化声景"
      },
      desc: {
        en: "Opens ready to play offline in 0 ms. 5 deterministic DSP scenes, 9-band FFT pulse, light focus timer, and 36% open ripple stage.",
        zh: "0ms 离线即播。5 大确定性 DSP 声景、9 段 FFT 脉冲、琥珀金轻计时器，完整守卫底部 36% 物理波纹留白。"
      }
    },
    {
      id: "s2",
      src: "./shots/s2_sculpt_bed.jpg",
      width: 1280,
      height: 800,
      aspect: "landscape",
      badge: {
        en: "REAL METAL GPU CAPTURE · S2 · 1280×800",
        zh: "真实 METAL GPU 实拍 · S2 · 1280×800"
      },
      title: {
        en: "S2 · Inline 3D Sculpt & Dual Ambient Bed",
        zh: "S2 · 原位 3D 调音与双层环境底噪"
      },
      desc: {
        en: "Shape Density, Warmth, and Pulse smoothly in place, stack two environmental textures (Rain 22% + Ember 14%), and save .swellpreset recipes.",
        zh: "原地平滑微调密度、暖度与脉动，自由叠放两层环境底噪（细雨 22% + 微火 14%），一键保存导出 .swellpreset 配方。"
      }
    },
    {
      id: "s3",
      src: "./shots/s3_local_bed.jpg",
      width: 1280,
      height: 800,
      aspect: "landscape",
      badge: {
        en: "REAL METAL GPU CAPTURE · S3 · 1280×800",
        zh: "真实 METAL GPU 实拍 · S3 · 1280×800"
      },
      title: {
        en: "S3 · Local Lossless FLAC × Continuous Rain Bed",
        zh: "S3 · 本地无损 FLAC × 跨曲连续细雨叠层"
      },
      desc: {
        en: "24-bit/96 kHz local playback with ReplayGain matching, continuous ambient rain across silent track gaps, and per-album mix memory.",
        zh: "24-bit/96 kHz 本地无损解码，内置 ReplayGain 响度均衡、切歌不断流的 22% 细雨底噪与专辑专属记忆开关。"
      }
    },
    {
      id: "s4",
      src: "./shots/s4_reset_breathe.jpg",
      width: 1280,
      height: 800,
      aspect: "landscape",
      badge: {
        en: "REAL METAL GPU CAPTURE · S4 · 1280×800",
        zh: "真实 METAL GPU 实拍 · S4 · 1280×800"
      },
      title: {
        en: "S4 · Reset / Breathe Concentric Ripple Sanctuary",
        zh: "S4 · Reset 呼吸微恢复同心波纹圣所"
      },
      desc: {
        en: "A 3-minute visual and acoustic transition between work blocks. Concentric wave ripples expand and settle cleanly in sync with 4-4-6, 4-7-8, or 4-4-4-4 pacing.",
        zh: "工作间隙 3 分钟安静换挡：同心物理波纹随 4-4-6 / 4-7-8 / 4-4-4-4 节奏柔和涌动与归零，结束自动渐隐复位。"
      }
    },
    {
      id: "s7",
      src: "./shots/s7_zen_mode.jpg",
      width: 1280,
      height: 800,
      aspect: "landscape",
      badge: {
        en: "REAL METAL GPU CAPTURE · S7 · 1280×800",
        zh: "真实 METAL GPU 实拍 · S7 · 1280×800"
      },
      title: {
        en: "S7 · Zen Desk Presentation Mode (⌘⇧Z)",
        zh: "S7 · 副屏桌搭纯净态 (⌘⇧Z)"
      },
      desc: {
        en: "Fades secondary controls away so over 75% of the thick liquid-glass surface stays open for FFT raindrop ripples on your side display.",
        zh: "一键隐去全部次级控件，将超过 75% 的厚液态玻璃与枯山水折射水面交还给副屏桌搭与实时音符涟漪。"
      }
    },
    {
      id: "recap",
      src: "./shots/recap_card.jpg",
      width: 1080,
      height: 1350,
      aspect: "portrait",
      badge: {
        en: "GPU EXPORTED CARD · 4:5 · 1080×1350 PNG",
        zh: "GPU 原生导出回顾卡 · 4:5 · 1080×1350 PNG"
      },
      title: {
        en: "4:5 Watermark-Free Calm Recap Card",
        zh: "4:5 无水印静谧专注回顾卡"
      },
      desc: {
        en: "Rendered locally on your GPU from 100% on-device 7-day focus stats—ready for sharing without noisy QR codes or streak pressure.",
        zh: "完全基于本机 7 日专注统计由 GPU 原生渲染导出，告别丑陋二维码与连胜焦虑，克制适配小红书与 X 分享。"
      }
    }
  ];

  /* ------------------------------------------------------------------------
     4. Application State & Safe Storage Helpers
     ------------------------------------------------------------------------ */
  var state = {
    lang: "en",
    currency: "USD",
    shotIndex: 0
  };

  function safeStorageGet(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (_) {
      return null;
    }
  }

  function safeStorageSet(key, value) {
    try {
      window.localStorage.setItem(key, value);
    } catch (_) {
      /* ignore restricted file:// storage errors */
    }
  }

  function safeStorageRemove(key) {
    try {
      window.localStorage.removeItem(key);
    } catch (_) {
      /* ignore */
    }
  }

  function t(key) {
    var dict = I18N[state.lang] || I18N.en;
    return dict[key] !== undefined ? dict[key] : (I18N.en[key] || "");
  }

  function applyTranslations() {
    var html = document.documentElement;
    html.lang = state.lang === "zh" ? "zh-CN" : "en";
    html.setAttribute("data-lang", state.lang);
    document.title = t("pageTitle");

    var nodes = document.querySelectorAll("[data-i18n]");
    for (var i = 0; i < nodes.length; i++) {
      var el = nodes[i];
      var key = el.getAttribute("data-i18n");
      var val = t(key);
      if (val) {
        if (val.indexOf("<") !== -1) {
          el.innerHTML = val;
        } else {
          el.textContent = val;
        }
      }
    }

    var phNodes = document.querySelectorAll("[data-i18n-placeholder]");
    for (var j = 0; j < phNodes.length; j++) {
      var input = phNodes[j];
      var pKey = input.getAttribute("data-i18n-placeholder");
      var pVal = t(pKey);
      if (pVal) {
        input.setAttribute("placeholder", pVal);
      }
    }

    // Update lang toggle active state
    var langBtns = document.querySelectorAll("[data-set-lang]");
    for (var k = 0; k < langBtns.length; k++) {
      var btn = langBtns[k];
      var active = btn.getAttribute("data-set-lang") === state.lang;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-pressed", active ? "true" : "false");
    }

    applyCurrency();
    renderShot(state.shotIndex, false);
    restoreSavedReservation();
  }

  function applyCurrency() {
    var c = PRICING[state.currency] || PRICING.USD;
    var map = {
      freeMain: c.freeMain,
      annualEarly: c.annualEarly,
      annualUnit: c.annualUnit[state.lang],
      annualStd: c.annualStd,
      annualNote: c.annualNote[state.lang],
      lifetimeEarly: c.lifetimeEarly,
      lifetimeStd: c.lifetimeStd,
      lifetimeNote: c.lifetimeNote[state.lang]
    };

    var pNodes = document.querySelectorAll("[data-price-key]");
    for (var i = 0; i < pNodes.length; i++) {
      var el = pNodes[i];
      var key = el.getAttribute("data-price-key");
      if (map[key] !== undefined) {
        el.textContent = map[key];
      }
    }

    var hintEl = document.querySelector('[data-i18n="hero.ctaPriceHint"]');
    if (hintEl) {
      hintEl.textContent = c.heroPriceHint[state.lang];
    }

    var currBtns = document.querySelectorAll("[data-set-currency]");
    for (var j = 0; j < currBtns.length; j++) {
      var btn = currBtns[j];
      var active = btn.getAttribute("data-set-currency") === state.currency;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-pressed", active ? "true" : "false");
    }
  }

  function setLanguage(lang, syncCurrency) {
    state.lang = lang === "zh" ? "zh" : "en";
    if (syncCurrency !== false) {
      state.currency = state.lang === "zh" ? "CNY" : "USD";
    }
    safeStorageSet("swell_web_lang", state.lang);
    safeStorageSet("swell_web_currency", state.currency);
    applyTranslations();
  }

  function setCurrency(currency) {
    state.currency = currency === "CNY" ? "CNY" : "USD";
    safeStorageSet("swell_web_currency", state.currency);
    applyCurrency();
  }

  /* ------------------------------------------------------------------------
     5. Real-Time Physical Water-Ripple Canvas (Hero Backdrop)
        - Restrained obsidian-silver + warm amber liquid specular highlights
        - Respects prefers-reduced-motion
        - Auto-sleeps with 0 active animation frames when ripples settle
     ------------------------------------------------------------------------ */
  var rippleController = {
    drop: function () {}
  };

  function initRippleCanvas() {
    var canvas = document.getElementById("ripple-canvas");
    var hero = document.getElementById("hero");
    if (!canvas || !hero) return;

    var ctx = canvas.getContext("2d");
    if (!ctx) return;

    var reducedMotionQuery = window.matchMedia
      ? window.matchMedia("(prefers-reduced-motion: reduce)")
      : { matches: false };
    var prefersReduced = reducedMotionQuery.matches;

    var ripples = [];
    var rafId = 0;
    var width = 0;
    var height = 0;
    var dpr = 1;
    var lastMoveTime = 0;
    var lastX = 0;
    var lastY = 0;

    function resize() {
      var rect = hero.getBoundingClientRect();
      width = Math.max(1, Math.floor(rect.width));
      height = Math.max(1, Math.floor(rect.height));
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.floor(width * dpr);
      canvas.height = Math.floor(height * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    }

    function stopLoop() {
      if (rafId) {
        window.cancelAnimationFrame(rafId);
        rafId = 0;
      }
    }

    function drawFrame(now) {
      rafId = 0;
      ctx.clearRect(0, 0, width, height);

      if (prefersReduced || document.hidden || ripples.length === 0) {
        ripples.length = 0;
        return;
      }

      var next = [];
      for (var i = 0; i < ripples.length; i++) {
        var r = ripples[i];
        var age = (now - r.born) / 1000;
        if (age >= r.life) continue;

        var progress = age / r.life;
        // Exponential viscous damping echoing wave.go (0.981 feel)
        var easeOut = 1 - Math.pow(1 - progress, 2.35);
        var radius = r.r0 + easeOut * r.maxR;
        var energy = Math.pow(1 - progress, 1.85) * r.strength;
        if (energy < 0.008) continue;

        // Primary outer specular crest
        ctx.save();
        ctx.beginPath();
        ctx.arc(r.x, r.y, radius, 0, Math.PI * 2);
        ctx.strokeStyle = "rgba(255, 248, 238, " + (energy * 0.24).toFixed(4) + ")";
        ctx.lineWidth = Math.max(0.8, (1 - progress * 0.55) * r.thickness);
        ctx.stroke();

        // Warm amber caustic secondary ring slightly trailing
        if (radius > 14) {
          ctx.beginPath();
          ctx.arc(r.x, r.y, radius * 0.84, 0, Math.PI * 2);
          ctx.strokeStyle = "rgba(253, 188, 117, " + (energy * 0.16).toFixed(4) + ")";
          ctx.lineWidth = Math.max(0.6, (1 - progress * 0.65) * (r.thickness * 0.72));
          ctx.stroke();
        }

        // Directional top-left rim specular arc (glass.kage directional highlight)
        if (radius > 10) {
          ctx.beginPath();
          ctx.arc(r.x, r.y, radius, Math.PI * 0.92, Math.PI * 1.62);
          ctx.strokeStyle = "rgba(255, 252, 245, " + (energy * 0.34).toFixed(4) + ")";
          ctx.lineWidth = Math.max(0.9, (1 - progress * 0.5) * (r.thickness * 1.05));
          ctx.stroke();
        }

        // Faint radial sheen on fresh clicks
        if (r.glow && progress < 0.35) {
          var glowAlpha = (1 - progress / 0.35) * energy * 0.11;
          var grad = ctx.createRadialGradient(r.x, r.y, 0, r.x, r.y, radius * 0.7);
          grad.addColorStop(0, "rgba(253, 188, 117, " + glowAlpha.toFixed(4) + ")");
          grad.addColorStop(1, "rgba(253, 188, 117, 0)");
          ctx.fillStyle = grad;
          ctx.beginPath();
          ctx.arc(r.x, r.y, radius * 0.7, 0, Math.PI * 2);
          ctx.fill();
        }

        ctx.restore();
        next.push(r);
      }

      ripples = next;
      if (ripples.length > 0 && !prefersReduced && !document.hidden) {
        rafId = window.requestAnimationFrame(drawFrame);
      }
    }

    function spawnRipple(x, y, opts) {
      if (prefersReduced || document.hidden) return;
      opts = opts || {};
      if (ripples.length >= 22) {
        ripples.shift();
      }
      ripples.push({
        x: x,
        y: y,
        r0: opts.r0 || 6,
        maxR: opts.maxR || 140,
        life: opts.life || 2.1,
        strength: opts.strength || 0.75,
        thickness: opts.thickness || 1.7,
        glow: Boolean(opts.glow),
        born: window.performance ? window.performance.now() : Date.now()
      });
      if (!rafId) {
        rafId = window.requestAnimationFrame(drawFrame);
      }
    }

    rippleController.drop = function (nx, ny, resonant) {
      if (!width || !height) resize();
      spawnRipple(nx * width, ny * height, {
        r0: 8,
        maxR: resonant ? 230 : 155,
        life: resonant ? 2.6 : 1.95,
        strength: resonant ? 0.92 : 0.62,
        thickness: resonant ? 2.0 : 1.5,
        glow: Boolean(resonant)
      });
    };

    hero.addEventListener(
      "pointermove",
      function (ev) {
        if (prefersReduced || ev.pointerType === "touch") return;
        var now = window.performance ? window.performance.now() : Date.now();
        if (now - lastMoveTime < 75) return;
        var rect = hero.getBoundingClientRect();
        var x = ev.clientX - rect.left;
        var y = ev.clientY - rect.top;
        var dist = Math.hypot(x - lastX, y - lastY);
        if (dist < 26) return;
        lastMoveTime = now;
        lastX = x;
        lastY = y;
        var speedScale = Math.min(1.25, 0.55 + dist / 140);
        spawnRipple(x, y, {
          r0: 5,
          maxR: 92 + speedScale * 54,
          life: 1.75,
          strength: 0.42 * speedScale,
          thickness: 1.35,
          glow: false
        });
      },
      { passive: true }
    );

    hero.addEventListener(
      "pointerdown",
      function (ev) {
        if (prefersReduced) return;
        var rect = hero.getBoundingClientRect();
        spawnRipple(ev.clientX - rect.left, ev.clientY - rect.top, {
          r0: 6,
          maxR: 215,
          life: 2.5,
          strength: 0.92,
          thickness: 1.95,
          glow: true
        });
      },
      { passive: true }
    );

    window.addEventListener("resize", resize, { passive: true });
    document.addEventListener("visibilitychange", function () {
      if (document.hidden) {
        stopLoop();
        ripples.length = 0;
        ctx.clearRect(0, 0, width, height);
      }
    });

    if (reducedMotionQuery.addEventListener) {
      reducedMotionQuery.addEventListener("change", function (ev) {
        prefersReduced = ev.matches;
        if (prefersReduced) {
          stopLoop();
          ripples.length = 0;
          ctx.clearRect(0, 0, width, height);
        }
      });
    }

    resize();

    // One calm welcome ripple over the Karesansui garden, then immediate 0% idle sleep
    if (!prefersReduced) {
      window.setTimeout(function () {
        rippleController.drop(0.5, 0.34, true);
      }, 360);
    }
  }

  /* ------------------------------------------------------------------------
     6. Hero Switchable Real Metal GPU Screenshot Showcase
     ------------------------------------------------------------------------ */
  var fadeTimer = 0;

  function renderShot(index, animate) {
    var safeIndex = ((index % SHOTS.length) + SHOTS.length) % SHOTS.length;
    state.shotIndex = safeIndex;
    var shot = SHOTS[safeIndex];

    var stage = document.getElementById("showcase-stage");
    var img = document.getElementById("showcase-img");
    var badge = document.getElementById("showcase-badge");
    var title = document.getElementById("showcase-title");
    var desc = document.getElementById("showcase-desc");

    if (!stage || !img) return;

    if (badge) badge.textContent = shot.badge[state.lang];
    if (title) title.textContent = shot.title[state.lang];
    if (desc) desc.textContent = shot.desc[state.lang];

    var tabs = document.querySelectorAll(".showcase-tab");
    for (var i = 0; i < tabs.length; i++) {
      var tab = tabs[i];
      var isActive = tab.getAttribute("data-shot") === shot.id;
      tab.classList.toggle("is-active", isActive);
      tab.setAttribute("aria-selected", isActive ? "true" : "false");
    }

    var swapSource = function () {
      stage.setAttribute("data-aspect", shot.aspect);
      img.src = shot.src;
      img.width = shot.width;
      img.height = shot.height;
      img.alt = shot.title[state.lang];
      img.classList.remove("is-fading");
    };

    if (animate && img.getAttribute("src") !== shot.src) {
      window.clearTimeout(fadeTimer);
      img.classList.add("is-fading");
      fadeTimer = window.setTimeout(swapSource, 130);
    } else {
      swapSource();
    }
  }

  function initShowcase() {
    var tabs = document.querySelectorAll(".showcase-tab");
    for (var i = 0; i < tabs.length; i++) {
      (function (tab, idx) {
        tab.addEventListener("click", function () {
          renderShot(idx, true);
          rippleController.drop(0.5, 0.56, false);
        });
      })(tabs[i], i);
    }

    var prevBtn = document.getElementById("showcase-prev");
    var nextBtn = document.getElementById("showcase-next");
    if (prevBtn) {
      prevBtn.addEventListener("click", function () {
        renderShot(state.shotIndex - 1, true);
      });
    }
    if (nextBtn) {
      nextBtn.addEventListener("click", function () {
        renderShot(state.shotIndex + 1, true);
      });
    }

    // Keyboard arrow support when focus is inside showcase tabs
    var tablist = document.querySelector(".showcase-tabs");
    if (tablist) {
      tablist.addEventListener("keydown", function (ev) {
        if (ev.key === "ArrowRight") {
          ev.preventDefault();
          renderShot(state.shotIndex + 1, true);
          var nextTab = tabs[state.shotIndex];
          if (nextTab) nextTab.focus();
        } else if (ev.key === "ArrowLeft") {
          ev.preventDefault();
          renderShot(state.shotIndex - 1, true);
          var prevTab = tabs[state.shotIndex];
          if (prevTab) prevTab.focus();
        }
      });
    }

    // Quietly preload secondary captures on idle
    window.setTimeout(function () {
      for (var j = 1; j < SHOTS.length; j++) {
        var pre = new Image();
        pre.src = SHOTS[j].src;
      }
    }, 900);
  }

  /* ------------------------------------------------------------------------
     7. Clipboard Copy Utilities (.swellpreset & swell:// URIs)
     ------------------------------------------------------------------------ */
  function copyText(text, onDone) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard
        .writeText(text)
        .then(function () {
          onDone(true);
        })
        .catch(function () {
          fallbackCopy(text, onDone);
        });
    } else {
      fallbackCopy(text, onDone);
    }
  }

  function fallbackCopy(text, onDone) {
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    var ok = false;
    try {
      ok = document.execCommand("copy");
    } catch (_) {
      ok = false;
    }
    document.body.removeChild(area);
    onDone(ok);
  }

  function initCopyControls() {
    var miniButtons = document.querySelectorAll("[data-copy-target]");
    for (var i = 0; i < miniButtons.length; i++) {
      (function (btn) {
        btn.addEventListener("click", function () {
          var targetId = btn.getAttribute("data-copy-target");
          var targetEl = document.getElementById(targetId);
          if (!targetEl) return;
          copyText(targetEl.textContent.trim(), function () {
            btn.textContent = t("common.copied");
            window.setTimeout(function () {
              btn.textContent = t("common.copy");
            }, 1600);
          });
        });
      })(miniButtons[i]);
    }

    var uriButtons = document.querySelectorAll("[data-copy-text]");
    for (var j = 0; j < uriButtons.length; j++) {
      (function (btn) {
        btn.addEventListener("click", function () {
          var payload = btn.getAttribute("data-copy-text") || "";
          var stateEl = btn.querySelector(".uri-copy-state");
          copyText(payload, function () {
            btn.classList.add("is-copied");
            if (stateEl) stateEl.textContent = t("common.copied");
            window.setTimeout(function () {
              btn.classList.remove("is-copied");
              if (stateEl) stateEl.textContent = t("common.copy");
            }, 1600);
          });
        });
      })(uriButtons[j]);
    }
  }

  /* ------------------------------------------------------------------------
     8. Single-Layer Modal Sheet + Paddle.js Checkout Hook + Download Hook
     ------------------------------------------------------------------------ */
  var modalEl = null;
  var lastFocusedBeforeModal = null;

  function openModal(config) {
    if (!modalEl) return;
    lastFocusedBeforeModal = document.activeElement;

    var eyebrow = document.getElementById("modal-eyebrow");
    var title = document.getElementById("modal-title");
    var body = document.getElementById("modal-body");
    var details = document.getElementById("modal-details");
    var actions = document.getElementById("modal-actions");

    if (eyebrow) eyebrow.textContent = config.eyebrow || "";
    if (title) title.textContent = config.title || "";
    if (body) body.textContent = config.body || "";
    if (details) details.textContent = config.details || "";

    if (actions) {
      actions.innerHTML = "";
      (config.actions || []).forEach(function (act) {
        var btn = document.createElement("button");
        btn.type = "button";
        btn.className = act.className || "btn btn-glass btn-sm";
        btn.textContent = act.label;
        btn.addEventListener("click", function () {
          if (act.onClick) act.onClick();
        });
        actions.appendChild(btn);
      });
    }

    modalEl.hidden = false;
    var closeBtn = document.getElementById("modal-close");
    if (closeBtn) closeBtn.focus();
  }

  function closeModal() {
    if (!modalEl || modalEl.hidden) return;
    modalEl.hidden = true;
    if (lastFocusedBeforeModal && lastFocusedBeforeModal.focus) {
      lastFocusedBeforeModal.focus();
    }
  }

  function scrollToEarlyBird(preselectPlan) {
    closeModal();
    if (preselectPlan) {
      var select = document.getElementById("eb-plan");
      if (select) select.value = preselectPlan;
    }
    var target = document.getElementById("early-bird");
    if (target) {
      target.scrollIntoView({ behavior: "smooth", block: "center" });
    }
    window.setTimeout(function () {
      var emailInput = document.getElementById("eb-email");
      if (emailInput) emailInput.focus();
    }, 420);
  }

  // Configurable Release DMG Hook
  window.SwellDownload = {
    version: "1.0.0",
    dmgUrl: "", // Set to notarized release URL, e.g. "https://releases.swell.audio/Swell-1.0.0-macos.dmg"
    open: function () {
      var directUrl = window.SwellDownload.dmgUrl;
      var actionList = [];
      if (directUrl) {
        actionList.push({
          label: t("modal.downloadDirect"),
          className: "btn btn-amber btn-sm",
          onClick: function () {
            window.location.href = directUrl;
          }
        });
      } else {
        actionList.push({
          label: t("modal.downloadPrimary"),
          className: "btn btn-amber btn-sm",
          onClick: function () {
            scrollToEarlyBird("free_beta");
          }
        });
      }
      actionList.push({
        label: t("modal.close"),
        className: "btn btn-glass btn-sm",
        onClick: closeModal
      });

      openModal({
        eyebrow: t("modal.downloadEyebrow"),
        title: t("modal.downloadTitle"),
        body: t("modal.downloadBody"),
        details: t("modal.downloadDetails"),
        actions: actionList
      });
    }
  };

  // Pre-wired Paddle.js Billing Checkout Stub (window.SwellCheckout)
  var checkoutListeners = [];
  window.SwellCheckout = {
    provider: "paddle",
    environment: "sandbox", // "sandbox" | "production"
    clientToken: "", // Set Paddle Billing client-side token (e.g. "live_...")
    priceIds: {
      pro_annual: "", // Set Paddle Price ID (e.g. "pri_01...")
      pro_lifetime_v1: "" // Set Paddle Price ID (e.g. "pri_01...")
    },
    onCheckoutComplete: function (callback) {
      if (typeof callback === "function") {
        checkoutListeners.push(callback);
      }
    },
    open: function (options) {
      options = options || {};
      var plan = options.plan || "pro_lifetime_v1";
      var currency = options.currency || state.currency;
      var locale = options.locale || state.lang;
      var priceId = window.SwellCheckout.priceIds[plan] || "";

      // Live Paddle.js fast-path once Paddle.js script + token + priceId are configured
      if (window.Paddle && window.SwellCheckout.clientToken && priceId) {
        try {
          if (window.Paddle.Environment && window.SwellCheckout.environment === "sandbox") {
            window.Paddle.Environment.set("sandbox");
          }
          window.Paddle.Initialize({
            token: window.SwellCheckout.clientToken,
            eventCallback: function (ev) {
              if (ev && ev.name === "checkout.completed") {
                checkoutListeners.forEach(function (fn) {
                  fn(ev);
                });
              }
            }
          });
          window.Paddle.Checkout.open({
            items: [{ priceId: priceId, quantity: 1 }],
            settings: {
              displayMode: "overlay",
              theme: "dark",
              locale: locale === "zh" ? "zh" : "en"
            }
          });
          return true;
        } catch (_) {
          /* Fall through to calm preview sheet if Paddle fails to initialize */
        }
      }

      // Honest Phase 0/1 static preview sheet (zero fake credit card input)
      var c = PRICING[currency] || PRICING.USD;
      var planLabel =
        plan === "pro_annual"
          ? (state.lang === "zh" ? "Pro Annual 年付早鸟" : "Pro Annual (Early Bird)")
          : (state.lang === "zh" ? "Pro Lifetime v1 买断早鸟" : "Pro Lifetime v1 (Early Bird)");
      var displayPrice =
        plan === "pro_annual"
          ? c.annualEarly + " " + c.annualUnit[state.lang] + " (" + c.annualStd + ")"
          : c.lifetimeEarly + " (" + c.lifetimeStd + ")";

      var details =
        "Hook:      window.SwellCheckout.open({ plan: \"" + plan + "\", currency: \"" + currency + "\" })\n" +
        "Plan:      " + planLabel + "\n" +
        "Price:     " + displayPrice + "\n" +
        "Devices:   Up to 3 personal computers · Offline Ed25519 Key\n" +
        "Status:    Awaiting live Paddle.js clientToken & priceIds." + plan;

      openModal({
        eyebrow: t("modal.paddleEyebrow"),
        title: t("modal.paddleTitle") + " — " + planLabel,
        body: t("modal.paddleBody"),
        details: details,
        actions: [
          {
            label: t("modal.paddleReserve"),
            className: "btn btn-amber btn-sm",
            onClick: function () {
              scrollToEarlyBird(plan);
            }
          },
          {
            label: t("modal.close"),
            className: "btn btn-glass btn-sm",
            onClick: closeModal
          }
        ]
      });
      return false;
    }
  };

  function initModalAndButtons() {
    modalEl = document.getElementById("swell-modal");
    var closeBtn = document.getElementById("modal-close");
    if (closeBtn) {
      closeBtn.addEventListener("click", closeModal);
    }
    if (modalEl) {
      modalEl.addEventListener("click", function (ev) {
        if (ev.target === modalEl) closeModal();
      });
    }
    document.addEventListener("keydown", function (ev) {
      if (ev.key === "Escape") closeModal();
    });

    var dlButtons = document.querySelectorAll("[data-open-download]");
    for (var i = 0; i < dlButtons.length; i++) {
      dlButtons[i].addEventListener("click", function () {
        window.SwellDownload.open();
      });
    }

    var checkoutButtons = document.querySelectorAll("[data-checkout-plan]");
    for (var j = 0; j < checkoutButtons.length; j++) {
      (function (btn) {
        btn.addEventListener("click", function () {
          var plan = btn.getAttribute("data-checkout-plan");
          window.SwellCheckout.open({
            plan: plan,
            currency: state.currency,
            locale: state.lang
          });
        });
      })(checkoutButtons[j]);
    }
  }

  /* ------------------------------------------------------------------------
     9. Early Bird Reservation Form (Local Validation & Receipt, Zero Fake Fetch)
     ------------------------------------------------------------------------ */
  var RESERVATION_KEY = "swell_early_bird_reservation_v1";

  function generateReceiptId(email) {
    var hash = 2166136261;
    var seed = email.toLowerCase() + "|swell-v1";
    for (var i = 0; i < seed.length; i++) {
      hash ^= seed.charCodeAt(i);
      hash = Math.imul(hash, 16777619);
    }
    var code = ((hash >>> 0) % 1679616).toString(36).toUpperCase();
    while (code.length < 4) code = "0" + code;
    return "SWELL-EB-" + code;
  }

  function renderReservationStatus(record) {
    var statusBox = document.getElementById("eb-status");
    var detailEl = document.getElementById("eb-status-detail");
    if (!statusBox || !detailEl) return;

    if (!record) {
      statusBox.hidden = true;
      return;
    }

    var summary =
      record.id +
      " | " +
      record.email +
      " | " +
      record.os +
      " | " +
      record.plan +
      (record.note ? " | " + record.note : "");
    detailEl.textContent = summary;
    statusBox.hidden = false;
  }

  function restoreSavedReservation() {
    var raw = safeStorageGet(RESERVATION_KEY);
    if (!raw) return;
    try {
      var parsed = JSON.parse(raw);
      if (parsed && parsed.email && parsed.id) {
        renderReservationStatus(parsed);
      }
    } catch (_) {
      /* ignore malformed local cache */
    }
  }

  function initEarlyBirdForm() {
    var form = document.getElementById("early-bird-form");
    if (!form) return;

    var emailInput = document.getElementById("eb-email");
    var emailError = document.getElementById("eb-email-error");
    var osSelect = document.getElementById("eb-os");
    var planSelect = document.getElementById("eb-plan");
    var noteInput = document.getElementById("eb-note");
    var submitBtn = document.getElementById("eb-submit");
    var copyBtn = document.getElementById("eb-copy-receipt");
    var clearBtn = document.getElementById("eb-clear-receipt");

    var emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

    function setError(msg) {
      if (emailError) emailError.textContent = msg || "";
      if (emailInput) emailInput.setAttribute("aria-invalid", msg ? "true" : "false");
    }

    if (emailInput) {
      emailInput.addEventListener("input", function () {
        if (emailError && emailError.textContent) setError("");
      });
    }

    form.addEventListener("submit", function (ev) {
      ev.preventDefault();
      var email = emailInput ? emailInput.value.trim() : "";
      if (!email) {
        setError(t("eb.errEmailEmpty"));
        if (emailInput) emailInput.focus();
        return;
      }
      if (!emailPattern.test(email)) {
        setError(t("eb.errEmailInvalid"));
        if (emailInput) emailInput.focus();
        return;
      }

      setError("");
      var record = {
        id: generateReceiptId(email),
        email: email,
        os: osSelect ? osSelect.value : "macos",
        plan: planSelect ? planSelect.value : "pro_lifetime_v1",
        note: noteInput ? noteInput.value.trim() : "",
        currency: state.currency,
        savedAt: new Date().toISOString()
      };

      safeStorageSet(RESERVATION_KEY, JSON.stringify(record));
      renderReservationStatus(record);
    });

    if (submitBtn) {
      submitBtn.disabled = false;
    }

    if (copyBtn) {
      copyBtn.addEventListener("click", function () {
        var detailEl = document.getElementById("eb-status-detail");
        if (!detailEl) return;
        copyText(detailEl.textContent, function () {
          copyBtn.textContent = t("common.copied");
          window.setTimeout(function () {
            copyBtn.textContent = t("eb.copyReceipt");
          }, 1600);
        });
      });
    }

    if (clearBtn) {
      clearBtn.addEventListener("click", function () {
        safeStorageRemove(RESERVATION_KEY);
        renderReservationStatus(null);
        if (emailInput) emailInput.focus();
      });
    }
  }

  /* ------------------------------------------------------------------------
     10. Navigation Polish & Bootstrapping
     ------------------------------------------------------------------------ */
  function initNavigation() {
    var header = document.getElementById("site-header");
    var menuBtn = document.getElementById("nav-menu-btn");
    var drawer = document.getElementById("mobile-drawer");

    window.addEventListener(
      "scroll",
      function () {
        if (!header) return;
        header.classList.toggle("is-scrolled", window.scrollY > 24);
      },
      { passive: true }
    );

    if (menuBtn && drawer) {
      menuBtn.addEventListener("click", function () {
        var isOpen = !drawer.hidden;
        drawer.hidden = isOpen;
        menuBtn.setAttribute("aria-expanded", isOpen ? "false" : "true");
      });

      var drawerLinks = drawer.querySelectorAll("a");
      for (var i = 0; i < drawerLinks.length; i++) {
        drawerLinks[i].addEventListener("click", function () {
          drawer.hidden = true;
          menuBtn.setAttribute("aria-expanded", "false");
        });
      }
    }

    var langBtns = document.querySelectorAll("[data-set-lang]");
    for (var j = 0; j < langBtns.length; j++) {
      (function (btn) {
        btn.addEventListener("click", function () {
          setLanguage(btn.getAttribute("data-set-lang"), true);
        });
      })(langBtns[j]);
    }

    var currBtns = document.querySelectorAll("[data-set-currency]");
    for (var k = 0; k < currBtns.length; k++) {
      (function (btn) {
        btn.addEventListener("click", function () {
          setCurrency(btn.getAttribute("data-set-currency"));
        });
      })(currBtns[k]);
    }
  }

  function detectInitialLocale() {
    var params = null;
    try {
      params = new URLSearchParams(window.location.search);
    } catch (_) {
      params = null;
    }

    var urlLang = params ? params.get("lang") : null;
    if (urlLang === "zh" || urlLang === "en") {
      state.lang = urlLang;
      state.currency = urlLang === "zh" ? "CNY" : "USD";
      return;
    }

    var savedLang = safeStorageGet("swell_web_lang");
    var savedCurrency = safeStorageGet("swell_web_currency");
    if (savedLang === "zh" || savedLang === "en") {
      state.lang = savedLang;
      state.currency = savedCurrency === "CNY" || savedCurrency === "USD"
        ? savedCurrency
        : (savedLang === "zh" ? "CNY" : "USD");
      return;
    }

    // Default to EN (matching D1 global-first launch) unless user toggles 中文
    state.lang = "en";
    state.currency = "USD";
  }

  function handleInitialCheckoutQuery() {
    var params = null;
    try {
      params = new URLSearchParams(window.location.search);
    } catch (_) {
      return;
    }
    var plan = params.get("plan");
    if (plan !== "pro_annual" && plan !== "pro_lifetime_v1") {
      return;
    }
    var pricing = document.getElementById("pricing");
    if (pricing && typeof pricing.scrollIntoView === "function") {
      pricing.scrollIntoView({ behavior: "auto", block: "start" });
    }
    if (params.get("checkout") === "1") {
      window.SwellCheckout.open({
        plan: plan,
        currency: state.currency,
        locale: state.lang
      });
    }
  }

  function boot() {
    detectInitialLocale();
    initNavigation();
    initRippleCanvas();
    initShowcase();
    initCopyControls();
    initModalAndButtons();
    initEarlyBirdForm();
    applyTranslations();
    handleInitialCheckoutQuery();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
