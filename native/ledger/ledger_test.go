package ledger

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func keys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader); if err != nil { t.Fatal(err) }
	return pub, priv
}

func TestSignedTransferAndSupplyCap(t *testing.T) {
	pubA, privA := keys(t); pubB, _ := keys(t)
	a, b := Address(pubA), Address(pubB)
	s, err := NewState(map[string]uint64{a: 10_000, b: 0}); if err != nil { t.Fatal(err) }
	tx := Transaction{Nonce: 0, To: b, Amount: 2_500, Fee: 100}
	if err := Sign(&tx, privA); err != nil { t.Fatal(err) }
	if err := s.Apply(tx); err != nil { t.Fatal(err) }
	if s.Balances[a] != 7_400 || s.Balances[b] != 2_500 || s.TotalSupply != 9_900 || s.Nonces[a] != 1 {
		t.Fatalf("unexpected state: %+v", s)
	}
	if err := s.Validate(); err != nil { t.Fatal(err) }
}

func TestRejectReplayAndTampering(t *testing.T) {
	pubA, privA := keys(t); pubB, _ := keys(t)
	a, b := Address(pubA), Address(pubB)
	s, _ := NewState(map[string]uint64{a: 1_000})
	tx := Transaction{Nonce: 0, To: b, Amount: 100}
	if err := Sign(&tx, privA); err != nil { t.Fatal(err) }
	if err := s.Apply(tx); err != nil { t.Fatal(err) }
	if err := s.Apply(tx); err == nil { t.Fatal("replay should fail") }
	tx.Nonce = 1
	tx.Amount = 900
	if err := s.Apply(tx); err == nil { t.Fatal("tampered unsigned transaction should fail") }
}

func TestRejectInsufficientFundsAndForgedAddress(t *testing.T) {
	pubA, privA := keys(t); pubB, _ := keys(t)
	a := Address(pubA)
	s, _ := NewState(map[string]uint64{a: 10})
	tx := Transaction{Nonce: 0, To: Address(pubB), Amount: 11}
	_ = Sign(&tx, privA)
	if err := s.Apply(tx); err == nil { t.Fatal("insufficient funds should fail") }
	tx.To = "0000000000000000000000000000000000000000"
	if err := s.Apply(tx); err == nil { t.Fatal("modified recipient should fail") }
}

func TestRejectGenesisOverSupply(t *testing.T) {
	_, priv := keys(t)
	address := Address(priv.Public().(ed25519.PublicKey))
	if _, err := NewState(map[string]uint64{address: MaxSupplyUnits+1}); err == nil {
		t.Fatal("allocation over cap should fail")
	}
}
