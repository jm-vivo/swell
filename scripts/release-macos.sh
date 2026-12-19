#!/usr/bin/env bash
# End-to-end macOS release pipeline for Swell:
#   1. Compliance & secret-leak gate
#   2. go vet + go tool mygo vet + go test
#   3. go tool mygo build (.app + .dmg)
#   4. Optional Developer ID Application codesign (--options runtime)
#   5. Optional xcrun notarytool submit --wait + xcrun stapler staple
#   6. SHA-256 checksum manifest -> build/release-checksums.txt

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PLATFORM="darwin/arm64"
OUT_DIR="build"
VERSION_OVERRIDE=""
SKIP_TESTS=0
DRY_RUN=0

DUMMY_PUBKEY="9u8x5B4m7q8G1W2y5zA3bC4dE5fG6hI7jK8lM9nO0pQ="

usage() {
  cat <<'EOF'
Usage: scripts/release-macos.sh [options]

Build, verify, optionally sign & notarize Swell for macOS, and emit
build/release-checksums.txt (SHA-256).

Options:
  --platform <target>      mygo build platform (default: darwin/arm64; e.g. darwin/universal)
  --version <ver>          Override version from mygo.json (e.g. 1.0.0)
  --out <dir>              Output directory relative to repo root (default: build)
  --skip-tests             Skip go vet / mygo vet / go test (not recommended for releases)
  --dry-run                Validate gates and print signing/notarization status without building
  -h, --help               Show this help message

Optional Signing & Notarization Environment Variables:
  APPLE_SIGNING_IDENTITY   Developer ID Application identity string, e.g.
                           "Developer ID Application: Your Name (TEAMID1234)"
  APPLE_ENTITLEMENTS       Optional path to macOS .entitlements plist for hardened runtime

  Notarization auth (provide ONE of the following three modes):
    Mode 1 (Recommended):
      APPLE_NOTARY_PROFILE Keychain profile name from `xcrun notarytool store-credentials`
    Mode 2 (Apple ID + App-Specific Password):
      APPLE_ID             Apple Developer account email
      APPLE_TEAM_ID        10-character Apple Developer Team ID
      APPLE_APP_PASSWORD   App-specific password (from appleid.apple.com)
    Mode 3 (App Store Connect API Key - ideal for CI):
      APPLE_API_KEY_PATH   Path to AuthKey_<KEYID>.p8 (outside repo!)
      APPLE_API_KEY_ID     API Key ID
      APPLE_API_ISSUER_ID  Issuer UUID

When APPLE_SIGNING_IDENTITY is unset, codesign and notarization are skipped gracefully
and the script completes local verification, packaging, and SHA-256 checksum generation.
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --platform)
      PLATFORM="${2:-}"
      shift 2
      ;;
    --version)
      VERSION_OVERRIDE="${2:-}"
      shift 2
      ;;
    --out)
      OUT_DIR="${2:-}"
      shift 2
      ;;
    --skip-tests)
      SKIP_TESTS=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "ERROR: Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

log_step() {
  printf '\n==> %s\n' "$1"
}

log_warn() {
  printf 'WARN: %s\n' "$1" >&2
}

cd "$REPO_ROOT"

if [ "$(uname -s)" != "Darwin" ]; then
  echo "ERROR: scripts/release-macos.sh must be run on macOS (Darwin)." >&2
  exit 1
fi

# ---------------------------------------------------------------------------
# 1. Commercial Compliance & Security Gate
# ---------------------------------------------------------------------------
log_step "1/6 Commercial compliance & key hygiene gate"

if [ -f "itunes.go" ]; then
  echo "ERROR: itunes.go must not exist in commercial builds." >&2
  exit 1
fi

if grep -rnE "itunes\.apple\.com|previewURL|remoteAlbum" ./*.go README.md >/dev/null 2>&1; then
  echo "ERROR: Forbidden iTunes preview references found:" >&2
  grep -rnE "itunes\.apple\.com|previewURL|remoteAlbum" ./*.go README.md >&2
  exit 1
fi

PUB_KEY_B64="$(sed -n 's/^var licenseVerifyPubKeyB64 = "\([^"]*\)"/\1/p' state_store.go | head -n 1)"
if [ -z "$PUB_KEY_B64" ]; then
  echo "ERROR: Could not extract licenseVerifyPubKeyB64 from state_store.go." >&2
  exit 1
fi
if [ "$PUB_KEY_B64" = "$DUMMY_PUBKEY" ]; then
  echo "ERROR: state_store.go still contains the placeholder development public key!" >&2
  exit 1
fi
PUB_LEN="$(printf '%s' "$PUB_KEY_B64" | base64 -d | wc -c | tr -d ' ')"
if [ "$PUB_LEN" -ne 32 ]; then
  echo "ERROR: licenseVerifyPubKeyB64 does not decode to 32 bytes (got $PUB_LEN)." >&2
  exit 1
fi
PUB_SHA256="$(printf '%s' "$PUB_KEY_B64" | base64 -d | shasum -a 256 | awk '{print $1}')"
echo "Embedded Ed25519 verification public key OK (SHA-256: ${PUB_SHA256})"

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  SECRET_TRACKED="$(git ls-files '*.key' '*.pem' '*.p12' '*.p8' '.env' '.env.*' 2>/dev/null || true)"
  if [ -n "$SECRET_TRACKED" ]; then
    echo "ERROR: Sensitive secret files are tracked by Git:" >&2
    printf '%s\n' "$SECRET_TRACKED" >&2
    exit 1
  fi
fi

# Resolve version for manifest reporting.
APP_VERSION="$VERSION_OVERRIDE"
if [ -z "$APP_VERSION" ]; then
  APP_VERSION="$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -n 1)"
fi
APP_VERSION="${APP_VERSION:-0.0.0}"

# Inspect Apple signing & notarization environment.
SIGNING_ENABLED=0
NOTARY_MODE="none"
if [ -n "${APPLE_SIGNING_IDENTITY:-}" ]; then
  SIGNING_ENABLED=1
fi
if [ -n "${APPLE_NOTARY_PROFILE:-}" ]; then
  NOTARY_MODE="profile"
elif [ -n "${APPLE_API_KEY_PATH:-}" ] && [ -n "${APPLE_API_KEY_ID:-}" ] && [ -n "${APPLE_API_ISSUER_ID:-}" ]; then
  NOTARY_MODE="apikey"
elif [ -n "${APPLE_ID:-}" ] && [ -n "${APPLE_TEAM_ID:-}" ] && [ -n "${APPLE_APP_PASSWORD:-}" ]; then
  NOTARY_MODE="appleid"
fi

echo "Target platform : ${PLATFORM}"
echo "App version     : ${APP_VERSION}"
echo "Output dir      : ${OUT_DIR}"
echo "Codesign enabled: $( [ "$SIGNING_ENABLED" -eq 1 ] && echo "yes (${APPLE_SIGNING_IDENTITY})" || echo "no (local unsigned/ad-hoc build)" )"
echo "Notary mode     : ${NOTARY_MODE}"

if [ "$DRY_RUN" -eq 1 ]; then
  echo "Dry run complete; compliance gate passed."
  exit 0
fi

# ---------------------------------------------------------------------------
# 2. Static Checks & Tests
# ---------------------------------------------------------------------------
if [ "$SKIP_TESTS" -eq 0 ]; then
  log_step "2/6 Running go vet, go tool mygo vet, and go test"
  go vet ./...
  go tool mygo vet
  go test -count=1 ./...
else
  log_step "2/6 Skipping static checks & tests (--skip-tests)"
fi

# ---------------------------------------------------------------------------
# 3. Build macOS Bundle & Disk Image
# ---------------------------------------------------------------------------
log_step "3/6 Building macOS package with go tool mygo build (${PLATFORM})"

BUILD_ARGS=(-platform "$PLATFORM" -o "$OUT_DIR" -skip-notarize)
if [ -n "$VERSION_OVERRIDE" ]; then
  BUILD_ARGS+=(-version "$VERSION_OVERRIDE")
fi
if [ "$SIGNING_ENABLED" -eq 1 ]; then
  BUILD_ARGS+=(-sign "$APPLE_SIGNING_IDENTITY")
fi

go tool mygo build "${BUILD_ARGS[@]}"

PLATFORM_DIR="${OUT_DIR}/$(printf '%s' "$PLATFORM" | tr '/' '-')"
APP_PATH="${PLATFORM_DIR}/Swell.app"
DMG_PATH="$(find "$PLATFORM_DIR" -maxdepth 1 -type f -name '*.dmg' | sort | head -n 1 || true)"

if [ ! -d "$APP_PATH" ]; then
  echo "ERROR: Expected app bundle not found at ${APP_PATH}" >&2
  exit 1
fi
INFO_PLIST="${APP_PATH}/Contents/Info.plist"
if ! python3 -c '
import plistlib, sys
with open(sys.argv[1], "rb") as f:
    pl = plistlib.load(f)
types = pl.get("CFBundleURLTypes")
ok = isinstance(types, list) and any(
    isinstance(t, dict)
    and isinstance(t.get("CFBundleURLSchemes"), list)
    and any(isinstance(s, str) and s == "swell" for s in t["CFBundleURLSchemes"])
    for t in types
)
sys.exit(0 if ok else 1)
' "$INFO_PLIST"; then
  echo "ERROR: Built Info.plist CFBundleURLTypes is missing required \"swell\" URL scheme!" >&2
  exit 1
fi
echo "Built app bundle: ${APP_PATH} (CFBundleURLTypes swell:// verified)"
if [ -n "$DMG_PATH" ]; then
  echo "Built disk image: ${DMG_PATH}"
fi

# ---------------------------------------------------------------------------
# 4. Optional Developer ID Application Signing (Hardened Runtime)
# ---------------------------------------------------------------------------
SIGNED_STATUS="ad-hoc/unsigned"
if [ "$SIGNING_ENABLED" -eq 0 ]; then
  log_step "4/6 Skipping Developer ID codesign & Apple notarization (env not configured)"
  cat <<'EOF'
INFO: Local Apple signing variables are not set; keeping local verified build only.
      To produce a Gatekeeper-ready Developer ID signed & notarized release, export:
        export APPLE_SIGNING_IDENTITY="Developer ID Application: Your Name (TEAMID)"
        export APPLE_NOTARY_PROFILE="swell-notary"   # via: xcrun notarytool store-credentials
      (Or APPLE_ID + APPLE_TEAM_ID + APPLE_APP_PASSWORD / App Store Connect API Key vars.)
EOF
else
  log_step "4/6 Signing Swell.app with Hardened Runtime (--options runtime)"

  if ! security find-identity -v -p codesigning | grep -Fq "$APPLE_SIGNING_IDENTITY"; then
    log_warn "Identity '${APPLE_SIGNING_IDENTITY}' was not found verbatim in local codesigning identities; attempting codesign anyway."
  fi

  SIGN_FLAGS=(--force --options runtime --timestamp --sign "$APPLE_SIGNING_IDENTITY")
  if [ -n "${APPLE_ENTITLEMENTS:-}" ]; then
    if [ ! -f "$APPLE_ENTITLEMENTS" ]; then
      echo "ERROR: APPLE_ENTITLEMENTS file not found: $APPLE_ENTITLEMENTS" >&2
      exit 1
    fi
    SIGN_FLAGS+=(--entitlements "$APPLE_ENTITLEMENTS")
  fi

  # Sign inner executables first, then seal the .app bundle.
  if [ -d "${APP_PATH}/Contents/MacOS" ]; then
    find "${APP_PATH}/Contents/MacOS" -type f -perm -111 -print0 | while IFS= read -r -d '' bin; do
      codesign "${SIGN_FLAGS[@]}" "$bin"
    done
  fi
  codesign "${SIGN_FLAGS[@]}" "$APP_PATH"
  codesign --verify --deep --strict --verbose=2 "$APP_PATH"
  SIGNED_STATUS="Developer ID Application (hardened runtime)"

  # Refresh DMG from the hardened-runtime signed .app and sign the DMG itself.
  if [ -n "$DMG_PATH" ]; then
    DMG_STAGE="$(mktemp -d "${TMPDIR:-/tmp}/swell-dmg.XXXXXX")"
    trap 'rm -rf "$DMG_STAGE"' EXIT
    cp -R "$APP_PATH" "${DMG_STAGE}/Swell.app"
    ln -s /Applications "${DMG_STAGE}/Applications"
    hdiutil create -volname "Swell" -srcfolder "$DMG_STAGE" -ov -format UDZO "$DMG_PATH" >/dev/null
    codesign --force --timestamp --sign "$APPLE_SIGNING_IDENTITY" "$DMG_PATH"
    codesign --verify --verbose=2 "$DMG_PATH"
    rm -rf "$DMG_STAGE"
    trap - EXIT
    echo "Signed disk image: ${DMG_PATH}"
  fi
fi

# ---------------------------------------------------------------------------
# 5. Optional Apple Notarization & Stapling
# ---------------------------------------------------------------------------
NOTARIZED_STATUS="skipped"
if [ "$SIGNING_ENABLED" -eq 1 ]; then
  if [ "$NOTARY_MODE" = "none" ]; then
    log_step "5/6 Skipping Apple notarization (credentials not configured)"
    echo "INFO: Set APPLE_NOTARY_PROFILE (or APPLE_ID/APPLE_TEAM_ID/APPLE_APP_PASSWORD or API key vars) to enable notarization."
  else
    log_step "5/6 Submitting to Apple notarytool (--wait) & stapling ticket"
    NOTARY_AUTH_ARGS=()
    case "$NOTARY_MODE" in
      profile)
        NOTARY_AUTH_ARGS=(--keychain-profile "$APPLE_NOTARY_PROFILE")
        ;;
      apikey)
        NOTARY_AUTH_ARGS=(--key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID")
        ;;
      appleid)
        log_warn "APPLE_APP_PASSWORD passes credentials in notarytool argv; prefer APPLE_NOTARY_PROFILE (Keychain profile) or App Store Connect API Key."
        NOTARY_AUTH_ARGS=(--apple-id "$APPLE_ID" --team-id "$APPLE_TEAM_ID" --password "$APPLE_APP_PASSWORD")
        ;;
    esac

    if [ -n "$DMG_PATH" ]; then
      xcrun notarytool submit "$DMG_PATH" "${NOTARY_AUTH_ARGS[@]}" --wait
      xcrun stapler staple "$DMG_PATH"
      xcrun stapler validate "$DMG_PATH"
      # Also staple the standalone .app bundle so local drag/zip installs verify offline.
      xcrun stapler staple "$APP_PATH"
      xcrun stapler validate "$APP_PATH"
    else
      NOTARY_ZIP="${PLATFORM_DIR}/Swell-${APP_VERSION}-notarize.zip"
      ditto -c -k --keepParent "$APP_PATH" "$NOTARY_ZIP"
      xcrun notarytool submit "$NOTARY_ZIP" "${NOTARY_AUTH_ARGS[@]}" --wait
      xcrun stapler staple "$APP_PATH"
      xcrun stapler validate "$APP_PATH"
      rm -f "$NOTARY_ZIP"
    fi

    spctl --assess --type execute -vvv "$APP_PATH"
    NOTARIZED_STATUS="notarized+stapled (${NOTARY_MODE})"
  fi
else
  log_step "5/6 Notarization skipped (requires Developer ID signing)"
fi

# ---------------------------------------------------------------------------
# 6. Emit SHA-256 Release Checksums
# ---------------------------------------------------------------------------
log_step "6/6 Generating ${OUT_DIR}/release-checksums.txt (SHA-256)"

CHECKSUMS_FILE="${OUT_DIR}/release-checksums.txt"
{
  printf '# Swell macOS Release Checksums (SHA-256)\n'
  printf '# Generated UTC : %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf '# Version       : %s\n' "$APP_VERSION"
  printf '# Platform      : %s\n' "$PLATFORM"
  printf '# Signing       : %s\n' "$SIGNED_STATUS"
  printf '# Notarization  : %s\n' "$NOTARIZED_STATUS"
  printf '# License PubKey: sha256:%s\n' "$PUB_SHA256"
  printf '# Verify with   : (cd %s && shasum -a 256 -c release-checksums.txt)\n' "$OUT_DIR"
} > "$CHECKSUMS_FILE"

(
  cd "$OUT_DIR"
  REL_PLATFORM_DIR="$(printf '%s' "$PLATFORM" | tr '/' '-')"
  FOUND_ANY=0
  while IFS= read -r artifact; do
    [ -z "$artifact" ] && continue
    shasum -a 256 "$artifact" >> "release-checksums.txt"
    FOUND_ANY=1
  done < <(
    find "$REL_PLATFORM_DIR" -maxdepth 1 -type f \( -name '*.dmg' -o -name '*.pkg' -o -name '*.zip' \) | sort
    if [ -f "${REL_PLATFORM_DIR}/Swell.app/Contents/MacOS/Swell" ]; then
      printf '%s\n' "${REL_PLATFORM_DIR}/Swell.app/Contents/MacOS/Swell"
    fi
  )
  if [ "$FOUND_ANY" -eq 0 ]; then
    echo "ERROR: No release artifacts found under ${OUT_DIR}/${REL_PLATFORM_DIR} to checksum." >&2
    exit 1
  fi
)

echo "Checksums written to ${CHECKSUMS_FILE}:"
cat "$CHECKSUMS_FILE"
