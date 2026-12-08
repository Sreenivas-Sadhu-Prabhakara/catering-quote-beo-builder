package beo

import (
	"errors"
	"sort"
	"strings"
)

// Book is everything the tool keeps: the caterer's own details, the working
// figures new events start from, and the events themselves.
type Book struct {
	Business string  `json:"business"`
	Defaults Params  `json:"defaults"`
	Events   []Event `json:"events"`
}

// NewBook starts an empty book for India; the owner switches market in settings.
func NewBook() *Book { return &Book{Defaults: DefaultParams(India), Events: []Event{}} }

// Normalise repairs a book read from disk: a missing defaults block or nil
// list becomes a usable one, and events are sorted by date.
func (b *Book) Normalise() {
	if !b.Defaults.Market.Valid() {
		b.Defaults = DefaultParams(India)
	}
	if b.Events == nil {
		b.Events = []Event{}
	}
	sort.SliceStable(b.Events, func(i, j int) bool {
		return b.Events[i].Date+b.Events[i].Start < b.Events[j].Date+b.Events[j].Start
	})
}

// ErrNotFound is returned for an event id the book does not hold.
var ErrNotFound = errors.New("no event with that id")

// Get returns a copy of an event.
func (b *Book) Get(id string) (Event, error) {
	for _, e := range b.Events {
		if e.ID == id {
			return e, nil
		}
	}
	return Event{}, ErrNotFound
}

// Put validates an event and stores it, replacing one with the same id.
// The id must already be set; the caller assigns new ones.
func (b *Book) Put(e Event) error {
	if strings.TrimSpace(e.ID) == "" {
		return errors.New("event has no id")
	}
	if err := e.Validate(); err != nil {
		return err
	}
	for i := range b.Events {
		if b.Events[i].ID == e.ID {
			b.Events[i] = e
			b.Normalise()
			return nil
		}
	}
	b.Events = append(b.Events, e)
	b.Normalise()
	return nil
}

// Delete removes an event.
func (b *Book) Delete(id string) error {
	for i := range b.Events {
		if b.Events[i].ID == id {
			b.Events = append(b.Events[:i], b.Events[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

// SetDefaults validates and stores the working figures new events start from.
func (b *Book) SetDefaults(business string, p Params) error {
	if err := errors.Join(p.validate()...); err != nil {
		return err
	}
	b.Business = strings.TrimSpace(business)
	b.Defaults = p
	return nil
}
