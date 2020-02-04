package policy

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type Command struct {
	Token, Op, ID, Doctor, Reason string
	Until                         int64
}
type Metadata struct {
	Record
	Digest string
}
type Receipt struct {
	Event
	Token, Doctor string
	Until         int64
}
type State interface {
	Get(string) ([]byte, error)
	Put(string, []byte) error
}

var ErrInvalid = errors.New("invalid command")
var ErrReplay = errors.New("already processed")
var token = regexp.MustCompile("^[a-zA-Z0-9-]{8,64}$")

func Actor(a string) bool { return clinician(a) || a == "patient-a" || a == "patient-b" }
func Apply(s State, m Metadata, actor string, c Command, now int64) (Receipt, error) {
	var out Receipt
	if !Actor(actor) || !m.Valid() || m.ID != c.ID || !token.MatchString(c.Token) || now <= 0 {
		return out, ErrInvalid
	}
	key := "receipt/" + actor + "/" + c.Token
	prev, err := s.Get(key)
	if err != nil {
		return out, err
	}
	if len(prev) > 0 {
		return out, ErrReplay
	}
	out.Token = c.Token
	out.Event = Event{Record: m.Record, Request: Request{Actor: actor, Now: now}}
	prefix := "grant/" + m.ID + "/"
	switch c.Op {
	case "grant", "revoke":
		if c.Reason != "" || (c.Op == "revoke") != (c.Until == 0) {
			return out, ErrInvalid
		}
		g, err := Consent(m.Record, actor, c.Doctor, now, c.Until)
		if err != nil {
			return out, ErrInvalid
		}
		out.Decision = c.Op
		out.Doctor = c.Doctor
		out.Until = c.Until
		data, _ := json.Marshal(g)
		if err = s.Put(prefix+c.Doctor, data); err != nil {
			return out, err
		}
	case "read":
		if c.Doctor != "" || c.Until != 0 || (c.Reason != "" && c.Reason != "urgent-transfer") {
			return out, ErrInvalid
		}
		raw, err := s.Get(prefix + actor)
		if err != nil {
			return out, err
		}
		var g Grant
		if len(raw) > 0 {
			if err = json.Unmarshal(raw, &g); err != nil {
				return out, err
			}
		}
		out.Event = Decide(m.Record, g, Request{Actor: actor, Reason: c.Reason, Now: now})
	default:
		return out, ErrInvalid
	}
	data, _ := json.Marshal(out)
	return out, s.Put(key, data)
}
func Parse(raw string) (Command, error) {
	var c Command
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if !json.Valid([]byte(raw)) || dec.Decode(&c) != nil {
		return c, ErrInvalid
	}
	return c, nil
}
