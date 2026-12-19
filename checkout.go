package main

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

// Configurable checkout endpoints for Pro Annual and Pro Lifetime v1.
// Production builds may inject live Paddle / web checkout URLs via -ldflags:
//
//	go build -ldflags "-X main.checkoutAnnualURL=https://... -X main.checkoutLifetimeURL=https://..." .
//
// or override at runtime via SWELL_CHECKOUT_ANNUAL_URL, SWELL_CHECKOUT_LIFETIME_URL,
// or SWELL_CHECKOUT_BASE_URL.
var (
	checkoutBaseURL     = ""
	checkoutAnnualURL   = ""
	checkoutLifetimeURL = ""
)

type checkoutServer struct {
	mu      sync.Mutex
	srv     *http.Server
	baseURL string
}

func initialSelectedPlan(tier licenseTier) licenseTier {
	if tier == tierLifetime {
		return tierLifetime
	}
	return tierAnnual
}

func checkoutPlanSlug(plan licenseTier) string {
	switch plan {
	case tierAnnual:
		return "pro_annual"
	case tierLifetime:
		return "pro_lifetime_v1"
	default:
		return ""
	}
}

func normalizeHTTPURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "https" && scheme != "http") || u.Host == "" {
		return ""
	}
	return u.String()
}

func buildCheckoutURL(baseURL string, plan licenseTier, zh bool) string {
	norm := normalizeHTTPURL(baseURL)
	if norm == "" {
		return ""
	}
	u, err := url.Parse(norm)
	if err != nil {
		return ""
	}
	q := u.Query()
	if zh {
		q.Set("lang", "zh")
	} else {
		q.Set("lang", "en")
	}
	if slug := checkoutPlanSlug(plan); slug != "" {
		q.Set("plan", slug)
		q.Set("checkout", "1")
	}
	u.RawQuery = q.Encode()
	if u.Fragment == "" {
		u.Fragment = "pricing"
	}
	return u.String()
}

func hasHiddenPathSegment(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if strings.HasPrefix(seg, ".") && seg != "" && seg != "." {
			return true
		}
	}
	return false
}

// newLocalCheckoutHandler serves only Swell's static web checkout assets
// (/web/, /assets/garden.jpg, /resources/icon.png) on localhost so local/dev
// builds can launch the real Paddle/pricing web sheet in the system browser
// without exposing any source code or repository metadata.
func newLocalCheckoutHandler(root string) http.Handler {
	webDir := filepath.Join(root, "web")
	webFS := http.FileServerFS(os.DirFS(webDir))
	gardenPath := filepath.Join(root, "assets", "garden.jpg")
	iconPath := filepath.Join(root, "resources", "icon.png")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		if hasHiddenPathSegment(clean) {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/web" {
			target := "/web/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusTemporaryRedirect)
			return
		}
		switch {
		case clean == "/assets/garden.jpg":
			if fi, err := os.Stat(gardenPath); err == nil && !fi.IsDir() {
				http.ServeFile(w, r, gardenPath)
				return
			}
			http.NotFound(w, r)
			return
		case clean == "/resources/icon.png":
			if fi, err := os.Stat(iconPath); err == nil && !fi.IsDir() {
				http.ServeFile(w, r, iconPath)
				return
			}
			http.NotFound(w, r)
			return
		case clean == "/web" && r.URL.Path == "/web/":
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			webFS.ServeHTTP(w, r2)
			return
		case strings.HasPrefix(clean, "/web/"):
			rel := strings.TrimPrefix(clean, "/web/")
			if rel == "" || hasHiddenPathSegment(rel) {
				http.NotFound(w, r)
				return
			}
			full := filepath.Join(webDir, filepath.FromSlash(rel))
			fi, err := os.Stat(full)
			if err != nil || fi.IsDir() {
				http.NotFound(w, r)
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/" + rel
			webFS.ServeHTTP(w, r2)
			return
		default:
			http.NotFound(w, r)
		}
	})
}

func isValidWebCheckoutRoot(dir string) bool {
	if dir == "" {
		return false
	}
	fi, err := os.Stat(filepath.Join(dir, "web", "index.html"))
	return err == nil && !fi.IsDir()
}

func (a *playerApp) findLocalCheckoutRoot() string {
	if a.disableLocalCheckout {
		return ""
	}
	var candidates []string
	if a.checkoutWebRoot != "" {
		candidates = append(candidates, a.checkoutWebRoot)
	} else {
		if wd, err := os.Getwd(); err == nil && wd != "" {
			candidates = append(candidates, wd)
		}
		if exe, err := os.Executable(); err == nil && exe != "" {
			exeDir := filepath.Dir(exe)
			candidates = append(candidates,
				exeDir,
				filepath.Join(exeDir, "..", "Resources"),
			)
		}
	}
	for _, dir := range candidates {
		abs, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		if isValidWebCheckoutRoot(abs) {
			return abs
		}
	}
	return ""
}

func (a *playerApp) ensureLocalCheckoutServer(root string) (string, error) {
	a.checkoutSrv.mu.Lock()
	defer a.checkoutSrv.mu.Unlock()

	if a.checkoutSrv.srv != nil && a.checkoutSrv.baseURL != "" {
		return a.checkoutSrv.baseURL, nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	srv := &http.Server{Handler: newLocalCheckoutHandler(root)}
	a.checkoutSrv.srv = srv
	a.checkoutSrv.baseURL = "http://" + ln.Addr().String()
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			a.checkoutSrv.mu.Lock()
			if a.checkoutSrv.srv == srv {
				a.checkoutSrv.srv = nil
				a.checkoutSrv.baseURL = ""
			}
			a.checkoutSrv.mu.Unlock()
		}
	}()
	return a.checkoutSrv.baseURL, nil
}

func (a *playerApp) closeCheckoutServer() {
	a.checkoutSrv.mu.Lock()
	srv := a.checkoutSrv.srv
	a.checkoutSrv.srv = nil
	a.checkoutSrv.baseURL = ""
	a.checkoutSrv.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
	}
}

func (a *playerApp) resolveCheckoutURL(plan licenseTier, zh bool) (string, error) {
	if checkoutPlanSlug(plan) == "" {
		return "", errors.New("unsupported checkout plan")
	}
	// 1. Explicit per-plan checkout URL (env override > build-time -ldflags).
	switch plan {
	case tierAnnual:
		if u := normalizeHTTPURL(os.Getenv("SWELL_CHECKOUT_ANNUAL_URL")); u != "" {
			return u, nil
		}
		if u := normalizeHTTPURL(checkoutAnnualURL); u != "" {
			return u, nil
		}
	case tierLifetime:
		if u := normalizeHTTPURL(os.Getenv("SWELL_CHECKOUT_LIFETIME_URL")); u != "" {
			return u, nil
		}
		if u := normalizeHTTPURL(checkoutLifetimeURL); u != "" {
			return u, nil
		}
	}

	// 2. Shared checkout website base URL (env override > build-time -ldflags).
	if base := normalizeHTTPURL(os.Getenv("SWELL_CHECKOUT_BASE_URL")); base != "" {
		return buildCheckoutURL(base, plan, zh), nil
	}
	if base := normalizeHTTPURL(checkoutBaseURL); base != "" {
		return buildCheckoutURL(base, plan, zh), nil
	}

	// 3. Local static web checkout sheet served strictly over 127.0.0.1.
	if root := a.findLocalCheckoutRoot(); root != "" {
		localBase, err := a.ensureLocalCheckoutServer(root)
		if err != nil {
			return "", err
		}
		return buildCheckoutURL(localBase+"/web/", plan, zh), nil
	}
	return "", nil
}

func (a *playerApp) openExternalURL(targetURL string) error {
	if a.openURLFn != nil {
		return a.openURLFn(targetURL)
	}
	if a.headless {
		return nil
	}
	return mygo.Shell.OpenExternal(targetURL)
}

func (a *playerApp) selectFreePlan() {
	a.refreshLicenseState(a.now())
	curTier := a.licenseTierSig.Peek()
	zh := a.isZH(false)
	switch curTier {
	case tierFree:
		if zh {
			a.licenseStatusMsg.Set("当前正在使用永久免费版 · 可随时开启 7 天免绑卡体验或选择 Pro 方案")
		} else {
			a.licenseStatusMsg.Set("You are on Free Forever — start a 7-day trial or choose a Pro plan anytime")
		}
	case tierTrial:
		if zh {
			a.licenseStatusMsg.Set("永久免费版始终包含 · 7 天体验结束后将自动平滑回归免费版，绝不扣费")
		} else {
			a.licenseStatusMsg.Set("Free Forever is always included — trial auto-downgrades to Free with zero charges")
		}
	default:
		if zh {
			a.licenseStatusMsg.Set("永久免费版已包含在当前 Pro 授权中 · 无限时长、零广告")
		} else {
			a.licenseStatusMsg.Set("Free Forever is included in your active Pro license — unlimited time, zero ads")
		}
	}
}

func (a *playerApp) startCheckout(plan licenseTier) {
	if plan != tierAnnual && plan != tierLifetime {
		return
	}
	a.refreshLicenseState(a.now())
	a.selectedPlan.Set(plan)
	curTier := a.licenseTierSig.Peek()
	zh := a.isZH(false)

	if curTier == tierLifetime {
		if zh {
			a.licenseStatusMsg.Set("当前设备已激活 Pro 买断 v1 · v1.x 全量功能已解锁")
		} else {
			a.licenseStatusMsg.Set("Pro Lifetime v1 is already active — all v1.x features are unlocked")
		}
		return
	}
	if curTier == tierAnnual && plan == tierAnnual {
		if zh {
			a.licenseStatusMsg.Set("当前已激活 Pro 年付 · 如需永久买断可随时点击 Pro 买断 v1 升级")
		} else {
			a.licenseStatusMsg.Set("Pro Annual is already active — click Pro Lifetime v1 anytime to upgrade")
		}
		return
	}

	targetURL, err := a.resolveCheckoutURL(plan, zh)
	if err != nil {
		if zh {
			a.licenseStatusMsg.Set("无法准备支付页面，请稍后重试或直接在下方激活 SWELL-V1-... 密钥")
		} else {
			a.licenseStatusMsg.Set("Could not prepare checkout page — try again or activate a SWELL-V1-... key below")
		}
		return
	}
	if targetURL == "" {
		if zh {
			a.licenseStatusMsg.Set("当前构建未配置线上支付链接 · 请通过官网 Paddle / 少数派 / 数码荔枝获取 SWELL-V1-... 密钥并在下方激活")
		} else {
			a.licenseStatusMsg.Set("Checkout URL not configured in this build — purchase via Paddle or resellers and activate your SWELL-V1-... key below")
		}
		return
	}
	if err := a.openExternalURL(targetURL); err != nil {
		if zh {
			a.licenseStatusMsg.Set("无法拉起系统浏览器打开支付页，请检查默认浏览器设置")
		} else {
			a.licenseStatusMsg.Set("Could not open system browser for checkout — please check your default browser")
		}
		return
	}

	if plan == tierAnnual {
		if zh {
			a.licenseStatusMsg.Set("已在浏览器打开 Pro 年付支付页 · 购买后请在下方粘贴 SWELL-V1-... 密钥激活")
		} else {
			a.licenseStatusMsg.Set("Opened Pro Annual checkout in your browser — paste your SWELL-V1-... key below after purchase")
		}
	} else {
		if zh {
			a.licenseStatusMsg.Set("已在浏览器打开 Pro 买断 v1 支付页 · 购买后请在下方粘贴 SWELL-V1-... 密钥激活")
		} else {
			a.licenseStatusMsg.Set("Opened Pro Lifetime v1 checkout in your browser — paste your SWELL-V1-... key below after purchase")
		}
	}
}
