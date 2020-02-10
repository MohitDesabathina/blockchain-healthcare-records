package policy

import (
	"errors"
	"testing"
)

func TestIDs(t *testing.T) {
	for _, id := range []string{"", "obs/1", "obs 1", "obs\xff", "obs\n"} {
		if (Record{"patient-a", id}).Valid() {
			t.Fatal("invalid id")
		}
	}
}

func TestScope(t *testing.T) {
	r := Record{"patient-a", "obs-1"}
	g, err := Consent(r, r.Patient, "doctor-a", 10, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		r     Record
		actor string
		now   int64
		want  string
	}{
		{r, "doctor-a", 19, "consent"}, {r, "doctor-a", 20, "deny"}, {r, "doctor-b", 19, "deny"},
		{r, "patient-a", 22, "owner"}, {r, "patient-b", 19, "deny"}, {r, "unknown", 19, "deny"},
		{Record{"patient-b", "obs-1"}, "doctor-a", 19, "deny"}, {Record{"patient-a", "obs-2"}, "doctor-a", 19, "deny"},
	} {
		if got := Decide(c.r, g, Request{Actor: c.actor, Now: c.now}); got.Decision != c.want {
			t.Fatalf("%+v", got)
		}
	}
	revoked, err := Consent(r, r.Patient, "doctor-a", 15, 0)
	if err != nil || Decide(r, revoked, Request{Actor: "doctor-a", Now: 16}).Decision != "deny" {
		t.Fatal("revoke")
	}
	for _, actor := range []string{"patient-b", "doctor-a", ""} {
		if _, err := Consent(r, actor, "doctor-a", 10, 20); err == nil {
			t.Fatal("wrong owner")
		}
	}
	if _, err := Consent(r, r.Patient, "doctor-a", 10, 10); err == nil {
		t.Fatal("past expiry")
	}
}
func TestEmergency(t *testing.T) {
	r := Record{"patient-a", "obs-1"}
	audit := []Event{}
	save := func(e Event) error { audit = append(audit, e); return nil }
	opened := 0
	open := func() ([]byte, error) {
		if len(audit) == 0 {
			t.Fatal("opened before audit")
		}
		opened++
		return []byte("ok"), nil
	}
	q := Request{"doctor-b", "urgent-transfer", 15}
	e := Decide(r, Grant{}, q)
	if data, err := Release(e, func(Event) error { return errors.New("storage") }, open); err == nil || data != nil || opened != 0 {
		t.Fatal("failed audit")
	}
	if data, err := Release(e, save, open); err != nil || string(data) != "ok" || audit[0].Decision != "emergency" {
		t.Fatal("emergency")
	}
	for _, q := range []Request{{"doctor-b", "", 16}, {"patient-b", "urgent-transfer", 16}, {"doctor-b", "arbitrary", 16}} {
		if _, err := Release(Decide(r, Grant{}, q), save, open); err == nil {
			t.Fatal("unexpected read")
		}
	}
	if len(audit) != 4 || opened != 1 {
		t.Fatal("audit count")
	}
}
