// Command swell-keygen generates Ed25519 keypairs and signs/verifies offline
// SWELL-V1-... license keys for Paddle, direct sales, and reseller activation codes.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

type licensePayload struct {
	Tier        string `json:"tier"`
	Email       string `json:"email,omitempty"`
	IssuedUnix  int64  `json:"iat"`
	ExpiresUnix int64  `json:"exp,omitempty"`
	MaxDevices  int    `json:"dev,omitempty"`
}

func generateKeypair() (pubB64, privB64 string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv), nil
}

func signKey(privB64 string, p licensePayload) (string, error) {
	privBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privB64))
	if err != nil || len(privBytes) != ed25519.PrivateKeySize {
		return "", errors.New("invalid base64 Ed25519 private key")
	}
	if p.Tier != "pro_annual" && p.Tier != "pro_lifetime" {
		return "", fmt.Errorf("invalid tier %q (want pro_annual or pro_lifetime)", p.Tier)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(ed25519.PrivateKey(privBytes), raw)
	return "SWELL-V1-" +
		base64.RawURLEncoding.EncodeToString(raw) + "." +
		base64.RawURLEncoding.EncodeToString(sig), nil
}

func verifyKey(pubB64, key string, now time.Time) (licensePayload, error) {
	pubBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pubB64))
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return licensePayload{}, errors.New("invalid base64 Ed25519 public key")
	}
	key = strings.TrimSpace(key)
	if !strings.HasPrefix(key, "SWELL-V1-") {
		return licensePayload{}, errors.New("missing SWELL-V1- prefix")
	}
	pEnc, sEnc, ok := strings.Cut(strings.TrimPrefix(key, "SWELL-V1-"), ".")
	if !ok {
		return licensePayload{}, errors.New("malformed key structure")
	}
	raw, err := base64.RawURLEncoding.DecodeString(pEnc)
	if err != nil {
		return licensePayload{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(sEnc)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return licensePayload{}, errors.New("invalid signature encoding")
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), raw, sig) {
		return licensePayload{}, errors.New("signature verification failed")
	}
	var p licensePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return licensePayload{}, err
	}
	if p.ExpiresUnix > 0 && now.Unix() > p.ExpiresUnix {
		return licensePayload{}, errors.New("license expired")
	}
	return p, nil
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "gen-keys":
		pub, priv, err := generateKeypair()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("PUBLIC_KEY=%s\nPRIVATE_KEY=%s\n", pub, priv)
	case "sign":
		fs := flag.NewFlagSet("sign", flag.ExitOnError)
		priv := fs.String("priv", "", "base64 Ed25519 private key")
		tier := fs.String("tier", "pro_lifetime", "pro_annual or pro_lifetime")
		email := fs.String("email", "", "customer email (optional)")
		days := fs.Int("days", 0, "validity in days (0 = lifetime; defaults to 365 for pro_annual)")
		devices := fs.Int("devices", 3, "max personal devices")
		_ = fs.Parse(os.Args[2:])
		now := time.Now()
		var exp int64
		if *days > 0 {
			exp = now.Add(time.Duration(*days) * 24 * time.Hour).Unix()
		} else if *tier == "pro_annual" {
			exp = now.Add(365 * 24 * time.Hour).Unix()
		}
		key, err := signKey(*priv, licensePayload{
			Tier:        *tier,
			Email:       *email,
			IssuedUnix:  now.Unix(),
			ExpiresUnix: exp,
			MaxDevices:  *devices,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(key)
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		pub := fs.String("pub", "", "base64 Ed25519 public key")
		key := fs.String("key", "", "SWELL-V1-... license key")
		_ = fs.Parse(os.Args[2:])
		p, err := verifyKey(*pub, *key, time.Now())
		if err != nil {
			fmt.Fprintln(os.Stderr, "INVALID:", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println("VALID")
		fmt.Println(string(out))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  swell-keygen gen-keys
  swell-keygen sign   -priv <b64> -tier pro_lifetime|pro_annual [-email user@example.com] [-days 365] [-devices 3]
  swell-keygen verify -pub <b64>  -key SWELL-V1-...`)
}
