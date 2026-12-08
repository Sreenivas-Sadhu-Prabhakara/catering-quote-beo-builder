package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"

	"github.com/sreenivas-sadhu-prabhakara/catering-quote-beo-builder/internal/beo"
)

// maxBodyBytes caps every request body. An event with a long menu is a few
// kilobytes; this is far above that.
const maxBodyBytes = 1 << 20 // 1 MiB

// Server wires the local web interface and the JSON API over one Store.
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address.
type Server struct {
	store   *Store
	ui      fs.FS
	mux     *http.ServeMux
	handler http.Handler
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	// A page in another browser tab must not be able to write to this tool.
	s.handler = http.NewCrossOriginProtection().Handler(s.mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.handler.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/sample", s.handleSample)
	s.mux.HandleFunc("POST /api/calc", s.handleCalc)
	s.mux.HandleFunc("PUT /api/event", s.handlePutEvent)
	s.mux.HandleFunc("DELETE /api/event", s.handleDeleteEvent)
	s.mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
}

type stateResponse struct {
	DataFile string      `json:"dataFile"`
	Business string      `json:"business"`
	Defaults beo.Params  `json:"defaults"`
	Events   []beo.Event `json:"events"`
	Styles   []beo.Style `json:"styles"`
	Stations []string    `json:"stations"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	var out stateResponse
	s.store.Read(func(b *beo.Book) {
		out = stateResponse{DataFile: s.store.Path(), Business: b.Business, Defaults: b.Defaults,
			Events: append([]beo.Event{}, b.Events...), Styles: beo.Styles, Stations: beo.Stations}
	})
	writeJSON(w, http.StatusOK, out)
}

// handleSample returns the worked example for a market, unsaved.
func (s *Server) handleSample(w http.ResponseWriter, r *http.Request) {
	m := beo.Market(r.URL.Query().Get("market"))
	if !m.Valid() {
		writeError(w, http.StatusBadRequest, errors.New("market must be IN or PH"))
		return
	}
	writeJSON(w, http.StatusOK, beo.Sample(m))
}

type calcResponse struct {
	Quote beo.Quote `json:"quote"`
	BEO   beo.BEO   `json:"beo"`
}

// handleCalc prices and explodes an event without saving it, so the quote and
// the BEO follow every keystroke in the form.
func (s *Server) handleCalc(w http.ResponseWriter, r *http.Request) {
	var e beo.Event
	if err := decodeBody(r, &e); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := e.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	b := beo.Explode(e)
	writeJSON(w, http.StatusOK, calcResponse{Quote: beo.Price(e, b), BEO: b})
}

func (s *Server) handlePutEvent(w http.ResponseWriter, r *http.Request) {
	var e beo.Event
	if err := decodeBody(r, &e); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if e.ID == "" {
		id, err := newID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		e.ID = id
	}
	if err := s.store.Write(func(b *beo.Book) error { return b.Put(e) }); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) handleDeleteEvent(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	err := s.store.Write(func(b *beo.Book) error { return b.Delete(id) })
	if errors.Is(err, beo.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

type settingsRequest struct {
	Business string     `json:"business"`
	Defaults beo.Params `json:"defaults"`
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(b *beo.Book) error { return b.SetDefaults(req.Business, req.Defaults) }); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func newID() (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("could not make an id: %w", err)
	}
	return hex.EncodeToString(raw), nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
