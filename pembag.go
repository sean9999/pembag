package pembag

import (
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

// Bag holds a bunch of PEM blocks.
type Bag []pem.Block

var ErrPemBag = errors.New("pembag")

// Filter returns a new Bag that is a subset of the original bag whose members satisfy the passed-in function
func (b Bag) Filter(fn func(pem.Block) bool) Bag {
	c := make(Bag, 0, len(b))
	for _, block := range b {
		if fn(block) {
			c = append(c, block)
		}
	}
	return c
}

// OfType returns a new subset Bag whose members are of type thisType
func (b Bag) OfType(thisType string) Bag {
	return b.Filter(func(block pem.Block) bool {
		return block.Type == thisType
	})
}

// Decode parses all PEM blocks from data and returns a Bag.
func Decode(data []byte) (Bag, error) {
	bag := make(Bag, 0, 1)
	_, err := bag.Write(data)
	if err != nil {
		return nil, err
	}
	if len(bag) == 0 {
		return nil, fmt.Errorf("%w: no PEM blocks found", ErrPemBag)
	}
	return bag, nil
}

// Encode serializes all blocks in the Bag to PEM-encoded bytes.
func (b Bag) Encode() ([]byte, error) {
	var out []byte
	for _, block := range b {
		encoded := pem.EncodeToMemory(&block)
		if encoded == nil {
			return nil, errors.New("pembag: failed to encode block")
		}
		out = append(out, encoded...)
	}
	return out, nil
}

// ReadFile reads a PEM file from disk and returns a Bag.
func ReadFile(path string) (Bag, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(data)
}

// WriteFile encodes the Bag and writes it to the given path.
func (b Bag) WriteFile(path string) error {
	data, err := b.Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (b *Bag) Write(data []byte) (int, error) {
	if b == nil {
		return 0, fmt.Errorf("%w: nil pointer", ErrPemBag)
	}
	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		*b = append(*b, *block)
	}
	return len(data), nil
}

func From(r io.Reader) (*Bag, error) {
	b := make(Bag, 0)
	_, err := io.Copy(&b, r)
	if err != nil {
		return &b, fmt.Errorf("%w: %w", ErrPemBag, err)
	}

	if b.Len() == 0 {
		return &b, errors.New("no pem data")
	}
	return &b, nil
}

func (b Bag) Read(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, io.EOF
	}
	everything, err := b.Encode()
	if err != nil {
		return 0, err
	}
	i := copy(data, everything)
	return i, io.EOF
}

func (b Bag) Len() int {
	return len(b)
}

func (b Bag) Types() []string {
	m := make(map[string]struct{})
	for _, item := range b {
		m[item.Type] = struct{}{}
	}
	return slices.Collect(maps.Keys(m))
}

func (b *Bag) Add(p pem.Block) {
	*b = append(*b, p)
}

func (b *Bag) Join(c Bag) {
	for _, thisPem := range c {
		b.Add(thisPem)
	}
}
