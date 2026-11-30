package tools

import (
	"crypto"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func b64seg(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}

// JWTDecode decodes a token and, if key is given, verifies its signature.
// key is an HMAC secret or a PEM public key / certificate.
func JWTDecode(token, key string, now time.Time) (Result, error) {
	token = strings.Join(strings.Fields(token), "")
	token = strings.TrimPrefix(strings.TrimPrefix(token, "Bearer"), "bearer")
	if token == "" {
		return R(""), nil
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Result{}, fmt.Errorf("a JWT has 3 dot-separated parts, this has %d", len(parts))
	}
	hb, err := b64seg(parts[0])
	if err != nil {
		return Result{}, fmt.Errorf("header: %v", err)
	}
	pb, err := b64seg(parts[1])
	if err != nil {
		return Result{}, fmt.Errorf("payload: %v", err)
	}
	hv, err := ParseJSON(string(hb))
	if err != nil {
		return Result{}, fmt.Errorf("header: %v", err)
	}
	pv, err := ParseJSON(string(pb))
	if err != nil {
		return Result{}, fmt.Errorf("payload: %v", err)
	}

	var b strings.Builder
	b.WriteString(dimLine("header") + "\n" + EncodeJSON(hv, "  ") + "\n\n")
	b.WriteString(dimLine("payload") + "\n" + EncodeJSON(pv, "  ") + "\n")

	status := []string{}
	if o, ok := pv.(*Object); ok {
		var times []string
		for _, k := range []string{"iat", "nbf", "exp"} {
			if n, ok := o.M[k].(json.Number); ok {
				if f, err := n.Float64(); err == nil {
					t := time.Unix(int64(f), 0)
					times = append(times, dimLabel(k, 3)+t.Local().Format("2006-01-02 15:04:05 MST")+dimStyle.Render("  "+relative(t, now)))
					switch {
					case k == "exp" && t.Before(now):
						status = append(status, errText("expired "+Humanize(now.Sub(t))+" ago"))
					case k == "exp":
						status = append(status, okText("expires in "+Humanize(t.Sub(now))))
					case k == "nbf" && t.After(now):
						status = append(status, errText("not valid yet"))
					}
				}
			}
		}
		if len(times) > 0 {
			b.WriteString("\n" + dimLine("times") + "\n" + strings.Join(times, "\n") + "\n")
		}
	}

	alg := ""
	if o, ok := hv.(*Object); ok {
		alg, _ = o.M["alg"].(string)
	}
	sig := dimStyle.Render("signature not checked (add a secret or public key)")
	if strings.TrimSpace(key) != "" {
		if err := verifyJWT(token, key); err != nil {
			sig = errText("signature invalid: " + err.Error())
		} else {
			sig = okText("signature verified (" + alg + ")")
		}
	}
	status = append(status, sig)
	b.WriteString("\n" + strings.Join(status, "\n"))
	return Result{Out: b.String(), Info: alg, Copy: EncodeJSON(pv, "  ")}, nil
}

func okText(s string) string  { return insStyle.Render("✓ " + s) }
func errText(s string) string { return remStyle.Render("✗ " + s) }

func verifyJWT(token, key string) error {
	_, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		switch t.Method.(type) {
		case *jwt.SigningMethodHMAC:
			return []byte(key), nil
		default:
			return parsePublicKey(key)
		}
	}, jwt.WithoutClaimsValidation())
	if err != nil {
		// Strip the library's generic prefix.
		msg := err.Error()
		if i := strings.LastIndex(msg, ": "); i >= 0 {
			msg = msg[i+2:]
		}
		return errors.New(msg)
	}
	return nil
}

func parsePublicKey(s string) (crypto.PublicKey, error) {
	blk, _ := pem.Decode([]byte(strings.TrimSpace(s)))
	if blk == nil {
		return nil, errors.New("key must be a PEM public key or certificate")
	}
	switch blk.Type {
	case "CERTIFICATE":
		c, err := x509.ParseCertificate(blk.Bytes)
		if err != nil {
			return nil, err
		}
		return c.PublicKey, nil
	case "RSA PUBLIC KEY":
		return x509.ParsePKCS1PublicKey(blk.Bytes)
	}
	return x509.ParsePKIXPublicKey(blk.Bytes)
}

func parsePrivateKey(s string) (crypto.PrivateKey, error) {
	blk, _ := pem.Decode([]byte(strings.TrimSpace(s)))
	if blk == nil {
		return nil, errors.New("this algorithm needs a PEM private key")
	}
	switch blk.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(blk.Bytes)
	case "EC PRIVATE KEY":
		return x509.ParseECPrivateKey(blk.Bytes)
	}
	return x509.ParsePKCS8PrivateKey(blk.Bytes)
}

// JWTAlgs in option order.
var JWTAlgs = []string{"HS256", "HS384", "HS512", "RS256", "RS384", "RS512", "PS256", "ES256", "ES384", "EdDSA"}

// JWTSign signs a JSON payload. exp/iat are left as given.
func JWTSign(payload, key string, alg int) (Result, error) {
	if strings.TrimSpace(payload) == "" {
		return Result{Info: "paste a JSON payload"}, nil
	}
	var claims jwt.MapClaims
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	if err := dec.Decode(&claims); err != nil {
		if _, perr := ParseJSON(payload); perr != nil {
			return Result{}, fmt.Errorf("payload: %v", perr)
		}
		return Result{}, errors.New("payload must be a JSON object")
	}
	if key == "" {
		return Result{Info: "add a secret or private key"}, nil
	}
	m := jwt.GetSigningMethod(JWTAlgs[alg])
	var k any = []byte(key)
	if !strings.HasPrefix(JWTAlgs[alg], "HS") {
		pk, err := parsePrivateKey(key)
		if err != nil {
			return Result{}, err
		}
		k = pk
	}
	s, err := jwt.NewWithClaims(m, claims).SignedString(k)
	if err != nil {
		return Result{}, err
	}
	return Result{Out: s, Info: JWTAlgs[alg]}, nil
}
