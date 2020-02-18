package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"example.local/records/internal/policy"
)

type Vault struct{ box cipher.AEAD }

func New(key []byte) (Vault, error) {
	if len(key) != 32 {
		return Vault{}, errors.New("expected 32 byte key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return Vault{}, err
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	return Vault{box}, err
}
func binding(r policy.Record) []byte {
	data, _ := json.Marshal([3]string{"synthetic-observation-v1", r.Patient, r.ID})
	return data
}
func (v Vault) Seal(r policy.Record, data []byte) ([]byte, error) {
	if !r.Valid() || len(data) == 0 {
		return nil, errors.New("invalid resource")
	}
	return v.box.Seal(nil, nil, data, binding(r)), nil
}
func (v Vault) Open(r policy.Record, data []byte) ([]byte, error) {
	if !r.Valid() {
		return nil, errors.New("invalid resource")
	}
	return v.box.Open(nil, nil, data, binding(r))
}
