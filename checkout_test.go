package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLicenseOverlayPaymentButtonsInteractive(t *testing.T) {
	t.Setenv("SWELL_CHECKOUT_ANNUAL_URL", "")
	t.Setenv("SWELL_CHECKOUT_LIFETIME_URL", "")
	t.Setenv("SWELL_CHECKOUT_BASE_URL", "")

	a := newPlayerApp(true)
	defer a.close()

	var opened []string
	a.openURLFn = func(u string) error {
		opened = append(opened, u)
		return nil
	}

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	tt.Frame()

	// Open S6 Transparent Licensing overlay.
	if err := tt.Click("Pro and themes"); err != nil {
		t.Fatal(err)
	}
	if !a.showLicense.Peek() {
		t.Fatal("expected S6 license sheet to open")
	}
	if !tt.HasText("Buy · $39/yr") || !tt.HasText("Buy · $79") || !tt.HasText("Current Plan") {
		t.Fatalf("expected explicit pricing CTA buttons in EN, texts=%q", tt.Texts())
	}

	// Reproduce active 7-day trial state (matching the reported screenshot where trial CTA hides).
	if err := tt.Click("Start 7-day trial button"); err != nil {
		t.Fatal(err)
	}
	if a.licenseTierSig.Peek() != tierTrial {
		t.Fatalf("expected tierTrial, got %s", a.licenseTierSig.Peek())
	}

	// Click Pro Annual payment button.
	if err := tt.Click("Purchase Pro Annual"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 {
		t.Fatalf("expected 1 checkout URL open, got %d (%v)", len(opened), opened)
	}
	u1, err := url.Parse(opened[0])
	if err != nil {
		t.Fatalf("parse annual checkout URL: %v", err)
	}
	if u1.Query().Get("plan") != "pro_annual" || u1.Query().Get("checkout") != "1" || u1.Query().Get("lang") != "en" || u1.Fragment != "pricing" {
		t.Fatalf("unexpected annual checkout URL: %s", opened[0])
	}
	if a.selectedPlan.Peek() != tierAnnual {
		t.Fatalf("expected selectedPlan=tierAnnual, got %s", a.selectedPlan.Peek())
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "Pro Annual") {
		t.Fatalf("expected Pro Annual confirmation message, got %q", a.licenseStatusMsg.Peek())
	}

	// Click Pro Lifetime v1 payment button.
	if err := tt.Click("Purchase Pro Lifetime v1"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 2 {
		t.Fatalf("expected 2 checkout URL opens, got %d (%v)", len(opened), opened)
	}
	u2, err := url.Parse(opened[1])
	if err != nil {
		t.Fatalf("parse lifetime checkout URL: %v", err)
	}
	if u2.Query().Get("plan") != "pro_lifetime_v1" || u2.Query().Get("checkout") != "1" || u2.Query().Get("lang") != "en" {
		t.Fatalf("unexpected lifetime checkout URL: %s", opened[1])
	}
	if a.selectedPlan.Peek() != tierLifetime {
		t.Fatalf("expected selectedPlan=tierLifetime, got %s", a.selectedPlan.Peek())
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "Pro Lifetime v1") {
		t.Fatalf("expected Pro Lifetime v1 confirmation message, got %q", a.licenseStatusMsg.Peek())
	}

	// Switch to Chinese and verify bilingual CTA text, URL lang=zh, and Free plan click safety.
	a.locale.Set("zh")
	tt.Frame()
	if !tt.HasText("购买 · ¥88/年") || !tt.HasText("买断 · ¥128") || !tt.HasText("已包含") {
		t.Fatalf("expected bilingual ZH CTA labels, texts=%q", tt.Texts())
	}
	if err := tt.Click("Purchase Pro Annual"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 3 {
		t.Fatalf("expected 3 checkout URL opens, got %d", len(opened))
	}
	u3, err := url.Parse(opened[2])
	if err != nil {
		t.Fatalf("parse ZH checkout URL: %v", err)
	}
	if u3.Query().Get("lang") != "zh" || u3.Query().Get("plan") != "pro_annual" {
		t.Fatalf("expected lang=zh&plan=pro_annual, got %s", opened[2])
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "Pro 年付") {
		t.Fatalf("expected ZH Pro 年付 confirmation, got %q", a.licenseStatusMsg.Peek())
	}

	// Clicking Free Forever during trial must not downgrade and must give calm feedback.
	if err := tt.Click("Select Free Forever plan"); err != nil {
		t.Fatal(err)
	}
	if a.licenseTierSig.Peek() != tierTrial {
		t.Fatalf("expected Free Forever click during trial to remain tierTrial, got %s", a.licenseTierSig.Peek())
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "永久免费版") {
		t.Fatalf("expected ZH Free Forever feedback, got %q", a.licenseStatusMsg.Peek())
	}

	// Strict MyGo reactive hygiene checks.
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}

	// Verify compact 840x640 window keeps all payment CTAs & bottom controls clickable with status visible.
	ttCompact := ui.NewTester(a.view, 840, 640)
	ttCompact.Frame()
	if err := ttCompact.Click("Purchase Pro Lifetime v1"); err != nil {
		t.Fatalf("compact 840x640 click Lifetime failed: %v", err)
	}
	if err := ttCompact.Click("Theme obsidian_dusk"); err != nil {
		t.Fatalf("compact 840x640 click Theme failed: %v", err)
	}
	if a.activeTheme.Peek() != themeObsidianDusk {
		t.Fatalf("expected obsidian_dusk theme in compact layout, got %s", a.activeTheme.Peek())
	}
}

func TestCheckoutAlreadyOwnedAndUpgrade(t *testing.T) {
	t.Setenv("SWELL_CHECKOUT_ANNUAL_URL", "https://checkout.example.com/annual")
	t.Setenv("SWELL_CHECKOUT_LIFETIME_URL", "https://checkout.example.com/lifetime")

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	origPub := licenseVerifyPubKey
	licenseVerifyPubKey = pub
	defer func() { licenseVerifyPubKey = origPub }()

	now := time.Now()
	annualKey, err := signLicenseKey(priv, licensePayload{
		Tier:        tierAnnual,
		Email:       "annual@swell.app",
		IssuedUnix:  now.Add(-time.Hour).Unix(),
		ExpiresUnix: now.Add(365 * 24 * time.Hour).Unix(),
		MaxDevices:  3,
	})
	if err != nil {
		t.Fatal(err)
	}
	lifetimeKey, err := signLicenseKey(priv, licensePayload{
		Tier:       tierLifetime,
		Email:      "lifetime@swell.app",
		IssuedUnix: now.Add(-time.Hour).Unix(),
		MaxDevices: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	a := newPlayerApp(true)
	defer a.close()

	var opened []string
	a.openURLFn = func(u string) error {
		opened = append(opened, u)
		return nil
	}

	// Activate real signed Pro Annual key.
	if err := a.activateLicenseKey(annualKey); err != nil {
		t.Fatalf("activate annual key: %v", err)
	}
	a.showLicense.Set(true)

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	tt.Frame()

	if !tt.HasText("Active Plan") || !tt.HasText("Upgrade · $79") {
		t.Fatalf("expected Active Plan and Upgrade CTA for tierAnnual, texts=%q", tt.Texts())
	}

	// Clicking already-owned Pro Annual should NOT launch duplicate checkout.
	if err := tt.Click("Purchase Pro Annual"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 0 {
		t.Fatalf("expected 0 opens when Pro Annual is already active, got %v", opened)
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "already active") {
		t.Fatalf("expected already active message, got %q", a.licenseStatusMsg.Peek())
	}

	// Upgrading from Pro Annual to Pro Lifetime v1 SHOULD open Lifetime checkout.
	if err := tt.Click("Purchase Pro Lifetime v1"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 || opened[0] != "https://checkout.example.com/lifetime" {
		t.Fatalf("expected explicit lifetime checkout URL, got %v", opened)
	}

	// Activate real signed Pro Lifetime v1 key: neither plan should launch checkout.
	if err := a.activateLicenseKey(lifetimeKey); err != nil {
		t.Fatalf("activate lifetime key: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Purchase Pro Lifetime v1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Purchase Pro Annual"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 {
		t.Fatalf("expected no additional checkout opens once Lifetime is active, got %v", opened)
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "Pro Lifetime v1 is already active") {
		t.Fatalf("expected Lifetime active message, got %q", a.licenseStatusMsg.Peek())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}

func TestCheckoutURLResolutionValidationAndFallbacks(t *testing.T) {
	// Reject non-http(s) URLs.
	for _, bad := range []string{"", "   ", "javascript:alert(1)", "file:///etc/passwd", "ftp://example.com/buy", "https://"} {
		if got := normalizeHTTPURL(bad); got != "" {
			t.Fatalf("normalizeHTTPURL(%q) = %q, want empty", bad, got)
		}
	}

	// Env override precedence: base URL with query preservation.
	t.Setenv("SWELL_CHECKOUT_ANNUAL_URL", "")
	t.Setenv("SWELL_CHECKOUT_LIFETIME_URL", "")
	t.Setenv("SWELL_CHECKOUT_BASE_URL", "https://swell.example.com/buy?ref=desktop")

	a := newPlayerApp(true)
	defer a.close()

	uStr, err := a.resolveCheckoutURL(tierAnnual, true)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(uStr)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Host != "swell.example.com" || parsed.Query().Get("ref") != "desktop" || parsed.Query().Get("lang") != "zh" || parsed.Query().Get("plan") != "pro_annual" || parsed.Query().Get("checkout") != "1" || parsed.Fragment != "pricing" {
		t.Fatalf("unexpected resolved base checkout URL: %s", uStr)
	}

	// Unconfigured build (no env vars and no local web directory) must provide clear guidance.
	t.Setenv("SWELL_CHECKOUT_BASE_URL", "")
	a.disableLocalCheckout = true
	openCalled := false
	a.openURLFn = func(string) error {
		openCalled = true
		return nil
	}
	a.startCheckout(tierLifetime)
	if openCalled {
		t.Fatal("expected openURLFn not to be called when no checkout URL is available")
	}
	if !strings.Contains(a.licenseStatusMsg.Peek(), "SWELL-V1-") {
		t.Fatalf("expected actionable key guidance when checkout URL unconfigured, got %q", a.licenseStatusMsg.Peek())
	}

	// Browser launch error must report a clear error message.
	t.Setenv("SWELL_CHECKOUT_LIFETIME_URL", "https://buy.example.com/lifetime")
	a.openURLFn = func(string) error {
		return errors.New("browser unavailable")
	}
	a.startCheckout(tierLifetime)
	if !strings.Contains(a.licenseStatusMsg.Peek(), "Could not open system browser") {
		t.Fatalf("expected browser error message, got %q", a.licenseStatusMsg.Peek())
	}
}

func TestLocalCheckoutServerAllowlist(t *testing.T) {
	t.Setenv("SWELL_CHECKOUT_ANNUAL_URL", "")
	t.Setenv("SWELL_CHECKOUT_LIFETIME_URL", "")
	t.Setenv("SWELL_CHECKOUT_BASE_URL", "")

	a := newPlayerApp(true)
	defer a.close()

	targetURL, err := a.resolveCheckoutURL(tierAnnual, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(targetURL, "http://127.0.0.1:") {
		t.Fatalf("expected localhost checkout URL, got %q", targetURL)
	}
	parsed, err := url.Parse(targetURL)
	if err != nil {
		t.Fatal(err)
	}
	base := parsed.Scheme + "://" + parsed.Host

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Allowed: /web/ serves index.html.
	resp, err := client.Get(base + "/web/?lang=en&plan=pro_annual&checkout=1")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "data-checkout-plan") {
		t.Fatalf("GET /web/ status=%d len=%d", resp.StatusCode, len(body))
	}

	// Allowed redirect: /web -> /web/ preserving query string.
	resp, err = client.Get(base + "/web?lang=zh&plan=pro_lifetime_v1&checkout=1")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTemporaryRedirect || resp.Header.Get("Location") != "/web/?lang=zh&plan=pro_lifetime_v1&checkout=1" {
		t.Fatalf("GET /web redirect status=%d location=%q", resp.StatusCode, resp.Header.Get("Location"))
	}

	// Allowed static assets.
	for _, p := range []string{"/web/app.js", "/web/styles.css", "/assets/garden.jpg", "/resources/icon.png"} {
		resp, err := client.Get(base + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d, want 200", p, resp.StatusCode)
		}
	}

	// Blocked: repo source code, hidden dotfiles, path traversal, directories.
	for _, blocked := range []string{"/", "/main.go", "/.git/HEAD", "/web/../main.go", "/web/shots", "/assets/nonexistent.jpg"} {
		resp, err := client.Get(base + blocked)
		if err != nil {
			t.Fatalf("GET %s: %v", blocked, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("GET %s status=%d, want 404", blocked, resp.StatusCode)
		}
	}

	// Blocked method: POST must return 405.
	resp, err = client.Post(base+"/web/", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /web/ status=%d, want 405", resp.StatusCode)
	}
}
