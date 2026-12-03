package chain

import (
	"testing"
	"time"
)

func TestGenesisAndMining(t *testing.T) {
	c, err := New(); if err != nil { t.Fatal(err) }
	if err := c.Validate(); err != nil { t.Fatal(err) }
	b, err := c.Add("native chain prototype block", time.Unix(1_800_000_000, 0)); if err != nil { t.Fatal(err) }
	if b.Height != 1 { t.Fatalf("height=%d", b.Height) }
	if err := c.Validate(); err != nil { t.Fatal(err) }
}

func TestRejectTampering(t *testing.T) {
	c, err := New(); if err != nil { t.Fatal(err) }
	_, err = c.Add("original", time.Unix(1_800_000_000, 0)); if err != nil { t.Fatal(err) }
	c.Blocks[1].Data = "tampered"
	if err := c.Validate(); err == nil { t.Fatal("expected tampered block to be rejected") }
}

func TestRejectWrongGenesis(t *testing.T) {
	c, err := New(); if err != nil { t.Fatal(err) }
	c.Blocks[0].Data = "forged"
	if err := c.Validate(); err == nil { t.Fatal("expected wrong genesis to be rejected") }
}
