package config

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestOutboundHosts(t *testing.T) {
	planted := []string{"supplier.test"}
	base := []string{"b.example.test", "d.example.test"}
	got, err := outboundHosts(base, []string{"E.example.test.", "a.example.test", "d.example.test", "a.example.test"}, planted)
	if want := []string{"a.example.test", "b.example.test", "d.example.test", "e.example.test"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("the list is %q, %v; want %q", got, err, want)
	}
	if !reflect.DeepEqual(base, []string{"b.example.test", "d.example.test"}) {
		t.Error("the configured list was changed")
	}
	for _, host := range []string{"supplier.test", "id.supplier.test", "ID.Supplier.test."} {
		if got, err := outboundHosts(base, []string{"a.example.test", host}, planted); !errors.Is(err, ErrSupplierHost) || got != nil {
			t.Errorf("%s registered: %q, %v; want ErrSupplierHost and no list", host, got, err)
		}
		if got, err := outboundHosts([]string{host}, nil, planted); !errors.Is(err, ErrSupplierHost) || got != nil {
			t.Errorf("%s configured: %q, %v", host, got, err)
		}
		if !supplierHost(normaliseHost(host), planted) {
			t.Errorf("%s is not the supplier's", host)
		}
	}
	if got, err := outboundHosts(base, []string{"notsupplier.test"}, planted); err != nil || len(got) != 3 {
		t.Errorf("a host that only ends alike: %q, %v", got, err)
	}
	// The exported two read the package's own list.
	was := supplierDomains
	defer func() { supplierDomains = was }()
	supplierDomains = planted
	if _, err := OutboundHosts(base, []string{"id.supplier.test"}); !errors.Is(err, ErrSupplierHost) {
		t.Errorf("OutboundHosts: %v", err)
	}
	if !SupplierHost("ID.supplier.test") || SupplierHost("example.test") {
		t.Error("SupplierHost does not read the list")
	}
}

func TestTheFederationSecret(t *testing.T) {
	const name = "INSTANCE_FEDERATION_CLIENT_SECRET"
	if c, err := loadEnv(base()); err != nil || c.FederationClientSecret != "" {
		t.Errorf("unset: %v", err)
	}
	for _, v := range []string{"p", "a secret ~!", strings.Repeat("x", 1024)} {
		if c, err := loadEnv(with(map[string]string{name: v})); err != nil || c.FederationClientSecret != v {
			t.Errorf("%d characters: %v", len(v), err)
		}
	}
	for _, v := range []string{"ECHO\x01x", "ECHO\nx", "ECHO\x7fx", "ECHO\u00e9", "ECHO" + strings.Repeat("x", 1021)} {
		_, err := loadEnv(with(map[string]string{name: v}))
		refused(t, name, err, ErrInvalid, name)
		if err != nil && strings.Contains(err.Error(), "ECHO") {
			t.Errorf("the error holds the secret: %v", err)
		}
	}
}
