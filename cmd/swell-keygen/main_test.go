package main

import (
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
