package main

import "github.com/egoist/mygo/ui"

func parseSVG(viewBox, body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + viewBox + `">` + body + `</svg>`))
}

var (
	iconPlay = parseSVG("0 0 24 24",
		`<path fill="currentColor" d="M8.4 5.7c0-1.08 1.18-1.74 2.1-1.18l9.1 5.56c.88.54.88 1.82 0 2.36l-9.1 5.56c-.92.56-2.1-.1-2.1-1.18V5.7z"/>`)

	iconPause = parseSVG("0 0 24 24",
		`<rect x="6.5" y="5" width="3.8" height="14" rx="1.4" fill="currentColor"/>`+
			`<rect x="13.7" y="5" width="3.8" height="14" rx="1.4" fill="currentColor"/>`)

	iconRewind = parseSVG("0 0 24 24",
		`<path fill="currentColor" d="M11.6 7.4c0-.88-.98-1.4-1.71-.91l-5.95 4.02c-.64.43-.64 1.39 0 1.82l5.95 4.02c.73.49 1.71-.03 1.71-.91V7.4z"/>`+
			`<path fill="currentColor" d="M20.2 7.4c0-.88-.98-1.4-1.71-.91l-5.95 4.02c-.64.43-.64 1.39 0 1.82l5.95 4.02c.73.49 1.71-.03 1.71-.91V7.4z"/>`)

	iconForward = parseSVG("0 0 24 24",
		`<path fill="currentColor" d="M3.8 7.4c0-.88.98-1.4 1.71-.91l5.95 4.02c.64.43.64 1.39 0 1.82l-5.95 4.02c-.73.49-1.71-.03-1.71-.91V7.4z"/>`+
			`<path fill="currentColor" d="M12.4 7.4c0-.88.98-1.4 1.71-.91l5.95 4.02c.64.43.64 1.39 0 1.82l-5.95 4.02c-.73.49-1.71-.03-1.71-.91V7.4z"/>`)

	iconVolume = parseSVG("0 0 20 20",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round" d="M3.2 7.7h2.7l3.6-3v10.6l-3.6-3H3.2a.9.9 0 0 1-.9-.9V8.6a.9.9 0 0 1 .9-.9z"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M12.8 7.3a3.8 3.8 0 0 1 0 5.4"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M15.2 5.1a6.9 6.9 0 0 1 0 9.8"/>`)

	iconVolumeMute = parseSVG("0 0 20 20",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round" d="M3.2 7.7h2.7l3.6-3v10.6l-3.6-3H3.2a.9.9 0 0 1-.9-.9V8.6a.9.9 0 0 1 .9-.9z"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M12.6 7.8l4.4 4.4M17 7.8l-4.4 4.4"/>`)

	iconSpeaker = parseSVG("0 0 16 16",
		`<rect x="3.4" y="1.8" width="9.2" height="12.4" rx="2" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<circle cx="8" cy="5.1" r="1.05" fill="currentColor"/>`+
			`<circle cx="8" cy="10.1" r="2.2" fill="none" stroke="currentColor" stroke-width="1.2"/>`)

	iconHiRes = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round" d="M1.6 8h2l1.3-3.5 1.9 7 1.9-5.6 1.5 3.6 1.1-1.5h3.1"/>`)

	iconPlus = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M8 3.2v9.6M3.2 8h9.6"/>`)

	iconDisc = parseSVG("0 0 16 16",
		`<circle cx="8" cy="8" r="5.6" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<circle cx="8" cy="8" r="1.6" fill="currentColor"/>`)

	iconFolder = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round" d="M2 4.3a1.3 1.3 0 0 1 1.3-1.3h3l1.3 1.5h5.1A1.3 1.3 0 0 1 14 5.8v5.9a1.3 1.3 0 0 1-1.3 1.3H3.3A1.3 1.3 0 0 1 2 11.7V4.3z"/>`)

	iconAlbums = parseSVG("0 0 16 16",
		`<rect x="2.2" y="2.2" width="4.8" height="4.8" rx="1.1" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<rect x="9" y="2.2" width="4.8" height="4.8" rx="1.1" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<rect x="2.2" y="9" width="4.8" height="4.8" rx="1.1" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<rect x="9" y="9" width="4.8" height="4.8" rx="1.1" fill="none" stroke="currentColor" stroke-width="1.25"/>`)

	iconClose = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M4.5 4.5l7 7M11.5 4.5l-7 7"/>`)

	iconRefresh = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" d="M13 8a5 5 0 1 1-1.3-3.35M13 3.2v2.4h-2.4"/>`)

	iconBack = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" d="M9.8 3.2L5 8l4.8 4.8"/>`)

	// Direction B wireframe icons (matching uniform 1.25-1.35px stroke aesthetic).
	iconWave = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" d="M2 8c1.8-2.8 3.8-2.8 6 0s4.2 2.8 6 0"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.15" stroke-linecap="round" opacity="0.65" d="M3.2 11.4c1.5-1.8 3.2-1.8 4.8 0s3.3 1.8 4.8 0"/>`)

	iconSliders = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" d="M2.5 4.2h11M2.5 8h11M2.5 11.8h11"/>`+
			`<circle cx="5.8" cy="4.2" r="1.4" fill="currentColor"/>`+
			`<circle cx="10.4" cy="8" r="1.4" fill="currentColor"/>`+
			`<circle cx="6.8" cy="11.8" r="1.4" fill="currentColor"/>`)

	iconRain = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" d="M5.5 3.4L3.8 7.6M10.8 2.8L8.4 8.6M11.6 8.8L10.1 12.6M6.2 9.4L4.9 12.6"/>`)

	iconTimer = parseSVG("0 0 16 16",
		`<circle cx="8" cy="8.5" r="5.1" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" d="M6.4 2.1h3.2M8 8.5V5.6M8 8.5l2.2 1.3"/>`)

	iconBreathe = parseSVG("0 0 16 16",
		`<circle cx="8" cy="8" r="5.5" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<circle cx="8" cy="8" r="2.3" fill="none" stroke="currentColor" stroke-width="1.2"/>`)

	iconZenEye = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" d="M2.5 5.4V3.5a1 1 0 0 1 1-1h1.9M10.6 2.5h1.9a1 1 0 0 1 1 1v1.9M13.5 10.6v1.9a1 1 0 0 1-1 1h-1.9M5.4 13.5H3.5a1 1 0 0 1-1-1v-1.9"/>`)

	iconChart = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" d="M3.4 12.6V9.2M6.5 12.6V6.2M9.6 12.6V7.8M12.7 12.6V3.8"/>`)

	iconSpark = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linejoin="round" d="M8 2.1l1.45 4.45L13.9 8l-4.45 1.45L8 13.9l-1.45-4.45L2.1 8l4.45-1.45L8 2.1z"/>`)

	iconKey = parseSVG("0 0 16 16",
		`<circle cx="5.4" cy="8" r="2.8" fill="none" stroke="currentColor" stroke-width="1.25"/>`+
			`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" d="M8.2 8h5.5M11.6 8v2.1M13.6 8v1.5"/>`)

	iconPin = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round" d="M5.6 2.8h4.8l-.8 3.6 2 2.1H4.4l2-2.1-.8-3.6zM8 8.5v4.7"/>`)

	iconCheck = parseSVG("0 0 16 16",
		`<path fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round" d="M3.2 8.4l3.1 3.1 6.5-6.8"/>`)
)
