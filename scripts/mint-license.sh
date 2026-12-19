#!/usr/bin/env bash
# Mint one or more offline Ed25519 SWELL-V1-... license keys via cmd/swell-keygen.
# Reads the production private key from ~/.config/swell-release/ed25519_private.key
# (override via SWELL_PRIV_KEY_FILE) and never prints private key material.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PRIV_KEY_FILE="${SWELL_PRIV_KEY_FILE:-${HOME}/.config/swell-release/ed25519_private.key}"
PUB_KEY_EXPLICIT=0
if [ -n "${SWELL_PUB_KEY_FILE:-}" ]; then
  PUB_KEY_FILE="$SWELL_PUB_KEY_FILE"
  PUB_KEY_EXPLICIT=1
else
  PUB_KEY_FILE="${HOME}/.config/swell-release/ed25519_public.key"
fi

COUNT=1
TIER="pro_lifetime"
EMAIL=""
DAYS=0
DEVICES=3
BATCH_LABEL=""
OUT_FILE=""
FORCE_CSV=0
VERIFY=1

usage() {
  cat <<'EOF'
Usage: scripts/mint-license.sh [options]

Mint single or batch offline Ed25519 SWELL-V1-... license keys for Paddle,
direct orders, early-bird presales, SSPAI (少数派), or Digitalychi (数码荔枝).

Options:
  -n, --count <N>          Number of keys to mint (default: 1; N > 1 outputs CSV)
  -t, --tier <tier>        License tier: pro_lifetime | pro_annual (default: pro_lifetime)
  -e, --email <email>      Customer email or reseller tag (optional)
  -d, --days <days>        Validity in days (0 = lifetime; pro_annual defaults to 365)
      --devices <N>        Max personal devices (default: 3)
  -b, --batch <label>      Batch tag for reseller CSV tracking (e.g. sspai-202612)
  -o, --out <file>         Write output to file instead of stdout (recommend path outside repo)
      --pub-file <file>    Explicit base64 Ed25519 public key file for verification (overrides state_store.go)
      --csv                Force CSV output even when -n 1
      --no-verify          Skip post-mint public-key verification
  -h, --help               Show this help message

Environment:
  SWELL_PRIV_KEY_FILE      Path to base64 Ed25519 private key file
                           (default: ~/.config/swell-release/ed25519_private.key)
  SWELL_PUB_KEY_FILE       Explicit path to base64 Ed25519 public key file for verification
                           (takes precedence over licenseVerifyPubKeyB64 in state_store.go when set)

Examples:
  # Single lifetime key for a direct/Paddle buyer
  scripts/mint-license.sh -t pro_lifetime -e alice@example.com

  # Single 1-year Pro key
  scripts/mint-license.sh -t pro_annual -d 365 -e bob@example.com

  # Batch of 50 unique lifetime keys as CSV for SSPAI / Digitalychi
  scripts/mint-license.sh -n 50 -t pro_lifetime -b sspai-earlybird -o ~/Desktop/sspai-50.csv
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    -n|--count)
      COUNT="${2:-}"
      shift 2
      ;;
    -t|--tier)
      TIER="${2:-}"
      shift 2
      ;;
    -e|--email)
      EMAIL="${2:-}"
      shift 2
      ;;
    -d|--days)
      DAYS="${2:-}"
      shift 2
      ;;
    --devices)
      DEVICES="${2:-}"
      shift 2
      ;;
    -b|--batch)
      BATCH_LABEL="${2:-}"
      shift 2
      ;;
    -o|--out)
      OUT_FILE="${2:-}"
      shift 2
      ;;
    --pub-file)
      PUB_KEY_FILE="${2:-}"
      PUB_KEY_EXPLICIT=1
      shift 2
      ;;
    --csv)
      FORCE_CSV=1
      shift
      ;;
    --no-verify)
      VERIFY=0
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

case "$TIER" in
  pro_lifetime|pro_annual) ;;
  *)
    echo "ERROR: Invalid --tier '$TIER' (must be pro_lifetime or pro_annual)" >&2
    exit 2
    ;;
esac

if ! printf '%s' "$COUNT" | grep -Eq '^[1-9][0-9]*$'; then
  echo "ERROR: --count must be a positive integer (got '$COUNT')" >&2
  exit 2
fi
if ! printf '%s' "$DAYS" | grep -Eq '^[0-9]+$'; then
  echo "ERROR: --days must be a non-negative integer (got '$DAYS')" >&2
  exit 2
fi
if ! printf '%s' "$DEVICES" | grep -Eq '^[1-9][0-9]*$'; then
  echo "ERROR: --devices must be a positive integer (got '$DEVICES')" >&2
  exit 2
fi

if [ ! -f "$PRIV_KEY_FILE" ]; then
  echo "ERROR: Private key file not found: $PRIV_KEY_FILE" >&2
  echo "Hint: Set SWELL_PRIV_KEY_FILE or initialize ~/.config/swell-release/ed25519_private.key (chmod 600)." >&2
  exit 1
fi

# Check file permissions on macOS (stat -f) or Linux (stat -c).
PRIV_PERM=""
if stat -f '%Lp' "$PRIV_KEY_FILE" >/dev/null 2>&1; then
  PRIV_PERM="$(stat -f '%Lp' "$PRIV_KEY_FILE")"
elif stat -c '%a' "$PRIV_KEY_FILE" >/dev/null 2>&1; then
  PRIV_PERM="$(stat -c '%a' "$PRIV_KEY_FILE")"
fi
if [ -n "$PRIV_PERM" ] && [ "$PRIV_PERM" != "600" ] && [ "$PRIV_PERM" != "400" ]; then
  echo "WARN: Private key file $PRIV_KEY_FILE has permissions $PRIV_PERM (recommended: 600)." >&2
fi

if [ ! -s "$PRIV_KEY_FILE" ]; then
  echo "ERROR: Private key file is empty: $PRIV_KEY_FILE" >&2
  exit 1
fi

# Resolve public key for verification:
# Explicit --pub-file or SWELL_PUB_KEY_FILE takes highest priority (supporting staging / -ldflags / key rotation);
# otherwise default to state_store.go's embedded licenseVerifyPubKeyB64, falling back to ~/.config/swell-release/ed25519_public.key.
PUB_KEY_B64=""
PUB_SOURCE=""
if [ "$VERIFY" -eq 1 ]; then
  if [ "$PUB_KEY_EXPLICIT" -eq 1 ]; then
    if [ ! -f "$PUB_KEY_FILE" ]; then
      echo "ERROR: Explicitly specified public key file not found: $PUB_KEY_FILE" >&2
      exit 1
    fi
    PUB_KEY_B64="$(tr -d ' \t\r\n' < "$PUB_KEY_FILE")"
    if [ -z "$PUB_KEY_B64" ]; then
      echo "ERROR: Explicitly specified public key file is empty: $PUB_KEY_FILE" >&2
      exit 1
    fi
    PUB_SOURCE="$PUB_KEY_FILE"
  else
    STATE_STORE_PUB="$(sed -n 's/^var licenseVerifyPubKeyB64 = "\([^"]*\)"/\1/p' "${REPO_ROOT}/state_store.go" | head -n 1)"
    if [ -n "$STATE_STORE_PUB" ]; then
      PUB_KEY_B64="$STATE_STORE_PUB"
      PUB_SOURCE="state_store.go"
    elif [ -f "$PUB_KEY_FILE" ]; then
      PUB_KEY_B64="$(tr -d ' \t\r\n' < "$PUB_KEY_FILE")"
      PUB_SOURCE="$PUB_KEY_FILE"
    fi
  fi
  if [ -z "$PUB_KEY_B64" ]; then
    echo "ERROR: Cannot verify keys because neither state_store.go nor $PUB_KEY_FILE provided a public key." >&2
    exit 1
  fi
fi

# Warn if writing exported batch codes inside the git repository.
if [ -n "$OUT_FILE" ]; then
  OUT_DIR_ABS="$(cd "$(dirname "$OUT_FILE")" 2>/dev/null && pwd || true)"
  case "$OUT_DIR_ABS" in
    "$REPO_ROOT"|"$REPO_ROOT"/*)
      echo "WARN: Output path '$OUT_FILE' is inside the repository. Do NOT commit issued customer codes." >&2
      ;;
  esac
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/swell-mint.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

KEYGEN_BIN="${TMP_DIR}/swell-keygen"
(cd "$REPO_ROOT" && go build -o "$KEYGEN_BIN" ./cmd/swell-keygen)

IS_CSV=0
if [ "$COUNT" -gt 1 ] || [ "$FORCE_CSV" -eq 1 ]; then
  IS_CSV=1
fi

if [ -z "$BATCH_LABEL" ]; then
  BATCH_LABEL="batch-$(date -u +%Y%m%d-%H%M%S)"
fi

csv_escape() {
  local val="$1"
  val="${val//\"/\"\"}"
  printf '"%s"' "$val"
}

OUTPUT_TMP="${TMP_DIR}/output.txt"
KEYS_SEEN="${TMP_DIR}/keys.txt"
: > "$OUTPUT_TMP"
: > "$KEYS_SEEN"

if [ "$IS_CSV" -eq 1 ]; then
  printf 'seq,batch,tier,email_or_tag,issued_utc,expires_utc,max_devices,license_key\n' >> "$OUTPUT_TMP"
fi

ISSUED_UTC="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
EFFECTIVE_DAYS="$DAYS"
if [ "$EFFECTIVE_DAYS" -eq 0 ] && [ "$TIER" = "pro_annual" ]; then
  EFFECTIVE_DAYS=365
fi
if [ "$EFFECTIVE_DAYS" -gt 0 ]; then
  if date -u -v "+${EFFECTIVE_DAYS}d" +%Y-%m-%dT%H:%M:%SZ >/dev/null 2>&1; then
    EXPIRES_UTC="$(date -u -v "+${EFFECTIVE_DAYS}d" +%Y-%m-%dT%H:%M:%SZ)"
  else
    EXPIRES_UTC="$(date -u -d "+${EFFECTIVE_DAYS} days" +%Y-%m-%dT%H:%M:%SZ)"
  fi
else
  EXPIRES_UTC="lifetime"
fi

i=1
while [ "$i" -le "$COUNT" ]; do
  SEQ_PAD="$(printf '%04d' "$i")"
  ROW_EMAIL="$EMAIL"

  # Ed25519 signatures are deterministic: in batch mode, embed a unique slot tag
  # into the optional email/tag payload field so every issued key is guaranteed unique
  # even when dozens of codes are minted in the same second.
  if [ "$COUNT" -gt 1 ]; then
    if [ -z "$ROW_EMAIL" ]; then
      ROW_EMAIL="${BATCH_LABEL}-${SEQ_PAD}"
    elif printf '%s' "$ROW_EMAIL" | grep -q '@'; then
      LOCAL_PART="${ROW_EMAIL%@*}"
      DOMAIN_PART="${ROW_EMAIL#*@}"
      ROW_EMAIL="${LOCAL_PART}+${BATCH_LABEL}-${SEQ_PAD}@${DOMAIN_PART}"
    else
      ROW_EMAIL="${ROW_EMAIL}-${SEQ_PAD}"
    fi
  fi

  SIGN_ARGS=(-priv-file "$PRIV_KEY_FILE" -tier "$TIER" -days "$DAYS" -devices "$DEVICES")
  if [ -n "$ROW_EMAIL" ]; then
    SIGN_ARGS+=(-email "$ROW_EMAIL")
  fi

  KEY="$("$KEYGEN_BIN" sign "${SIGN_ARGS[@]}")"

  if [ "$VERIFY" -eq 1 ]; then
    "$KEYGEN_BIN" verify -pub "$PUB_KEY_B64" -key "$KEY" >/dev/null
  fi

  printf '%s\n' "$KEY" >> "$KEYS_SEEN"

  if [ "$IS_CSV" -eq 1 ]; then
    printf '%s,%s,%s,%s,%s,%s,%s,%s\n' \
      "$i" \
      "$(csv_escape "$BATCH_LABEL")" \
      "$(csv_escape "$TIER")" \
      "$(csv_escape "$ROW_EMAIL")" \
      "$(csv_escape "$ISSUED_UTC")" \
      "$(csv_escape "$EXPIRES_UTC")" \
      "$DEVICES" \
      "$(csv_escape "$KEY")" >> "$OUTPUT_TMP"
  else
    printf '%s\n' "$KEY" >> "$OUTPUT_TMP"
  fi

  i=$((i + 1))
done

UNIQUE_COUNT="$(sort -u "$KEYS_SEEN" | wc -l | tr -d ' ')"
if [ "$UNIQUE_COUNT" -ne "$COUNT" ]; then
  echo "ERROR: Uniqueness check failed ($UNIQUE_COUNT unique keys for $COUNT requested)." >&2
  exit 1
fi

if [ "$VERIFY" -eq 1 ]; then
  VERIFY_NOTE="verified via ${PUB_SOURCE}"
else
  VERIFY_NOTE="verification skipped via --no-verify"
fi

if [ -n "$OUT_FILE" ]; then
  mkdir -p "$(dirname "$OUT_FILE")"
  umask 077
  cp "$OUTPUT_TMP" "$OUT_FILE"
  chmod 600 "$OUT_FILE"
  echo "Minted ${COUNT} unique ${TIER} license key(s) -> ${OUT_FILE} (mode 600, ${VERIFY_NOTE})." >&2
else
  cat "$OUTPUT_TMP"
  echo "Minted ${COUNT} unique ${TIER} license key(s) (${VERIFY_NOTE})." >&2
fi
