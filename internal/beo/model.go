package beo

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Unit is how a dish is portioned. Weight and volume dishes are costed per
// kilogram or litre and portioned in grams or millilitres; counted items
// (rotis, lumpia, sweets) are costed and portioned per piece.
type Unit string

const (
	Grams  Unit = "g"
	Millis Unit = "ml"
	Pieces Unit = "pc"
)

func (u Unit) valid() bool { return u == Grams || u == Millis || u == Pieces }

// BulkName is the unit a cost is quoted in: kg, L or piece.
func (u Unit) BulkName() string {
	switch u {
	case Grams:
		return "kg"
	case Millis:
		return "L"
	}
	return "pc"
}

// Style is the service style. It decides how many guests one server can look
// after, which is most of the front-of-house staffing.
type Style string

const (
	Buffet Style = "buffet"
	Plated Style = "plated"
	Family Style = "family"
	Packed Style = "packed" // boxed meals / tiffin drop: no floor service
)

// Styles lists the service styles in the order the interface offers them.
var Styles = []Style{Buffet, Plated, Family, Packed}

// Stations a dish can be cooked at. Free text is allowed too; these are the
// ones the interface suggests.
var Stations = []string{"Hot kitchen", "Tandoor / grill", "Rice & breads", "Cold & salads", "Sweets & pastry", "Beverages"}

// MenuItem is one dish on the menu, with what the caterer knows about it:
// what it costs to make, how much a guest eats, and how long a batch takes.
type MenuItem struct {
	Name    string `json:"name"`
	Course  string `json:"course"`
	Station string `json:"station"`
	Unit    Unit   `json:"unit"`
	// Portion per guest who takes the dish, in grams, millilitres or pieces.
	Portion int64 `json:"portion"`
	// TakePct is the share of guests expected to take the dish, 1–100. A
	// second dessert or a non-veg main at a mixed function is rarely 100.
	TakePct int64 `json:"takePct"`
	// CostPerBulk is the cost to make one kg, one litre or one piece of the
	// finished dish — ingredients, fuel and wastage as the caterer reckons them.
	CostPerBulk Money `json:"costPerBulk"`
	// BatchPortions is how many portions one batch yields, and BatchMinutes the
	// hands-on minutes one batch takes at its station.
	BatchPortions int64 `json:"batchPortions"`
	BatchMinutes  int64 `json:"batchMinutes"`
	// LeadHours is advance work before service day's cooking — soaking,
	// marinating, setting — counted back from the service start. 0 for none.
	LeadHours int64  `json:"leadHours"`
	Notes     string `json:"notes,omitempty"`
}

// Extra is anything on the job that is not food or staff: transport, crockery
// and chafing-dish hire, gas, a live counter's setup, décor. It either goes
// into the per-plate cost or is billed as its own line.
type Extra struct {
	Name string `json:"name"`
	Cost Money  `json:"cost"`
	// InPlate folds the cost into the per-plate price. Otherwise Price is
	// charged as a separate line on the quote.
	InPlate bool  `json:"inPlate"`
	Price   Money `json:"price"`
}

// Role is one kind of staff, with its daily (per-function) wage.
type Role struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Wage Money  `json:"wage"`
}

// Params are the caterer's own working figures. Every one is a convention or
// a business choice, not a rule, and every one is editable per event.
type Params struct {
	Market Market `json:"market"`
	// TaxName is printed on the tax line ("GST", "VAT", "Percentage tax").
	TaxName string `json:"taxName"`
	// TaxBps is the tax rate in basis points, added on top of the quote. Set
	// to 0 if the caterer is not registered. Check current rules.
	TaxBps int64 `json:"taxBps"`
	// MarginBps is the target margin on the selling price, before tax.
	MarginBps int64 `json:"marginBps"`
	// OverageBps is extra food made above the guaranteed count.
	OverageBps int64 `json:"overageBps"`
	// RoundTo rounds the per-plate price up to a whole step (₹5 / ₱5 = 500).
	RoundTo Money `json:"roundTo"`
	// AdvanceBps is the booking advance asked for on confirmation.
	AdvanceBps int64 `json:"advanceBps"`
	// GuestsPerServer by service style.
	GuestsPerServer   map[Style]int64 `json:"guestsPerServer"`
	ServersPerCaptain int64           `json:"serversPerCaptain"`
	CooksPerHelper    int64           `json:"cooksPerHelper"`
	GuestsPerWasher   int64           `json:"guestsPerWasher"`
	// KitchenMinutes is one cook's productive cooking minutes for the job.
	KitchenMinutes int64  `json:"kitchenMinutes"`
	Roles          []Role `json:"roles"`
	// Timeline, in minutes unless named in hours.
	TravelMinutes    int64 `json:"travelMinutes"`
	SetupMinutes     int64 `json:"setupMinutes"`
	ServiceMinutes   int64 `json:"serviceMinutes"`
	BreakdownMinutes int64 `json:"breakdownMinutes"`
	GuaranteeHours   int64 `json:"guaranteeHours"`
	PurchaseHours    int64 `json:"purchaseHours"`
}

// Role keys. Cooks are counted per station; the rest are counted once.
const (
	RoleCook    = "cook"
	RoleHelper  = "helper"
	RoleServer  = "server"
	RoleCaptain = "captain"
	RoleWasher  = "washer"
)

// DefaultParams is a starting point for a market. The tax rate in particular
// must be checked against current rules: it is a parameter precisely because
// it changes and depends on how the caterer is registered.
func DefaultParams(m Market) Params {
	p := Params{
		Market:            m,
		MarginBps:         3000,
		OverageBps:        500,
		RoundTo:           500,
		AdvanceBps:        5000,
		GuestsPerServer:   map[Style]int64{Buffet: 25, Plated: 10, Family: 15, Packed: 0},
		ServersPerCaptain: 10,
		CooksPerHelper:    2,
		GuestsPerWasher:   100,
		KitchenMinutes:    360,
		TravelMinutes:     45,
		SetupMinutes:      90,
		ServiceMinutes:    180,
		BreakdownMinutes:  60,
		GuaranteeHours:    72,
		PurchaseHours:     12,
	}
	if m == Philippines {
		p.TaxName, p.TaxBps = "VAT", 1200
		p.Roles = []Role{
			{RoleCook, "Cook", 90000}, {RoleHelper, "Kitchen helper", 70000},
			{RoleServer, "Waiter", 70000}, {RoleCaptain, "Captain waiter", 90000},
			{RoleWasher, "Dishwasher", 60000},
		}
	} else {
		p.Market = India
		p.TaxName, p.TaxBps = "GST", 500
		p.Roles = []Role{
			{RoleCook, "Cook", 150000}, {RoleHelper, "Kitchen helper", 80000},
			{RoleServer, "Server", 90000}, {RoleCaptain, "Captain", 120000},
			{RoleWasher, "Dishwasher", 70000},
		}
	}
	return p
}

// Event is one enquiry or booking: who, when, how many, and what they eat.
type Event struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Client string `json:"client"`
	Venue  string `json:"venue"`
	// Date is YYYY-MM-DD and Start is HH:MM, the venue's local wall clock.
	Date   string     `json:"date"`
	Start  string     `json:"start"`
	Guests int64      `json:"guests"`
	Style  Style      `json:"style"`
	Menu   []MenuItem `json:"menu"`
	Extras []Extra    `json:"extras"`
	// PlatePrice, when set, is the price actually quoted per plate; the quote
	// then reports the margin it leaves instead of computing a price.
	PlatePrice Money  `json:"platePrice"`
	Params     Params `json:"params"`
	Notes      string `json:"notes,omitempty"`
}

// ServiceStart parses the event's date and start time. The result carries no
// time zone: it is the venue's wall clock, which is all a kitchen schedule needs.
func (e Event) ServiceStart() (time.Time, error) {
	t, err := time.Parse("2006-01-02 15:04", e.Date+" "+e.Start)
	if err != nil {
		return time.Time{}, fmt.Errorf("the event needs a date (YYYY-MM-DD) and a start time (HH:MM)")
	}
	return t, nil
}

// Wage returns the wage for a role key, and the role's display name.
func (p Params) Wage(key string) (Money, string) {
	for _, r := range p.Roles {
		if r.Key == key {
			return r.Wage, r.Name
		}
	}
	return 0, key
}

// Validate checks every figure the arithmetic depends on, naming the field in
// words the owner would use. Nothing is computed from an event that fails it.
func (e Event) Validate() error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if strings.TrimSpace(e.Name) == "" {
		bad("give the event a name")
	}
	if _, err := e.ServiceStart(); err != nil {
		bad("%v", err)
	}
	if e.Guests < 1 || e.Guests > 100000 {
		bad("guests must be between 1 and 100000")
	}
	switch e.Style {
	case Buffet, Plated, Family, Packed:
	default:
		bad("service style must be buffet, plated, family or packed")
	}
	if len(e.Menu) == 0 {
		bad("add at least one dish to the menu")
	}
	for i, m := range e.Menu {
		label := fmt.Sprintf("dish %d (%s)", i+1, m.Name)
		if strings.TrimSpace(m.Name) == "" {
			bad("dish %d needs a name", i+1)
		}
		if !m.Unit.valid() {
			bad("%s: unit must be g, ml or pc", label)
		}
		if m.Portion < 1 || m.Portion > 10000 {
			bad("%s: portion per guest must be 1–10000", label)
		}
		if m.TakePct < 1 || m.TakePct > 100 {
			bad("%s: share of guests taking it must be 1–100%%", label)
		}
		if m.CostPerBulk < 0 || m.CostPerBulk > 1e8 {
			bad("%s: cost must be between 0 and 10,00,000 per kg, L or piece", label)
		}
		if m.BatchMinutes < 0 || m.BatchPortions < 0 || m.LeadHours < 0 || m.LeadHours > 240 {
			bad("%s: batch size, batch minutes and lead hours cannot be negative (lead at most 240 h)", label)
		}
		if m.BatchMinutes > 0 && m.BatchPortions == 0 {
			bad("%s: give the portions per batch if a batch takes time", label)
		}
	}
	for i, x := range e.Extras {
		if strings.TrimSpace(x.Name) == "" {
			bad("extra %d needs a name", i+1)
		}
		if x.Cost < 0 || x.Price < 0 || x.Cost > 1e12 || x.Price > 1e12 {
			bad("extra %d (%s): amounts cannot be negative", i+1, x.Name)
		}
	}
	if e.PlatePrice < 0 || e.PlatePrice > 1e10 {
		bad("plate price cannot be negative")
	}
	errs = append(errs, e.Params.validate()...)
	return errors.Join(errs...)
}

func (p Params) validate() []error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if !p.Market.Valid() {
		bad("market must be IN or PH")
	}
	if p.TaxBps < 0 || p.TaxBps > 5000 {
		bad("tax rate must be 0–50%%")
	}
	if p.MarginBps < 0 || p.MarginBps > 9000 {
		bad("margin must be 0–90%% of the selling price")
	}
	if p.OverageBps < 0 || p.OverageBps > 5000 {
		bad("overage must be 0–50%%")
	}
	if p.AdvanceBps < 0 || p.AdvanceBps > 10000 {
		bad("advance must be 0–100%%")
	}
	if p.RoundTo < 0 || p.RoundTo > 1e7 {
		bad("price rounding step cannot be negative")
	}
	for _, s := range Styles {
		if g := p.GuestsPerServer[s]; g < 0 || (s != Packed && g == 0) {
			bad("guests per server for %s must be at least 1", s)
		}
	}
	if p.ServersPerCaptain < 1 || p.CooksPerHelper < 1 || p.GuestsPerWasher < 1 {
		bad("staffing ratios must be at least 1")
	}
	if p.KitchenMinutes < 30 {
		bad("a cook's kitchen minutes must be at least 30")
	}
	for _, v := range []int64{p.TravelMinutes, p.SetupMinutes, p.ServiceMinutes, p.BreakdownMinutes, p.GuaranteeHours, p.PurchaseHours} {
		if v < 0 || v > 10000 {
			bad("timeline durations must be 0–10000")
			break
		}
	}
	for _, key := range []string{RoleCook, RoleHelper, RoleServer, RoleCaptain, RoleWasher} {
		found := false
		for _, r := range p.Roles {
			if r.Key == key {
				found = true
				if r.Wage < 0 || r.Wage > 1e9 {
					bad("wage for %s cannot be negative", r.Name)
				}
			}
		}
		if !found {
			bad("missing a wage for the %s role", key)
		}
	}
	return errs
}
