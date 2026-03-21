package pembag

import (
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

// Bag holds a collection of PEM blocks.
type Bag struct {
	blocks []*pem.Block
}

// New returns a new empty Bag.
func New() *Bag {
	return &Bag{
		blocks: make([]*pem.Block, 0),
	}
}

// Add appends a Block to the Bag.
func (b *Bag) Add(block *pem.Block) {
	b.blocks = append(b.blocks, block)
}

// All returns all blocks in the Bag.
func (b *Bag) All() []*pem.Block {
	return b.blocks
}

// Len returns the number of blocks in the Bag.
func (b *Bag) Len() int {
	return len(b.blocks)
}

// Get returns a new Bag containing only blocks whose type matches the given string.
func (b *Bag) Get(blockType string) *Bag {
	result := New()
	for _, block := range b.blocks {
		if block.Type == blockType {
			result.Add(block)
		}
	}
	return result
}

var ErrPemBag = errors.New("pembag")

// Decode parses all PEM blocks from data and returns a Bag.
func Decode(data []byte) (*Bag, error) {
	bag := New()
	_, err := bag.Write(data)
	if err != nil {
		return nil, err
	}
	if bag.Len() == 0 {
		return nil, fmt.Errorf("%w: no PEM blocks found", ErrPemBag)
	}
	return bag, nil
}

// Encode serializes all blocks in the Bag to PEM-encoded bytes.
func (b *Bag) Encode() ([]byte, error) {
	var out []byte
	for _, block := range b.blocks {
		encoded := pem.EncodeToMemory(block)
		if encoded == nil {
			return nil, errors.New("pembag: failed to encode block")
		}
		out = append(out, encoded...)
	}
	return out, nil
}

// ReadFile reads a PEM file from disk and returns a Bag.
func ReadFile(path string) (*Bag, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(data)
}

// WriteFile encodes the Bag and writes it to the given path.
func (b *Bag) WriteFile(path string) error {
	data, err := b.Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (b *Bag) Write(data []byte) (int, error) {
	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		b.Add(block)
	}
	return len(data) - len(rest), nil
}

func (b *Bag) Read(data []byte) (int, error) {
	everything, err := b.Encode()
	if err != nil {
		return 0, err
	}
	i := copy(data, everything)
	return i, nil
}

// WriteTo writes PEM-encoded blocks to w.
//func (b *Bag) WriteTo(w io.Writer) (int64, error) {
//	data, err := b.Encode()
//	if err != nil {
//		return 0, err
//	}
//	n, err := w.Write(data)
//	return int64(n), err
//}
