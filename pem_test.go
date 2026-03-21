package pembag_test

import (
	"testing"

	"github.com/sean9999/pembag"
)

const testPEM = `-----BEGIN CERTIFICATE-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0Z3VS5JJcds3xHn/ygWe
-----END CERTIFICATE-----
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7o4qne60TB3wo
-----END PRIVATE KEY-----
`

func TestDecode(t *testing.T) {
	bag, err := pembag.Decode([]byte(testPEM))
	if err != nil {
		t.Fatal(err)
	}
	if bag.Len() != 2 {
		t.Fatalf("expected 2 blocks, got %d", bag.Len())
	}
}

func TestFilter(t *testing.T) {
	bag, err := pembag.Decode([]byte(testPEM))
	if err != nil {
		t.Fatal(err)
	}
	certs := bag.Get("CERTIFICATE")
	if certs.Len() != 1 {
		t.Fatalf("expected 1 CERTIFICATE block, got %d", certs.Len())
	}
	keys := bag.Get("PRIVATE KEY")
	if keys.Len() != 1 {
		t.Fatalf("expected 1 PRIVATE KEY block, got %d", keys.Len())
	}
}

func TestEncode(t *testing.T) {
	bag, err := pembag.Decode([]byte(testPEM))
	if err != nil {
		t.Fatal(err)
	}
	out, err := bag.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("encoded output is empty")
	}
}

func TestEmptyInput(t *testing.T) {
	_, err := pembag.Decode([]byte("not pem"))
	if err == nil {
		t.Fatal("expected error for non-PEM input")
	}
}
