// Package policy makes deterministic decisions for synthetic records.
package policy

import (
	"errors"
	"regexp"
)

var resourceID = regexp.MustCompile("^[A-Za-z0-9.-]{1,64}$")

type Record struct{ Patient, ID string }
type Grant struct {
	Record
	Clinician string
	Until     int64
}
type Request struct {
	Actor, Reason string
	Now           int64
}
type Event struct {
	Record
	Request
	Decision string
}

func (r Record) Valid() bool {
	return (r.Patient == "patient-a" || r.Patient == "patient-b") && resourceID.MatchString(r.ID)
}
func clinician(id string) bool { return id == "doctor-a" || id == "doctor-b" }

func Consent(r Record, actor, doctor string, now, until int64) (Grant, error) {
	if !r.Valid() || actor != r.Patient || !clinician(doctor) || now <= 0 || (until != 0 && until <= now) {
		return Grant{}, errors.New("invalid consent")
	}
	return Grant{r, doctor, until}, nil
}

// Decide returns a decision to persist before releasing data. Callers supply the
// stored owner, authenticated actor, trusted time and current grant.
func Decide(r Record, g Grant, q Request) Event {
	e := Event{r, q, "deny"}
	if !r.Valid() || q.Now <= 0 {
		return e
	}
	if q.Reason != "" {
		if clinician(q.Actor) && q.Reason == "urgent-transfer" {
			e.Decision = "emergency"
		}
		return e
	}
	if q.Actor == r.Patient {
		e.Decision = "owner"
	} else if clinician(q.Actor) && g.Record == r && g.Clinician == q.Actor && g.Until > q.Now {
		e.Decision = "consent"
	}
	return e
}

func Release(e Event, commit func(Event) error, open func() ([]byte, error)) ([]byte, error) {
	if err := commit(e); err != nil {
		return nil, err
	}
	switch e.Decision {
	case "consent", "owner", "emergency":
		return open()
	}
	return nil, errors.New("access denied")
}
