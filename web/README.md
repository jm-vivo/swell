# Swell — Official Website & Early Bird Landing Page (`web/`)

Phase 0 / 1 GTM launch site for **Swell × Direction B** (native liquid-glass focus soundscape & lossless local music workbench).

Built as zero-dependency static HTML / CSS / JavaScript following Swell's Karesansui obsidian (`#070707`) + single warm amber (`#fdbc75`) optical constitution:
- `web/index.html` — Semantic bilingual page layout (Navigation, Hero + live ripple canvas + 6-state real Metal GPU showcase, Why Native comparison, Dual-Core workflows, Shortcuts & `swell://` automation, Transparent Pricing + Early Bird reservation, Compliance & FAQ)
- `web/styles.css` — Karesansui smoked-obsidian glass design tokens, responsive layout, `tabular-nums` pricing, and `prefers-reduced-motion` support
- `web/app.js` — EN/中文 live switching + synchronized `$ USD` / `¥ CNY` pricing, 0%-idle auto-sleeping 2D water-ripple canvas, interactive screenshot switcher, one-click copy utilities, `window.SwellCheckout` Paddle.js stub, `window.SwellDownload` hook, and local-validated Early Bird reservation form

---

## 1. Local Preview

### Option A — Direct Double-Click (`file://`)
Open `web/index.html` directly in Safari, Chrome, Arc, or Firefox. All static imagery uses relative paths to repository assets (`../assets/garden.jpg`, `../resources/icon.png`, and `../artifacts/shots/*.png`), and all scripts degrade gracefully under `file://`.

> Tip: Append `?lang=zh` or `?lang=en` to the URL (or use the top-right `EN / 中文` pill) to preview either language and its paired `$` / `¥` pricing.

### Option B — Local Static Server (Recommended)
Run a static HTTP server from the **repository root** so relative `../` asset references resolve cleanly:

```bash
# From repo root: /Users/zbin/.t3/projects/zbin
python3 -m http.server 8080
# Open http://localhost:8080/web/
```

---

## 2. Deploying to Cloudflare Pages or Vercel

Because `web/index.html` references repository media outside `web/` (`../assets/garden.jpg`, `../resources/icon.png`, `../artifacts/shots/*.png`), choose one of the two deployment approaches below so static hosts serve every image cleanly.

### Approach A — Deploy from Repository Root with a Zero-Tool Staging Command (Recommended)
Create a self-contained `dist/` bundle during the Pages/Vercel build step without duplicating binary assets in Git:

```bash
mkdir -p dist/assets dist/resources dist/artifacts/shots
cp web/index.html web/styles.css web/app.js dist/
cp assets/garden.jpg dist/assets/
cp resources/icon.png dist/resources/
cp artifacts/shots/s1_soundscape.png \
   artifacts/shots/s2_sculpt_bed.png \
   artifacts/shots/s3_local_bed.png \
   artifacts/shots/s4_reset_breathe.png \
   artifacts/shots/s6_license_themes.png \
   artifacts/shots/s7_zen_mode.png \
   artifacts/shots/recap_card.png \
   dist/artifacts/shots/
sed -i.bak 's|\.\./assets/|./assets/|g; s|\.\./resources/|./resources/|g; s|\.\./artifacts/shots/|./artifacts/shots/|g' dist/index.html dist/app.js
rm -f dist/*.bak
```

- **Cloudflare Pages**:
  - **Root directory**: `/` (repo root)
  - **Build command**: paste the staging script above (or place it in a build script when ready)
  - **Build output directory**: `dist`
- **Vercel**:
  - **Framework Preset**: `Other`
  - **Root Directory**: `./`
  - **Build Command**: same staging command above
  - **Output Directory**: `dist`

### Approach B — Serve the Entire Repo Root (Quick Preview)
Deploy the repo root as a static site and redirect `/` → `/web/` via `_redirects` (Cloudflare Pages) or `vercel.json` (Vercel).

---

## 3. Connecting Paddle.js Live Checkout (`window.SwellCheckout`)

All Pro checkout CTA buttons invoke `window.SwellCheckout.open({ plan, currency, locale })`.

1. Add the official Paddle Billing v2 script in `web/index.html` before `./app.js`:

```html
<script src="https://cdn.paddle.com/paddle/v2/paddle.js"></script>
```

2. Configure your live credentials and Price IDs in `web/app.js` (or via a small inline config block right after `app.js` loads):

```html
<script>
  window.SwellCheckout.environment = "production"; // or "sandbox"
  window.SwellCheckout.clientToken = "live_xxxxxxxxxxxxxxxxxxxxxxxxx";
  window.SwellCheckout.priceIds = {
    pro_annual: "pri_01xxxxxxxxxxxxxxxxxxxxxxxx",
    pro_lifetime_v1: "pri_01yyyyyyyyyyyyyyyyyyyyyyyy"
  };
  window.SwellCheckout.onCheckoutComplete(function (event) {
    // Optionally display fulfillment confirmation after Paddle transaction completes
    console.info("Paddle checkout completed:", event.data && event.data.transaction_id);
  });
</script>
```

3. On your Paddle webhook receiver (`transaction.completed`), sign an offline Ed25519 license key (`SWELL-V1-...`) using `cmd/swell-keygen` and email it to the buyer.

---

## 4. Connecting Release DMG Downloads & Early Bird Form Endpoint

- **Notarized DMG Download**: Set `window.SwellDownload.dmgUrl` in `web/app.js` (e.g. `https://releases.swell.audio/Swell-1.0.0-macos.dmg`). Until set, the download modal displays build specs and links visitors cleanly to the Early Bird notification list without hitting a 404.
- **Early Bird Form**: By default, `#early-bird-form` validates locally and stores a receipt in `localStorage` with zero external network calls. To collect leads in production, post the validated `record` object inside `initEarlyBirdForm()` to your Cloudflare Worker, Formspree, Buttondown, or Resend endpoint.

---

## 5. Copy & Compliance Guardrails

Keep all future edits aligned with `docs/product_proposal_direction_b.md` Section 6.3 and `docs/ui_design_spec_direction_b.md`:
- Maintain the **obsidian (`#070707`) + single warm amber (`#fdbc75`)** restraint—no neon SaaS gradients, fake countdown timers, or subscription traps.
- Position Swell strictly as an **offline deterministic DSP acoustic masking & desktop workflow utility**—never add medical, clinical, brainwave-therapy, or cognitive-enhancement claims.
