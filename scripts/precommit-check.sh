#!/usr/bin/env bash
# Local pre-commit & pre-release quality/compliance/security gate for Swell.
# Verifies:
#   1. Zero iTunes preview / third-party streaming residual
#   2. Zero private keys, certificates, or .env secrets staged/tracked/untracked
#   3. Real production Ed25519 public key in state_store.go + .gitignore hardening
#   4. Shell script syntax checks (bash -n scripts/*.sh)
#   5. go vet + go tool mygo vet + go test -count=1 ./...

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SKIP_TESTS=0
FAILURES=0

DUMMY_PUBKEY="9u8x5B4m7q8G1W2y5zA3bC4dE5fG6hI7jK8lM9nO0pQ="

usage() {
  cat <<'EOF'
Usage: scripts/precommit-check.sh [options]

Run all local compliance, secret-leak, shell-syntax, vet, and test gates.

Options:
  --skip-tests    Run compliance/security/syntax/vet checks without go test
  -h, --help      Show this help message
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --skip-tests)
      SKIP_TESTS=1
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

pass() {
  printf '[PASS] %s\n' "$1"
}

fail() {
  printf '[FAIL] %s\n' "$1" >&2
  FAILURES=$((FAILURES + 1))
}

cd "$REPO_ROOT"

echo "Running Swell pre-commit & release gates in ${REPO_ROOT}..."

# ---------------------------------------------------------------------------
# 1. Commercial Compliance Gate (No iTunes residual)
# ---------------------------------------------------------------------------
ITUNES_OK=1
if [ -f "itunes.go" ]; then
  fail "Forbidden file itunes.go exists in repository root"
  ITUNES_OK=0
fi
if grep -rnE "itunes\.apple\.com|previewURL|remoteAlbum" ./*.go README.md >/dev/null 2>&1; then
  fail "Forbidden iTunes preview references detected:"
  grep -rnE "itunes\.apple\.com|previewURL|remoteAlbum" ./*.go README.md >&2
  ITUNES_OK=0
fi
if [ "$ITUNES_OK" -eq 1 ]; then
  pass "Commercial compliance gate (zero itunes.go / previewURL / remoteAlbum residual)"
fi

# ---------------------------------------------------------------------------
# 2. Private Key & Sensitive File Leak Prevention Gate
# ---------------------------------------------------------------------------
SECRET_OK=1

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  SENSITIVE_NAME_RE='(\.(key|pem|p12|p8|cer|csr|mobileprovision|provisionprofile)$|(^|/)\.env(\.|$)|(^|/)ed25519_private|(^|/)id_(rsa|ed25519)$|swell-licenses.*\.csv$)'

  # Check staged files, tracked files, and non-ignored untracked files.
  CANDIDATE_FILES="$(
    {
      git diff --cached --name-only 2>/dev/null || true
      git ls-files 2>/dev/null || true
      git ls-files --others --exclude-standard 2>/dev/null || true
    } | sort -u
  )"

  BAD_FILES="$(printf '%s\n' "$CANDIDATE_FILES" | grep -E "$SENSITIVE_NAME_RE" || true)"
  if [ -n "$BAD_FILES" ]; then
    fail "Sensitive key/cert/env files detected in git tracked/staged/untracked set:"
    printf '%s\n' "$BAD_FILES" >&2
    SECRET_OK=0
  fi

  # Scan staged diff added lines for hardcoded private key material.
  STAGED_SECRET_HITS="$(
    git diff --cached -U0 -- . ':!scripts/precommit-check.sh' 2>/dev/null \
      | grep -E '^\+.*(BEGIN (RSA |EC |OPENSSH |ENCRYPTED )?PRIVATE KEY|PRIVATE_KEY=[A-Za-z0-9+/=]{40,})' || true
  )"
  if [ -n "$STAGED_SECRET_HITS" ]; then
    fail "Staged diff appears to contain plaintext private key material!"
    SECRET_OK=0
  fi

  # Also scan tracked/working tree source/doc files for leaked PEM blocks or concrete PRIVATE_KEY literals.
  WORKTREE_SECRET_HITS="$(
    grep -rnE --exclude-dir=.git --exclude-dir=build --exclude-dir=.mygo --exclude-dir=artifacts \
      --exclude=precommit-check.sh \
      '(BEGIN (RSA |EC |OPENSSH |ENCRYPTED )?PRIVATE KEY|PRIVATE_KEY=[A-Za-z0-9+/=]{40,})' . 2>/dev/null || true
  )"
  if [ -n "$WORKTREE_SECRET_HITS" ]; then
    fail "Working tree contains plaintext private key material:"
    printf '%s\n' "$WORKTREE_SECRET_HITS" | cut -d: -f1,2 >&2
    SECRET_OK=0
  fi
fi

# Verify .gitignore contains essential secret & artifact ignores.
for pattern in 'build/' '\*\.key' '\*\.pem' '\.env' '\.DS_Store' '\*\.dmg' '\*\.pkg'; do
  if ! grep -Eq "^${pattern}$" .gitignore 2>/dev/null; then
    fail ".gitignore is missing required ignore rule matching /${pattern}/"
    SECRET_OK=0
  fi
done

if [ "$SECRET_OK" -eq 1 ]; then
  pass "Secret & sensitive-file leak gate (zero .key/.pem/.env tracked or staged)"
fi

# ---------------------------------------------------------------------------
# 3. Production Ed25519 Public Key Gate
# ---------------------------------------------------------------------------
PUB_OK=1
PUB_KEY_B64="$(sed -n 's/^var licenseVerifyPubKeyB64 = "\([^"]*\)"/\1/p' state_store.go | head -n 1)"
if [ -z "$PUB_KEY_B64" ]; then
  fail "state_store.go is missing var licenseVerifyPubKeyB64"
  PUB_OK=0
elif [ "$PUB_KEY_B64" = "$DUMMY_PUBKEY" ]; then
  fail "state_store.go still contains the dummy placeholder public key"
  PUB_OK=0
else
  PUB_LEN="$(printf '%s' "$PUB_KEY_B64" | base64 -d 2>/dev/null | wc -c | tr -d ' ')"
  if [ "$PUB_LEN" -ne 32 ]; then
    fail "state_store.go licenseVerifyPubKeyB64 does not decode to 32 bytes (got ${PUB_LEN})"
    PUB_OK=0
  fi
fi
if [ "$PUB_OK" -eq 1 ]; then
  PUB_SHA256="$(printf '%s' "$PUB_KEY_B64" | base64 -d | shasum -a 256 | awk '{print $1}')"
  pass "Production Ed25519 public key gate (32 bytes, sha256:${PUB_SHA256:0:16}...)"
fi

# ---------------------------------------------------------------------------
# 4. Shell Script Syntax Check
# ---------------------------------------------------------------------------
SH_OK=1
if [ -d "scripts" ]; then
  for shfile in scripts/*.sh; do
    [ -e "$shfile" ] || continue
    if ! bash -n "$shfile"; then
      fail "bash -n failed for ${shfile}"
      SH_OK=0
    fi
  done
fi
if [ "$SH_OK" -eq 1 ]; then
  pass "Shell script syntax gate (bash -n scripts/*.sh)"
fi

# ---------------------------------------------------------------------------
# 5. Go Vet, MyGo Vet, and Test Suite
# ---------------------------------------------------------------------------
if go vet ./...; then
  pass "go vet ./..."
else
  fail "go vet ./... failed"
fi

if go tool mygo vet; then
  pass "go tool mygo vet"
else
  fail "go tool mygo vet failed"
fi

if [ "$SKIP_TESTS" -eq 0 ]; then
  if go test -count=1 ./...; then
    pass "go test -count=1 ./..."
  else
    fail "go test -count=1 ./... failed"
  fi
else
  echo "[SKIP] go test (--skip-tests)"
fi

echo ""
if [ "$FAILURES" -ne 0 ]; then
  echo "PRE-COMMIT CHECK FAILED (${FAILURES} gate(s) failed)." >&2
  exit 1
fi
echo "ALL PRE-COMMIT GATES PASSED."
