package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// block is a key's PEM text. A key is made when the test runs and is in no file.
func block(kind string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
}

func rsaKey(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestTheGitHubVariables(t *testing.T) {
	const repo, id, private = "INSTANCE_GITHUB_REPOSITORY", "INSTANCE_GITHUB_APP_ID", "INSTANCE_GITHUB_APP_PRIVATE_KEY"
	t.Setenv("GODEBUG", "rsa1024min=0") // to make the short key this test refuses
	key := rsaKey(t, 2048)
	pkcs1 := block("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key))
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8 := block("PRIVATE KEY", der)
	withThree := func(k string) map[string]string {
		return with(map[string]string{repo: "north-lane/instance.copy", id: "123456", private: k})
	}

	// The key, in each form a hosting variable may carry it.
	for name, v := range map[string]string{
		"PKCS#1":                  pkcs1,
		"PKCS#8":                  pkcs8,
		"without the last line":   strings.TrimSpace(pkcs1),
		"lines ended with CR LF":  strings.ReplaceAll(pkcs1, "\n", "\r\n"),
		"on one line":             strings.ReplaceAll(pkcs1, "\n", `\n`),
		"on one line, no newline": strings.ReplaceAll(strings.TrimSpace(pkcs8), "\n", `\n`),
	} {
		c, err := loadEnv(withThree(v))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !c.GitHub.Enabled() || !c.GitHub.Key().Equal(key) || c.GitHub.AppID != "123456" || c.GitHub.Repository != "north-lane/instance.copy" {
			t.Errorf("%s: the three variables did not reach the configuration", name)
		}
		if !reflect.DeepEqual(c.AllowList, []string{"api.anthropic.com", "api.github.com"}) {
			t.Errorf("%s: AllowList = %q", name, c.AllowList)
		}
		// Nothing that prints or encodes the configuration reaches the key.
		encoded, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c), string(encoded)} {
			if strings.Contains(text, key.D.String()) || strings.Contains(text, key.N.String()) || strings.Contains(text, "PRIVATE") {
				t.Errorf("%s: a printed configuration holds the key", name)
			}
		}
	}

	// None at all, and the repository alone, which is the state before the App is made.
	c, err := loadEnv(base())
	if err != nil || c.GitHub.Enabled() || c.GitHub.Key() != nil || !reflect.DeepEqual(c.AllowList, []string{"api.anthropic.com"}) {
		t.Errorf("none set: %v, allow-list %q", err, c.AllowList)
	}
	c, err = loadEnv(with(map[string]string{repo: "o/r"}))
	if err != nil || c.GitHub.Enabled() || !reflect.DeepEqual(c.AllowList, []string{"api.anthropic.com", "api.github.com"}) {
		t.Errorf("the repository alone: %v, allow-list %q", err, c.AllowList)
	}

	// The missing one is named.
	for _, m := range []struct {
		set  map[string]string
		want string
	}{
		{map[string]string{id: "1"}, repo},
		{map[string]string{private: pkcs1}, repo},
		{map[string]string{id: "1", private: pkcs1}, repo},
		{map[string]string{repo: "o/r", id: "1"}, private},
		{map[string]string{repo: "o/r", private: pkcs1}, id},
	} {
		_, err := loadEnv(with(m.set))
		refused(t, fmt.Sprintf("%d set", len(m.set)), err, ErrMissing, m.want)
	}

	// A bad one is named, and no error holds its value.
	short := block("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(rsaKey(t, 1024)))
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecDER, err := x509.MarshalPKCS8PrivateKey(ec)
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{
		"a short key":   short,
		"a public key":  block("RSA PUBLIC KEY", x509.MarshalPKCS1PublicKey(&key.PublicKey)),
		"an EC key":     block("PRIVATE KEY", ecDER),
		"no PEM":        "PLANTED-KEY-VALUE",
		"a cut key":     pkcs1[:len(pkcs1)/2],
		"two keys":      pkcs1 + pkcs1,
		"text after it": pkcs1 + "PLANTED-KEY-VALUE",
	} {
		_, err := loadEnv(withThree(v))
		refused(t, name, err, ErrInvalid, private)
		if err != nil && (strings.Contains(err.Error(), "PLANTED") || strings.Contains(err.Error(), "BEGIN")) {
			t.Errorf("%s: the error holds the value", name)
		}
	}
	for _, v := range []string{"north-lane", "/r", "o/", "o/r/x", "o/..", "https://github.com/o/r", "o r/x", "-o/r", "o/r?x"} {
		_, err := loadEnv(with(map[string]string{repo: v}))
		refused(t, v, err, ErrInvalid, repo)
	}
	for _, v := range []string{"abc", "0", "-1", "1.5", "12345678901234567890"} {
		_, err := loadEnv(with(map[string]string{repo: "o/r", id: v, private: pkcs1}))
		refused(t, v, err, ErrInvalid, id)
	}
	env := with(map[string]string{repo: "o/r"})
	if _, err := load(lookup(env), environ(env), []string{"github.com"}); !errors.Is(err, ErrSupplierHost) {
		t.Errorf("a supplier's GitHub host: %v", err)
	}
}
