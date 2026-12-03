package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	NetworkName = "COSMIRA"
	Ticker = "CMR"
	MaxSupplyCMR uint64 = 1_000_000_000
	Decimals uint8 = 6
	DifficultyBits uint8 = 12
	MaxPayloadBytes = 4096
)

type Block struct {
	Network string `json:"network"`
	Height uint64 `json:"height"`
	Timestamp int64 `json:"timestamp"`
	PreviousHash string `json:"previous_hash"`
	Data string `json:"data"`
	Nonce uint64 `json:"nonce"`
	Hash string `json:"hash"`
}

type Chain struct { Blocks []Block `json:"blocks"` }

func hashBlock(b Block) (string, error) {
	b.Hash = ""
	raw, err := json.Marshal(b)
	if err != nil { return "", err }
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func hasLeadingZeroBits(hash string, bits uint8) bool {
	raw, err := hex.DecodeString(hash)
	if err != nil { return false }
	full := int(bits / 8)
	rem := bits % 8
	for i := 0; i < full; i++ { if raw[i] != 0 { return false } }
	if rem > 0 && raw[full]>>(8-rem) != 0 { return false }
	return true
}

func mine(b Block) (Block, error) {
	for {
		h, err := hashBlock(b); if err != nil { return Block{}, err }
		if hasLeadingZeroBits(h, DifficultyBits) { b.Hash = h; return b, nil }
		if b.Nonce == ^uint64(0) { return Block{}, errors.New("nonce exhausted") }
		b.Nonce++
	}
}

func New() (*Chain, error) {
	g := Block{Network: NetworkName, Height: 0, Timestamp: 1_796_860_800, PreviousHash: strings.Repeat("0", 64), Data: "COSMIRA native-chain genesis; no premine or allocation configured"}
	genesis, err := mine(g); if err != nil { return nil, err }
	return &Chain{Blocks: []Block{genesis}}, nil
}

func (c *Chain) Tip() Block { return c.Blocks[len(c.Blocks)-1] }

func (c *Chain) Add(data string, now time.Time) (Block, error) {
	if len(c.Blocks) == 0 { return Block{}, errors.New("chain has no genesis") }
	if len(data) == 0 || len(data) > MaxPayloadBytes { return Block{}, fmt.Errorf("payload must be 1-%d bytes", MaxPayloadBytes) }
	tip := c.Tip()
	b := Block{Network: NetworkName, Height: tip.Height+1, Timestamp: now.UTC().Unix(), PreviousHash: tip.Hash, Data: data}
	if b.Timestamp <= tip.Timestamp { b.Timestamp = tip.Timestamp+1 }
	next, err := mine(b); if err != nil { return Block{}, err }
	c.Blocks = append(c.Blocks, next)
	return next, nil
}

func (c *Chain) Validate() error {
	if len(c.Blocks) == 0 { return errors.New("empty chain") }
	expected, err := New(); if err != nil { return err }
	if c.Blocks[0] != expected.Blocks[0] { return errors.New("genesis block mismatch") }
	for i := 1; i < len(c.Blocks); i++ {
		prev, b := c.Blocks[i-1], c.Blocks[i]
		if b.Network != NetworkName || b.Height != uint64(i) { return fmt.Errorf("invalid network or height at block %d", i) }
		if b.PreviousHash != prev.Hash { return fmt.Errorf("broken previous hash at block %d", i) }
		if b.Timestamp <= prev.Timestamp { return fmt.Errorf("non-increasing timestamp at block %d", i) }
		if len(b.Data) == 0 || len(b.Data) > MaxPayloadBytes { return fmt.Errorf("invalid payload at block %d", i) }
		h, err := hashBlock(b); if err != nil { return err }
		if h != b.Hash || !hasLeadingZeroBits(h, DifficultyBits) { return fmt.Errorf("invalid proof of work at block %d", i) }
	}
	return nil
}
