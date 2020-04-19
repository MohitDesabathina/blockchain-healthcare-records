package main

import (
	"encoding/json"
	"errors"
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"google.golang.org/protobuf/types/known/timestamppb"
	"strings"
	"testing"
)

type stub struct {
	shim.ChaincodeStubInterface
	fn, request    string
	public, secret map[string][]byte
}

func (s *stub) GetFunctionAndParameters() (string, []string) { return s.fn, nil }
func (s *stub) GetTransient() (map[string][]byte, error) {
	return map[string][]byte{"request": []byte(s.request)}, nil
}
func (s *stub) GetTxTimestamp() (*timestamppb.Timestamp, error) {
	return &timestamppb.Timestamp{Seconds: 100}, nil
}
func (s *stub) GetState(k string) ([]byte, error) { return s.public[k], nil }
func (s *stub) PutState(k string, b []byte) error { s.public[k] = b; return nil }
func (s *stub) GetPrivateData(name, k string) ([]byte, error) {
	if name != collection {
		return nil, errors.New("collection")
	}
	return s.secret[k], nil
}
func (s *stub) PutPrivateData(name, k string, b []byte) error {
	if name != collection {
		return errors.New("collection")
	}
	s.secret[k] = b
	return nil
}
func TestPrivate(t *testing.T) {
	s := &stub{fn: "Register", public: map[string][]byte{}, secret: map[string][]byte{}}
	m, _ := json.Marshal(map[string]string{"ID": "obs-1", "Patient": "patient-a", "Digest": strings.Repeat("f", 64)})
	s.request = string(m)
	if execute(s, "patient-b").Status == 200 || execute(s, "patient-a").Status != 200 || execute(s, "patient-a").Status == 200 {
		t.Fatal("register")
	}
	s.fn = "Apply"
	for _, v := range []struct{ actor, request, decision string }{
		{"doctor-a", `{"ID":"obs-1","Token":"denied-01","Op":"read"}`, "deny"},
		{"patient-a", `{"ID":"obs-1","Token":"granted-01","Op":"grant","Doctor":"doctor-a","Until":101}`, "grant"},
		{"doctor-a", `{"ID":"obs-1","Token":"allowed-01","Op":"read"}`, "consent"},
		{"doctor-b", `{"ID":"obs-1","Token":"urgent-01","Op":"read","Reason":"urgent-transfer"}`, "emergency"}} {
		s.request = v.request
		if r := execute(s, v.actor); r.Status != 200 || string(r.Payload) != v.decision {
			t.Fatal(r)
		}
		if execute(s, v.actor).Status == 200 {
			t.Fatal("replay")
		}
	}
	if len(s.public) != 1 || len(s.secret) != 5 {
		t.Fatal("collection")
	}
}
