package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestKeygenRoundTrip(t *testing.T) {
	pub, priv, err := generateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	key, err := signKey(priv, licensePayload{
		Tier:       "pro_lifetime",
		Email:      "buyer@swell.app",
		IssuedUnix: now.Unix(),
		MaxDevices: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := verifyKey(pub, key, now)
	if err != nil {
		t.Fatalf("verifyKey failed: %v", err)
	}
	if got.Tier != "pro_lifetime" || got.Email != "buyer@swell.app" || got.MaxDevices != 3 {
		t.Fatalf("unexpected payload: %+v", got)
	}
	if _, err := verifyKey(pub, key+"tamper", now); err == nil {
		t.Fatal("expected tampered key to fail")
	}
}

func TestSignRejectsCLIPrivAndSupportsFileAndStdin(t *testing.T) {
	pub, priv, err := generateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()

	// Passing raw private key via -priv CLI flag MUST be rejected (H4).
	var out bytes.Buffer
	err = runSign([]string{"-priv", priv, "-tier", "pro_lifetime"}, nil, &out, now)
	if err == nil || !strings.Contains(err.Error(), "-priv-file") {
		t.Fatalf("expected -priv CLI arg to be rejected with guidance, got err=%v", err)
	}

	// -priv-file reads private key safely from file without argv exposure.
	privPath := filepath.Join(t.TempDir(), "ed25519_private.key")
	if err := os.WriteFile(privPath, []byte(priv+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runSign([]string{"-priv-file", privPath, "-tier", "pro_lifetime", "-email", "file@swell.app"}, nil, &out, now); err != nil {
		t.Fatalf("runSign -priv-file failed: %v", err)
	}
	keyFromFile := strings.TrimSpace(out.String())
	if p, err := verifyKey(pub, keyFromFile, now); err != nil || p.Email != "file@swell.app" {
		t.Fatalf("verify key from -priv-file failed: payload=%+v err=%v", p, err)
	}

	// -priv-stdin reads private key safely from stdin without argv exposure.
	out.Reset()
	if err := runSign([]string{"-priv-stdin", "-tier", "pro_annual", "-days", "365", "-email", "stdin@swell.app"}, strings.NewReader(priv+"\n"), &out, now); err != nil {
		t.Fatalf("runSign -priv-stdin failed: %v", err)
	}
	keyFromStdin := strings.TrimSpace(out.String())
	if p, err := verifyKey(pub, keyFromStdin, now); err != nil || p.Tier != "pro_annual" || p.Email != "stdin@swell.app" {
		t.Fatalf("verify key from -priv-stdin failed: payload=%+v err=%v", p, err)
	}
}
