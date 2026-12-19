package main

import "fmt"

type uiStrings struct {
	eyebrowSoundscape  string
	eyebrowLibrary     string
	segSoundscapes     string
	segLibrary         string
	secSoundscapes     string
	secSculpt          string
	secLocalStats      string
	secUpNext          string
	secAlbums          string
	btnSculpt          string
	btnStats           string
	btnBackScenes      string
	btnResetDefaults   string
	btnFolder          string
	btnFiles           string
	btnAdd             string
	btnBack            string
	btnEndReset        string
	btnZenExit         string
	btnZenEnter        string
	btnUnlockPro       string
	btnStartTrial      string
	btnActivateKey     string
	btnPlanCurrent     string
	btnPlanIncluded    string
	btnPlanActive      string
	btnBuyAnnual       string
	btnBuyLifetime     string
	btnUpgradeLifetime string
	volSub             string
	bedOff             string
	bedAdd             string
	bedContinuous      string
	albumMixPin        string
	lblDensity         string
	lblWarmth          string
	lblPulse           string
	lblBedLevel        string
	lblBedTone         string
	lblBed2            string
	btnSavePreset      string
	btnExportPreset    string
	btnExportCard      string
	lblToday           string
	lblThisWeek        string
	lblSessions        string
	lblStoredLocally   string
	lblInhale          string
	lblHold            string
	lblExhale          string
	lblPause           string
	licTitle           string
	licSub             string
	licTrialCopy       string
	licThemeHead       string
	licKeyPlaceholder  string
	dropTitle          string
	dropSub            string
	singleTrackMsg     string
}

var stringsEN = uiStrings{
	eyebrowSoundscape:  "SOUNDSCAPE",
	eyebrowLibrary:     "LOCAL LOSSLESS",
	segSoundscapes:     "Soundscapes",
	segLibrary:         "Library",
	secSoundscapes:     "Soundscapes",
	secSculpt:          "Sculpt & Ambient Bed",
	secLocalStats:      "Local Focus Summary",
	secUpNext:          "Up next",
	secAlbums:          "Albums",
	btnSculpt:          "Sculpt",
	btnStats:           "Stats",
	btnBackScenes:      "Scenes",
	btnResetDefaults:   "Reset",
	btnFolder:          "Folder",
	btnFiles:           "Files",
	btnAdd:             "Add",
	btnBack:            "Back",
	btnEndReset:        "End Reset (Esc)",
	btnZenExit:         "Exit Zen (Esc)",
	btnZenEnter:        "Zen Mode",
	btnUnlockPro:       "Unlock Pro",
	btnStartTrial:      "Start 7-Day Trial",
	btnActivateKey:     "Activate Key",
	btnPlanCurrent:     "Current Plan",
	btnPlanIncluded:    "Included",
	btnPlanActive:      "Active Plan",
	btnBuyAnnual:       "Buy · $39/yr",
	btnBuyLifetime:     "Buy · $79",
	btnUpgradeLifetime: "Upgrade · $79",
	volSub:             "Every note lands on the glass",
	bedOff:             "Bed Off",
	bedAdd:             "+ Bed",
	bedContinuous:      "Continuous",
	albumMixPin:        "Album Mix",
	lblDensity:         "Density",
	lblWarmth:          "Warmth",
	lblPulse:           "Pulse",
	lblBedLevel:        "Bed Level",
	lblBedTone:         "Bed Tone",
	lblBed2:            "+ Layer 2",
	btnSavePreset:      "Save",
	btnExportPreset:    "Export",
	btnExportCard:      "Export Calm Card",
	lblToday:           "Today",
	lblThisWeek:        "This Week",
	lblSessions:        "Sessions",
	lblStoredLocally:   "100% Stored Locally · Zero Cloud",
	lblInhale:          "Inhale",
	lblHold:            "Hold",
	lblExhale:          "Exhale",
	lblPause:           "Rest",
	licTitle:           "Simple, transparent pricing — no surprise renewals",
	licSub:             "100% offline procedural DSP · 3 personal devices · Zero dark patterns",
	licTrialCopy:       "Try full Pro for 7 days · No credit card · Auto-downgrades to Free",
	licThemeHead:       "Material Themes (live GPU shader preview)",
	licKeyPlaceholder:  "SWELL-V1-... License Key",
	dropTitle:          "Drop lossless tracks or album folders onto the glass",
	dropSub:            "FLAC · WAV · MP3 · M4A · AAC · OGG · AIFF · ReplayGain & Covers",
	singleTrackMsg:     "Single track in this album",
}

var stringsZH = uiStrings{
	eyebrowSoundscape:  "无限声景",
	eyebrowLibrary:     "本地无损",
	segSoundscapes:     "声景",
	segLibrary:         "曲库",
	secSoundscapes:     "专注声景",
	secSculpt:          "3 维调音与环境底噪",
	secLocalStats:      "本地专注统计",
	secUpNext:          "接下来",
	secAlbums:          "本地专辑",
	btnSculpt:          "3D 调音",
	btnStats:           "统计",
	btnBackScenes:      "声景",
	btnResetDefaults:   "重置",
	btnFolder:          "文件夹",
	btnFiles:           "文件",
	btnAdd:             "添加",
	btnBack:            "返回",
	btnEndReset:        "结束呼吸 (Esc)",
	btnZenExit:         "退出纯净态 (Esc)",
	btnZenEnter:        "桌搭纯净态",
	btnUnlockPro:       "了解 Pro / 买断",
	btnStartTrial:      "开启 7 天免绑卡体验",
	btnActivateKey:     "激活密钥",
	btnPlanCurrent:     "当前版本",
	btnPlanIncluded:    "已包含",
	btnPlanActive:      "已激活",
	btnBuyAnnual:       "购买 · ¥88/年",
	btnBuyLifetime:     "买断 · ¥128",
	btnUpgradeLifetime: "升级买断 · ¥128",
	volSub:             "每一颗音符落在玻璃上",
	bedOff:             "底噪关",
	bedAdd:             "+ 底噪",
	bedContinuous:      "跨曲连续",
	albumMixPin:        "专辑记忆",
	lblDensity:         "密度",
	lblWarmth:          "暖度",
	lblPulse:           "脉动",
	lblBedLevel:        "底噪占比",
	lblBedTone:         "底噪暖度",
	lblBed2:            "+ 叠层 2",
	btnSavePreset:      "保存配方",
	btnExportPreset:    "导出",
	btnExportCard:      "导出回顾卡",
	lblToday:           "今日专注",
	lblThisWeek:        "本周累计",
	lblSessions:        "心流回合",
	lblStoredLocally:   "100% 本地存储 · 零云端上传",
	lblInhale:          "吸气 · Inhale",
	lblHold:            "轻停 · Hold",
	lblExhale:          "呼气 · Exhale",
	lblPause:           "停留 · Rest",
	licTitle:           "透明定价，绝无隐藏自动续费",
	licSub:             "100% 端侧离线确定性 DSP · 3 台个人设备 · 零暗黑模式",
	licTrialCopy:       "免费体验 7 天完整 Pro · 无需绑卡 · 到期自动回归免费版",
	licThemeHead:       "大师级桌面材质主题（点击实时切换 GPU 着色器）",
	licKeyPlaceholder:  "输入 SWELL-V1-... 激活码",
	dropTitle:          "拖放无损音频或专辑文件夹到玻璃面",
	dropSub:            "FLAC · WAV · MP3 · M4A · AAC · OGG · AIFF · ReplayGain 与封面",
	singleTrackMsg:     "当前专辑仅含一首曲目",
}

func (a *playerApp) tr(tracked bool) uiStrings {
	loc := a.locale.Peek()
	if tracked {
		loc = a.locale.Get()
	}
	if loc == "zh" {
		return stringsZH
	}
	return stringsEN
}

func (a *playerApp) isZH(tracked bool) bool {
	if tracked {
		return a.locale.Get() == "zh"
	}
	return a.locale.Peek() == "zh"
}

func (a *playerApp) volumeLabel(pct int, tracked bool) string {
	if a.isZH(tracked) {
		return fmt.Sprintf("音量 %d%%", pct)
	}
	return fmt.Sprintf("Volume %d%%", pct)
}

func bedDisplayName(k bedKind, zh bool) string {
	switch k {
	case bedPink:
		if zh {
			return "粉红噪"
		}
		return "Pink"
	case bedBrown:
		if zh {
			return "棕噪"
		}
		return "Brown"
	case bedRain:
		if zh {
			return "细雨"
		}
		return "Rain"
	case bedWind:
		if zh {
			return "山风"
		}
		return "Wind"
	case bedStream:
		if zh {
			return "溪流"
		}
		return "Stream"
	case bedEmber:
		if zh {
			return "微火"
		}
		return "Ember"
	default:
		if zh {
			return "关"
		}
		return "Off"
	}
}

func sceneDisplayName(sc soundscapeSpec, zh bool) string {
	if zh {
		return sc.nameZH
	}
	return sc.nameEN
}

func sceneDisplayDesc(sc soundscapeSpec, zh bool) string {
	if zh {
		return sc.descZH
	}
	return sc.descEN
}

func sceneDisplaySub(sc soundscapeSpec, zh bool) string {
	if zh {
		return sc.subZH
	}
	return sc.subEN
}

func themeDisplayName(ts themeSpec, zh bool) string {
	if zh {
		return ts.nameZH
	}
	return ts.nameEN
}
