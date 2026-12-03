package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
)

const (
	Decimals uint8 = 6
	MaxSupplyCMR uint64 = 1_000_000_000
	UnitsPerCMR uint64 = 1_000_000
	MaxSupplyUnits uint64 = MaxSupplyCMR * UnitsPerCMR
)

type Transaction struct {
	PublicKey string `json:"public_key"`
	Nonce uint64 `json:"nonce"`
	To string `json:"to"`
	Amount uint64 `json:"amount_units"`
	Fee uint64 `json:"fee_units"`
	Signature string `json:"signature"`
}

type State struct {
	Balances map[string]uint64 `json:"balances"`
	Nonces map[string]uint64 `json:"nonces"`
	TotalSupply uint64 `json:"total_supply_units"`
}

func Address(publicKey []byte) string {
	h := sha256.Sum256(publicKey)
	return hex.EncodeToString(h[:20])
}

func NewState(genesisAllocations map[string]uint64) (*State, error) {
	s := &State{Balances: map[string]uint64{}, Nonces: map[string]uint64{}}
	keys := make([]string, 0, len(genesisAllocations))
	for address := range genesisAllocations { keys = append(keys, address) }
	sort.Strings(keys)
	for _, address := range keys {
		amount := genesisAllocations[address]
		if len(address) != 40 { return nil, fmt.Errorf("invalid genesis address %q", address) }
		if _, err := hex.DecodeString(address); err != nil { return nil, fmt.Errorf("invalid genesis address %q", address) }
		if amount > MaxSupplyUnits-s.TotalSupply { return nil, errors.New("genesis allocations exceed maximum supply") }
		s.Balances[address] = amount
		s.TotalSupply += amount
	}
	return s, s.Validate()
}

func signingBytes(tx Transaction) ([]byte, error) {
	pk, err := hex.DecodeString(tx.PublicKey); if err != nil || len(pk) != ed25519.PublicKeySize { return nil, errors.New("invalid public key") }
	to, err := hex.DecodeString(tx.To); if err != nil || len(to) != 20 { return nil, errors.New("invalid recipient address") }
	if tx.Amount == 0 { return nil, errors.New("amount must be greater than zero") }
	buf := make([]byte, 0, 16+len(pk)+len(to)+24)
	buf = append(buf, []byte("COSMIRA-CMR-TX-V1")...)
	buf = append(buf, pk...)
	buf = append(buf, to...)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], tx.Nonce); buf = append(buf, n[:]...)
	binary.BigEndian.PutUint64(n[:], tx.Amount); buf = append(buf, n[:]...)
	binary.BigEndian.PutUint64(n[:], tx.Fee); buf = append(buf, n[:]...)
	return buf, nil
}

func Sign(tx *Transaction, privateKey ed25519.PrivateKey) error {
	if len(privateKey) != ed25519.PrivateKeySize { return errors.New("invalid private key") }
	tx.PublicKey = hex.EncodeToString(privateKey.Public().(ed25519.PublicKey))
	msg, err := signingBytes(*tx); if err != nil { return err }
	tx.Signature = hex.EncodeToString(ed25519.Sign(privateKey, msg))
	return nil
}

func (s *State) Apply(tx Transaction) error {
	if s.Balances == nil || s.Nonces == nil { return errors.New("uninitialized ledger state") }
	msg, err := signingBytes(tx); if err != nil { return err }
	pk, _ := hex.DecodeString(tx.PublicKey)
	sig, err := hex.DecodeString(tx.Signature); if err != nil || len(sig) != ed25519.SignatureSize { return errors.New("invalid signature encoding") }
	if !ed25519.Verify(ed25519.PublicKey(pk), msg, sig) { return errors.New("signature verification failed") }
	from := Address(pk)
	if tx.Nonce != s.Nonces[from] { return errors.New("incorrect transaction nonce") }
	if tx.Amount > math.MaxUint64-tx.Fee { return errors.New("amount plus fee overflow") }
	cost := tx.Amount + tx.Fee
	if s.Balances[from] < cost { return errors.New("insufficient balance") }
	if s.TotalSupply < tx.Fee { return errors.New("fee exceeds recorded supply") }
	toBalance := s.Balances[tx.To]
	if from != tx.To && tx.Amount > math.MaxUint64-toBalance { return errors.New("recipient balance overflow") }
	if s.Nonces[from] == math.MaxUint64 { return errors.New("nonce exhausted") }

	// All checks complete: mutate atomically. Fees are burned in this prototype.
	if from == tx.To {
		s.Balances[from] -= tx.Fee
	} else {
		s.Balances[from] -= cost
		s.Balances[tx.To] += tx.Amount
	}
	s.TotalSupply -= tx.Fee
	s.Nonces[from]++
	return s.Validate()
}

func (s *State) Validate() error {
	if s == nil || s.Balances == nil || s.Nonces == nil { return errors.New("invalid ledger state") }
	var sum uint64
	for address, balance := range s.Balances {
		if len(address) != 40 { return errors.New("invalid account address") }
		if _, err := hex.DecodeString(address); err != nil { return errors.New("invalid account address") }
		if balance > MaxSupplyUnits-sum { return errors.New("account balances exceed maximum supply") }
		sum += balance
	}
	if sum != s.TotalSupply { return fmt.Errorf("supply mismatch: balances=%d total=%d", sum, s.TotalSupply) }
	if s.TotalSupply > MaxSupplyUnits { return errors.New("maximum CMR supply exceeded") }
	for address := range s.Nonces {
		if len(address) != 40 { return errors.New("invalid nonce address") }
		if _, err := hex.DecodeString(address); err != nil { return errors.New("invalid nonce address") }
	}
	return nil
}
