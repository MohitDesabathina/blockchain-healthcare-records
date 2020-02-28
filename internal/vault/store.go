package vault

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"example.local/records/internal/policy"
	"os"
	"path/filepath"
)

// CreateStore is explicit first-use initialization. Any existing directory,
// including a partially initialized one, must be inspected separately.
func CreateStore(root string) (Store, error) {
	if err := os.Mkdir(root, 0700); err != nil {
		return Store{}, err
	}
	key := make([]byte, 32)
	rand.Read(key)
	if err := exclusive(filepath.Join(root, "local.key"), key); err != nil {
		return Store{}, err
	}
	v, err := New(key)
	if err != nil {
		return Store{}, err
	}
	return Store{root, v}, nil
}

type Store struct {
	root  string
	vault Vault
}

func OpenStore(root string) (Store, error) {
	key, err := os.ReadFile(filepath.Join(root, "local.key"))
	if err != nil {
		return Store{}, errors.New("local key unavailable")
	}
	v, err := New(key)
	if err != nil {
		return Store{}, err
	}
	return Store{root, v}, nil
}

func exclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// Put returns the digest to commit after the encrypted blob is durable.
// A failed ledger write can leave an unreferenced encrypted blob.
func (s Store) Put(r policy.Record, plain []byte) (string, error) {
	data, err := s.vault.Seal(r, plain)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	if err := exclusive(filepath.Join(s.root, id+".sealed"), data); err != nil {
		return "", errors.New("record storage failed")
	}
	return id, nil
}

func (s Store) Get(r policy.Record, id string) ([]byte, error) {
	bad := errors.New("record unavailable")
	if len(id) != 64 {
		return nil, bad
	}
	if _, err := hex.DecodeString(id); err != nil {
		return nil, bad
	}
	data, err := os.ReadFile(filepath.Join(s.root, id+".sealed"))
	if err != nil {
		return nil, bad
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != id {
		return nil, bad
	}
	return s.vault.Open(r, data)
}
