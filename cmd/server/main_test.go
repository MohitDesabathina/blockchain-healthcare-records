package main

import (
	"example.local/records/internal/ledger"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	d, e := os.MkdirTemp("../../.runtime", "http-")
	if e != nil {
		t.Fatal(e)
	}
	l, e := ledger.Open(d+"/store", 2)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	h := api(l, "127.0.0.1:8771")
	call := func(role, path, data, origin string, want int) string {
		r := httptest.NewRequest("POST", "http://127.0.0.1:8771/"+path, strings.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Synthetic-Role", role)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, want)
		}
		return w.Body.String()
	}
	c := `{"Token":"lookup-01","Op":"read","ID":"obs-0001"}`
	call("patient-a", "act", c, "https://invalid.local", 403)
	call("patient-a", "act", "{", "", 400)
	call("patient-a", "act", strings.Repeat("a", 5000), "", 413)
	call("doctor-a", "act", c, "", 403)
	call("doctor-a", "act", c, "", 409)
	call("doctor-a", "history", "{}", "", 422)
	call("doctor-a", "review", "{}", "", 422)
	call("patient-a", "review", `{"ID":"obs-0002"}`, "", 400)
	if strings.Contains(call("patient-b", "review", "{}", "", 200), "lookup-01") {
		t.Fatal("cross-patient receipt")
	}
	view := call("patient-a", "review", "{}", "", 200)
	if !strings.Contains(view, "deny") || strings.Contains(view, "valueInteger") {
		t.Fatal("unexpected review")
	}
	if !strings.Contains(call("patient-a", "act", c, "", 200), "Observation") {
		t.Fail()
	}
	if !strings.Contains(call("patient-a", "history", "{}", "", 200), "deny") {
		t.Fail()
	}
}
