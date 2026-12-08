package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sreenivas-sadhu-prabhakara/catering-quote-beo-builder/internal/beo"
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>t</title>")}}
	return NewServer(store, ui), path
}

func do(t *testing.T, srv http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body.String(), err)
	}
	return out
}

func TestServesInterface(t *testing.T) {
	srv, _ := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>") {
		t.Fatalf("GET / = %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("missing nosniff")
	}
}

func TestSampleCalcSaveReloadDelete(t *testing.T) {
	srv, path := newTestServer(t)

	rec := do(t, srv, http.MethodGet, "/api/sample?market=PH", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("sample = %d", rec.Code)
	}
	sample := decode[beo.Event](t, rec)

	rec = do(t, srv, http.MethodPost, "/api/calc", sample)
	if rec.Code != http.StatusOK {
		t.Fatalf("calc = %d %s", rec.Code, rec.Body)
	}
	calc := decode[calcResponse](t, rec)
	if calc.Quote.TaxName != "VAT" || calc.Quote.Total <= calc.Quote.Subtotal || len(calc.BEO.Prep) != len(sample.Menu) {
		t.Errorf("calc = %+v", calc.Quote)
	}

	rec = do(t, srv, http.MethodPut, "/api/event", sample)
	if rec.Code != http.StatusOK {
		t.Fatalf("put = %d %s", rec.Code, rec.Body)
	}
	saved := decode[beo.Event](t, rec)
	if saved.ID == "" {
		t.Fatal("no id assigned")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("data file: %v %v", err, info)
	}

	// A fresh store on the same file sees the event.
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened := NewServer(store, fstest.MapFS{})
	state := decode[stateResponse](t, do(t, reopened, http.MethodGet, "/api/state", nil))
	if len(state.Events) != 1 || state.Events[0].Name != sample.Name || state.Events[0].Menu[1].LeadHours != 18 {
		t.Fatalf("reloaded state = %+v", state.Events)
	}

	rec = do(t, srv, http.MethodDelete, "/api/event?id="+saved.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete = %d", rec.Code)
	}
	if rec = do(t, srv, http.MethodDelete, "/api/event?id="+saved.ID, nil); rec.Code != http.StatusNotFound {
		t.Errorf("second delete = %d", rec.Code)
	}
}

func TestRejectsBadInput(t *testing.T) {
	srv, path := newTestServer(t)
	bad := beo.Sample(beo.India)
	bad.Guests = 0
	for _, target := range []string{"/api/calc", "/api/event"} {
		method := http.MethodPost
		if target == "/api/event" {
			method = http.MethodPut
		}
		rec := do(t, srv, method, target, bad)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "guests") {
			t.Errorf("%s = %d %s", target, rec.Code, rec.Body)
		}
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a rejected event created the data file")
	}
	req := httptest.NewRequest(http.MethodPost, "/api/calc", strings.NewReader(`{"surprise":1}`))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("unknown field = %d", rec.Code)
	}
	if rec := do(t, srv, http.MethodGet, "/api/sample?market=US", nil); rec.Code != http.StatusBadRequest {
		t.Errorf("bad market = %d", rec.Code)
	}
}

func TestCrossOriginWriteRefused(t *testing.T) {
	srv, _ := newTestServer(t)
	raw, _ := json.Marshal(beo.Sample(beo.India))
	req := httptest.NewRequest(http.MethodPut, "/api/event", bytes.NewReader(raw))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("cross-site write = %d", rec.Code)
	}
}

func TestSettings(t *testing.T) {
	srv, _ := newTestServer(t)
	p := beo.DefaultParams(beo.Philippines)
	rec := do(t, srv, http.MethodPut, "/api/settings", settingsRequest{Business: "Lola's Kitchen", Defaults: p})
	if rec.Code != http.StatusOK {
		t.Fatalf("settings = %d %s", rec.Code, rec.Body)
	}
	state := decode[stateResponse](t, do(t, srv, http.MethodGet, "/api/state", nil))
	if state.Business != "Lola's Kitchen" || state.Defaults.Market != beo.Philippines {
		t.Errorf("state = %+v", state)
	}
	p.MarginBps = 9900
	if rec := do(t, srv, http.MethodPut, "/api/settings", settingsRequest{Defaults: p}); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad settings = %d", rec.Code)
	}
}
