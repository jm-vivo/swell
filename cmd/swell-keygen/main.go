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
	"io"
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

func readPrivateKey(privFlag, privFile string, privStdin bool, stdin io.Reader) (string, error) {
	if strings.TrimSpace(privFlag) != "" {
		return "", errors.New("refusing -priv CLI argument: passing raw private keys on the command line exposes secrets in process lists; use -priv-file <path> or -priv-stdin")
	}
	if privFile != "" && privStdin {
		return "", errors.New("specify only one of -priv-file or -priv-stdin")
	}
	var raw []byte
	var err error
	switch {
	case privFile != "":
		raw, err = os.ReadFile(privFile)
		if err != nil {
			return "", fmt.Errorf("read private key file: %w", err)
		}
	case privStdin:
		if stdin == nil {
			return "", errors.New("stdin unavailable")
		}
		raw, err = io.ReadAll(io.LimitReader(stdin, 4096))
		if err != nil {
			return "", fmt.Errorf("read private key from stdin: %w", err)
		}
	default:
		return "", errors.New("missing private key source: provide -priv-file <path> or -priv-stdin")
	}
	key := strings.TrimSpace(string(raw))
	if key == "" {
		return "", errors.New("private key input is empty")
	}
	return key, nil
}

func runSign(args []string, stdin io.Reader, stdout io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	privDeprecated := fs.String("priv", "", "DISALLOWED: do not pass private keys on the command line")
	privFile := fs.String("priv-file", "", "path to file containing base64 Ed25519 private key (mode 0600)")
	privStdin := fs.Bool("priv-stdin", false, "read base64 Ed25519 private key from stdin")
	tier := fs.String("tier", "pro_lifetime", "pro_annual or pro_lifetime")
	email := fs.String("email", "", "customer email (optional)")
	days := fs.Int("days", 0, "validity in days (0 = lifetime; defaults to 365 for pro_annual)")
	devices := fs.Int("devices", 3, "max personal devices")
	if err := fs.Parse(args); err != nil {
		return err
	}
	privB64, err := readPrivateKey(*privDeprecated, *privFile, *privStdin, stdin)
	if err != nil {
		return err
	}
	var exp int64
	if *days > 0 {
		exp = now.Add(time.Duration(*days) * 24 * time.Hour).Unix()
	} else if *tier == "pro_annual" {
		exp = now.Add(365 * 24 * time.Hour).Unix()
	}
	key, err := signKey(privB64, licensePayload{
		Tier:        *tier,
		Email:       *email,
		IssuedUnix:  now.Unix(),
		ExpiresUnix: exp,
		MaxDevices:  *devices,
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, key)
	return err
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
		if err := runSign(os.Args[2:], os.Stdin, os.Stdout, time.Now()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		pub := fs.String("pub", "", "base64 Ed25519 public key")
		pubFile := fs.String("pub-file", "", "path to file containing base64 Ed25519 public key")
		key := fs.String("key", "", "SWELL-V1-... license key")
		_ = fs.Parse(os.Args[2:])
		pubVal := strings.TrimSpace(*pub)
		if *pubFile != "" {
			raw, err := os.ReadFile(*pubFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, "INVALID:", err)
				os.Exit(1)
			}
			pubVal = strings.TrimSpace(string(raw))
		}
		p, err := verifyKey(pubVal, *key, time.Now())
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
  swell-keygen sign   (-priv-file <path> | -priv-stdin) -tier pro_lifetime|pro_annual [-email user@example.com] [-days 365] [-devices 3]
  swell-keygen verify (-pub <b64> | -pub-file <path>)   -key SWELL-V1-...`)
}
