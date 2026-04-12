package pembag_test

import (
	"encoding/pem"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sean9999/pembag"
)

func testFile(t testing.TB, name string) *os.File {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	require.NoError(t, err)
	return f
}

func testFileAsBytes(t testing.TB, name string) []byte {
	t.Helper()
	f := testFile(t, name)
	data, err := io.ReadAll(f)
	require.NoError(t, err)
	return data
}

func TestDecode(t *testing.T) {
	bag, err := pembag.Decode(testFileAsBytes(t, "two-pems.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if len(bag) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(bag))
	}
}

func TestFilter(t *testing.T) {
	bag, err := pembag.Decode(testFileAsBytes(t, "two-pems.pem"))
	if err != nil {
		t.Fatal(err)
	}
	certs := bag.Filter(func(b pem.Block) bool {
		return b.Type == "CERTIFICATE"
	})
	if len(certs) != 1 {
		t.Fatalf("expected 1 CERTIFICATE block, got %d", len(certs))
	}
	keys := bag.Filter(func(b pem.Block) bool {
		return b.Type == "PRIVATE KEY"
	})
	if len(keys) != 1 {
		t.Fatalf("expected 1 PRIVATE KEY block, got %d", len(keys))
	}
}

func TestEncode(t *testing.T) {
	bag, err := pembag.Decode(testFileAsBytes(t, "two-pems.pem"))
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

func TestTwo(t *testing.T) {
	bag, err := pembag.From(testFile(t, "two-pems.pem"))
	require.NoError(t, err)
	assert.Equal(t, bag.Len(), 2)
	assert.Len(t, bag.Types(), 2)
	assert.Contains(t, bag.Types(), "CERTIFICATE")
	assert.Contains(t, bag.Types(), "PRIVATE KEY")
	certs := bag.OfType("CERTIFICATE")
	assert.Equal(t, 1, certs.Len())
	cats := bag.OfType("CAT")
	assert.Equal(t, 0, cats.Len())
}

func TestFromNonPem(t *testing.T) {
	emptyBag, err := pembag.From(testFile(t, "fortune1.txt"))
	require.Error(t, err)
	assert.Equal(t, emptyBag.Len(), 0)
	p := pem.Block{
		Type:    "FOO",
		Headers: nil,
		Bytes:   []byte("hello"),
	}
	emptyBag.Add(p)
	assert.Equal(t, 1, emptyBag.Len())
}

func TestTwoPlusOne(t *testing.T) {
	bag, err := pembag.From(testFile(t, "two-pems.pem"))
	require.NoError(t, err)
	p := pem.Block{
		Type:    "FOO",
		Headers: nil,
		Bytes:   []byte("hello"),
	}
	bag.Add(p)
	assert.Equal(t, 3, bag.Len())
}

func TestKeepWriting(t *testing.T) {
	bag, err := pembag.From(testFile(t, "two-pems.pem"))
	require.NoError(t, err)
	assert.Equal(t, 2, bag.Len())
	fallingDawnPeer, err := pembag.From(testFile(t, "falling-dawn.peer.pem"))
	require.NoError(t, err)
	bag.Join(*fallingDawnPeer)
	assert.Equal(t, 3, bag.Len())

	f1 := testFileAsBytes(t, "falling-dawn.principal.pem")
	i, err := bag.Write(f1)
	assert.NotZero(t, i)
	require.NoError(t, err)
	assert.Equal(t, 4, bag.Len())

	f2 := testFile(t, "pub_with_extra.pem")
	_, err = io.Copy(bag, f2)
	require.NoError(t, err)
	assert.Equal(t, 5, bag.Len())
}

func TestFilterForFallingDaw(t *testing.T) {
	names := []string{
		"falling-dawn.peer.pem",
		"pub_with_extra.pem",
		"falling-dawn.principal.pem",
		"two-pems.pem",
	}
	b := new(pembag.Bag)
	for _, name := range names {
		f := testFile(t, name)
		c, err := pembag.From(f)
		require.NoError(t, err)
		b.Join(*c)
	}
	fallingDawn := b.Filter(func(b pem.Block) bool {
		h := b.Headers
		return h["nick"] == "falling-dawn"
	})
	assert.Equal(t, 2, fallingDawn.Len())
}
