package ledger

import (
	"errors"
	"example.local/records/internal/policy"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func location(t *testing.T) string {
	t.Helper()
	if e := os.MkdirAll("../../.runtime", 0700); e != nil {
		t.Fatal(e)
	}
	d, e := os.MkdirTemp("../../.runtime", "ledger-")
	if e != nil {
		t.Fatal(e)
	}
	p, e := filepath.Abs(filepath.Join(d, "state"))
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func start(t *testing.T, p string) *Ledger {
	t.Helper()
	l, e := Open(p, 2)
	if e != nil {
		t.Fatal(e)
	}
	return l
}
func read(id string) policy.Command { return policy.Command{Token: id, Op: "read", ID: "obs-0001"} }
func TestReviewBeyondHistoryWindow(t *testing.T) {
	p := location(t)
	l := start(t, p)
	defer func() { l.Close() }()
	grant := policy.Command{Token: "review-grant", Op: "grant", ID: "obs-0001", Doctor: "doctor-a", Until: time.Now().Unix() + 600}
	if _, _, e := l.Do("patient-a", grant); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 101; i++ {
		if _, _, e := l.Do("doctor-b", read(fmt.Sprintf("blocked-%04d", i))); e != nil {
			t.Fatal(e)
		}
	}
	l.Close()
	l = start(t, p)
	v, e := l.Review("patient-a")
	if e != nil || len(v.History) != 100 || v.Permissions[0].Status != "Active" || v.Permissions[1].Status != "Not granted" {
		t.Fatal("invalid consent after reopening", e)
	}
	grant.Op, grant.Until, grant.Token = "revoke", 0, "review-revoke"
	if _, _, e = l.Do("patient-a", grant); e != nil {
		t.Fatal(e)
	}
	v, e = l.Review("patient-a")
	if e != nil || v.Permissions[0].Status != "Revoked" {
		t.Fatal("stale consent", e)
	}
}

func TestAtomic(t *testing.T) {
	p := location(t)
	l := start(t, p)
	c := read("request-01")
	c.Reason = "urgent-transfer"
	l.beforeCommit = func() error { return errors.New("disk full") }
	if _, d, e := l.Do("doctor-a", c); e == nil || d != nil {
		t.Fatal("disclosure")
	}
	if h, e := l.History("patient-a"); e != nil || len(h) != 0 {
		t.Fatal("rollback")
	}
	l.beforeCommit = nil
	if r, d, e := l.Do("doctor-a", c); e != nil || len(d) == 0 || r.Decision != "emergency" {
		t.Fatal(e)
	}
	l.Close()
	l = start(t, p)
	defer l.Close()
	if _, d, e := l.Do("doctor-a", c); !errors.Is(e, policy.ErrReplay) || d != nil {
		t.Fatal("replay")
	}
	if r, d, e := l.Do("doctor-a", read("request-02")); e != nil || d != nil || r.Decision != "deny" {
		t.Fatal("persistent emergency")
	}
	if h, e := l.History("patient-a"); e != nil || len(h) != 2 || h[1].Reason != "urgent-transfer" {
		t.Fatal(h, e)
	}
	if h, e := l.History("patient-b"); e != nil || len(h) != 0 {
		t.Fatal("scope")
	}
	if _, e := l.History("doctor-a"); e == nil {
		t.Fatal("scope")
	}
}
func TestOrder(t *testing.T) {
	l := start(t, location(t))
	defer l.Close()
	cmd := policy.Command{Op: "grant", ID: "obs-0001", Doctor: "doctor-a", Until: time.Now().Unix() + 600, Token: "grant-01"}
	if _, _, e := l.Do("patient-b", cmd); e == nil {
		t.Fatal("owner")
	}
	if _, _, e := l.Do("patient-a", cmd); e != nil {
		t.Fatal(e)
	}
	cmd.Op = "revoke"
	cmd.Until = 0
	cmd.Token = "revoke-1"
	var wg sync.WaitGroup
	for i := 0; i < 21; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i == 10 {
				if _, _, e := l.Do("patient-a", cmd); e != nil {
					t.Error(e)
				}
				return
			}
			r, d, e := l.Do("doctor-a", read(fmt.Sprintf("attempt-%d", i)))
			if e != nil || (r.Decision == "consent") != (len(d) > 0) {
				t.Error("disclosure")
			}
		}()
	}
	wg.Wait()
	h, e := l.History("patient-a")
	if e != nil || len(h) != 22 {
		t.Fatal("history", len(h), e)
	}
	expected := "consent"
	for i := len(h) - 2; i >= 0; i-- {
		if h[i].Decision == "revoke" {
			expected = "deny"
		} else if h[i].Decision != expected {
			t.Fatal("nonserial decision")
		}
	}
}
func TestCrash(t *testing.T) {
	if p := os.Getenv("SYNTH_CRASH_STORE"); p != "" {
		l, e := Open(p, 2)
		if e != nil {
			os.Exit(31)
		}
		l.beforeCommit = func() error { os.Exit(32); return nil }
		l.Do("patient-a", read("pending-1"))
		os.Exit(33)
	}
	p := location(t)
	l := start(t, p)
	child := func(want int) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCrash$")
		cmd.Env = append(os.Environ(), "SYNTH_CRASH_STORE="+p)
		e := cmd.Run()
		if e == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatal(e)
		}
	}
	child(31)
	l.Close()
	child(32)
	l = start(t, p)
	defer l.Close()
	if h, e := l.History("patient-a"); e != nil || len(h) != 0 {
		t.Fatal("partial state")
	}
	if _, d, e := l.Do("patient-a", read("pending-1")); e != nil || len(d) == 0 {
		t.Fatal("retry")
	}
}
func TestCorrupt(t *testing.T) {
	p := location(t)
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(p, "records.db")
	if e := os.WriteFile(f, []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(p, 2); e == nil {
		t.Fatal("corrupt")
	}
	if b, e := os.ReadFile(f); e != nil || string(b) != "bad" {
		t.Fatal("modified")
	}
}
