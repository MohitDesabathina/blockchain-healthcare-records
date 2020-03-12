package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"example.local/records/internal/policy"
	"example.local/records/internal/vault"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Ledger struct {
	mu           sync.Mutex
	db           *bolt.DB
	store        vault.Store
	beforeCommit func() error
}

var main = []byte("records-v1")
var bad = errors.New("unavailable ledger")

type state struct{ b *bolt.Bucket }

func (s state) Get(k string) ([]byte, error) { return s.b.Get([]byte(k)), nil }
func (s state) Put(k string, v []byte) error { return s.b.Put([]byte(k), v) }
func Open(root string, count int) (*Ledger, error) {
	if count < 1 || count > 10000 {
		return nil, bad
	}
	err := os.Mkdir(root, 0700)
	fresh := err == nil
	if !fresh && !os.IsExist(err) {
		return nil, err
	}
	path := filepath.Join(root, "records.db")
	dir := filepath.Join(root, "vault")
	var store vault.Store
	if fresh {
		store, err = vault.CreateStore(dir)
	} else {
		fi, e := os.Stat(path)
		if e != nil || fi.Size() < 4096 {
			return nil, bad
		}
		store, err = vault.OpenStore(dir)
	}
	if err != nil {
		return nil, err
	}
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 250 * time.Millisecond})
	if err != nil {
		return nil, err
	}
	if fresh {
		err = db.Update(func(tx *bolt.Tx) error {
			b, e := tx.CreateBucket(main)
			if e != nil {
				return e
			}
			for i := 0; i < count; i++ {
				r := policy.Record{Patient: []string{"patient-a", "patient-b"}[i%2], ID: fmt.Sprintf("obs-%04d", i+1)}
				doc, _ := json.Marshal(map[string]any{"resourceType": "Observation", "id": r.ID, "status": "final", "subject": map[string]string{"reference": "Patient/" + r.Patient}, "code": map[string]string{"text": "Synthetic activity count"}, "valueInteger": 1000 + i*17})
				digest, e := store.Put(r, doc)
				if e != nil {
					return e
				}
				meta, _ := json.Marshal(policy.Metadata{Record: r, Digest: digest})
				if e = b.Put([]byte("meta/"+r.ID), meta); e != nil {
					return e
				}
			}
			return b.Put([]byte("size"), []byte(fmt.Sprint(count)))
		})
	}
	if err == nil {
		err = db.View(func(tx *bolt.Tx) error {
			b := tx.Bucket(main)
			if b == nil || string(b.Get([]byte("size"))) != fmt.Sprint(count) {
				return bad
			}
			var m policy.Metadata
			if json.Unmarshal(b.Get([]byte("meta/obs-0001")), &m) != nil {
				return bad
			}
			_, e := store.Get(m.Record, m.Digest)
			return e
		})
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Ledger{db: db, store: store}, nil
}
func (l *Ledger) Close() error { return l.db.Close() }
func (l *Ledger) Do(actor string, c policy.Command) (policy.Receipt, json.RawMessage, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var m policy.Metadata
	var r policy.Receipt
	err := l.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(main)
		raw := b.Get([]byte("meta/" + c.ID))
		if raw == nil {
			return policy.ErrInvalid
		}
		if json.Unmarshal(raw, &m) != nil {
			return bad
		}
		var e error
		r, e = policy.Apply(state{b}, m, actor, c, time.Now().Unix())
		if e != nil {
			return e
		}
		n, e := b.NextSequence()
		if e != nil {
			return e
		}
		data, _ := json.Marshal(r)
		if e = b.Put([]byte(fmt.Sprintf("audit/%s/%020d", m.Patient, n)), data); e != nil {
			return e
		}
		if l.beforeCommit != nil {
			return l.beforeCommit()
		}
		return nil
	})
	if err != nil {
		return policy.Receipt{}, nil, err
	}
	if c.Op != "read" || r.Decision == "deny" {
		return r, nil, nil
	}
	data, err := l.store.Get(m.Record, m.Digest)
	return r, data, err
}
func (l *Ledger) History(actor string) ([]policy.Receipt, error) {
	view, err := l.review(actor, "")
	return view.History, err
}

type Permission struct {
	Clinician string
	Status    string
	Until     int64
}
type Review struct {
	AsOf        int64
	History     []policy.Receipt
	Permissions []Permission
}

// Review reads permissions independently of the bounded audit window.
func (l *Ledger) Review(actor string) (Review, error) {
	id := "obs-0001"
	if actor == "patient-b" {
		id = "obs-0002"
	}
	return l.review(actor, id)
}

func (l *Ledger) review(actor, id string) (Review, error) {
	if actor != "patient-a" && actor != "patient-b" {
		return Review{}, policy.ErrInvalid
	}
	var view Review
	err := l.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(main)
		view.AsOf = time.Now().Unix()
		if id != "" {
			var m policy.Metadata
			if json.Unmarshal(b.Get([]byte("meta/"+id)), &m) != nil || m.Patient != actor || m.ID != id {
				return bad
			}
			for _, doctor := range []string{"doctor-a", "doctor-b"} {
				p := Permission{Clinician: doctor, Status: "Not granted"}
				if raw := b.Get([]byte("grant/" + id + "/" + doctor)); raw != nil {
					var g policy.Grant
					if json.Unmarshal(raw, &g) != nil || g.Record != m.Record || g.Clinician != doctor || g.Until < 0 {
						return bad
					}
					p.Until = g.Until
					switch {
					case g.Until == 0:
						p.Status = "Revoked"
					case g.Until <= view.AsOf:
						p.Status = "Expired"
					default:
						p.Status = "Active"
					}
				}
				view.Permissions = append(view.Permissions, p)
			}
		}
		result := make([]policy.Receipt, 0, min(uint64(100), b.Sequence()))
		c := b.Cursor()
		prefix := []byte("audit/" + actor + "/")
		c.Seek([]byte("audit/" + actor + "/~"))
		for k, v := c.Prev(); bytes.HasPrefix(k, prefix) && len(result) < 100; k, v = c.Prev() {
			var row policy.Receipt
			if json.Unmarshal(v, &row) != nil || row.Patient != actor {
				return bad
			}
			result = append(result, row)
		}
		view.History = result
		return nil
	})
	if err != nil {
		return Review{}, err
	}
	return view, nil
}
