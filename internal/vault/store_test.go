package vault

import (
	"bytes"
	"example.local/records/internal/policy"
	"os"
	"path/filepath"
	"testing"
)

func TestDisk(t *testing.T) {
	if err := os.MkdirAll("../../.runtime", 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("../../.runtime", "vault-")
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "store")
	s, err := CreateStore(root)
	if err != nil {
		t.Fatal(err)
	}
	r := policy.Record{Patient: "patient-b", ID: "obs-2"}
	p := []byte("synthetic observation here")
	id, err := s.Put(r, p)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, id+".sealed")
	raw, err := os.ReadFile(path)
	if err != nil || bytes.Contains(raw, p) {
		t.Fatal("disk data")
	}
	if _, err := CreateStore(root); err == nil {
		t.Fatal("reinitialization")
	}
	reopened, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := reopened.Get(r, id); err != nil || !bytes.Equal(data, p) {
		t.Fatal("durable read")
	}
	if _, err := reopened.Get(r, "../local.key"); err == nil {
		t.Fatal("invalid locator")
	}
	other := filepath.Join(dir, "missing")
	if err := os.Mkdir(other, 0700); err != nil {
		t.Fatal(err)
	}
	if err := exclusive(filepath.Join(other, id+".sealed"), raw); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(other); err == nil {
		t.Fatal("key loss")
	}
	if _, err := os.Stat(filepath.Join(other, "local.key")); !os.IsNotExist(err) {
		t.Fatal("generated replacement key")
	}
	if err := exclusive(filepath.Join(other, "local.key"), []byte("short")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(other); err == nil {
		t.Fatal("truncated key")
	}
	if err := exclusive(filepath.Join(root, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.sealed"), raw[:10]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(r, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err == nil {
		t.Fatal("truncated blob")
	}
}
