package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"example.local/records/internal/policy"
	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/cid"
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

const collection = "consentDetails"

type private struct{ shim.ChaincodeStubInterface }

func (s private) Get(k string) ([]byte, error) { return s.GetPrivateData(collection, k) }
func (s private) Put(k string, v []byte) error { return s.PutPrivateData(collection, k, v) }

type contract struct{}

func (contract) Init(shim.ChaincodeStubInterface) *peer.Response { return shim.Success(nil) }
func (contract) Invoke(s shim.ChaincodeStubInterface) *peer.Response {
	msp, err := cid.GetMSPID(s)
	if err != nil || msp != "ClinicMSP" {
		return shim.Error("identity rejected")
	}
	a, ok, err := cid.GetAttributeValue(s, "syntheticActor")
	if err != nil || !ok || !policy.Actor(a) {
		return shim.Error("actor required")
	}
	return execute(s, a)
}
func execute(s shim.ChaincodeStubInterface, a string) *peer.Response {
	fail := shim.Error("transaction rejected")
	fn, args := s.GetFunctionAndParameters()
	if len(args) != 0 {
		return fail
	}
	values, err := s.GetTransient()
	if err != nil {
		return fail
	}
	data := values["request"]
	if len(data) > 4096 {
		return fail
	}
	if fn == "Register" {
		var m policy.Metadata
		if json.Unmarshal(data, &m) != nil || !m.Valid() || m.Patient != a || len(m.Digest) != 64 {
			return fail
		}
		if _, err := hex.DecodeString(m.Digest); err != nil {
			return fail
		}
		key := "meta/" + m.ID
		if v, e := s.GetState(key); e != nil || v != nil {
			return fail
		}
		raw, _ := json.Marshal(m)
		if s.PutState(key, raw) != nil {
			return fail
		}
		return shim.Success(nil)
	}
	if fn != "Apply" {
		return fail
	}
	c, err := policy.Parse(string(data))
	if err != nil {
		return fail
	}
	var m policy.Metadata
	raw, err := s.GetState("meta/" + c.ID)
	if err != nil || json.Unmarshal(raw, &m) != nil {
		return fail
	}
	ts, err := s.GetTxTimestamp()
	if err != nil || ts == nil || ts.CheckValid() != nil {
		return fail
	}
	out, err := policy.Apply(private{s}, m, a, c, ts.Seconds)
	if err != nil {
		return fail
	}
	// Return a successful proposal even for a denial so that its receipt can commit.
	return shim.Success([]byte(out.Decision))
}
func main() {
	if shim.Start(contract{}) != nil {
		panic(errors.New("chaincode stopped"))
	}
}
