package vault

import (
	"bytes"
	"crypto/rand"
	"example.local/records/internal/policy"
	"testing"
)

func TestBinding(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)
	if _, err := New(nil); err == nil {
		t.Fatal("missing key")
	}
	v, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	r := policy.Record{Patient: "patient-a", ID: "obs-1"}
	p := []byte(`{"resourceType":"Observation","id":"obs-1"}`)
	a, err := v.Seal(r, p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := v.Seal(r, p)
	if err != nil || bytes.Equal(a, b) || bytes.Contains(a, p) {
		t.Fatal("seal")
	}
	reopened, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := reopened.Open(r, a); err != nil || !bytes.Equal(p, got) {
		t.Fatal("reopen")
	}
	for _, other := range []policy.Record{{Patient: "patient-b", ID: r.ID}, {Patient: r.Patient, ID: "obs-2"}} {
		if _, err := v.Open(other, a); err == nil {
			t.Fatal("wrong binding")
		}
	}
	a[len(a)-1] ^= 1
	for _, bad := range [][]byte{a, b[:8], nil} {
		if _, err := v.Open(r, bad); err == nil {
			t.Fatal("invalid data")
		}
	}
}
