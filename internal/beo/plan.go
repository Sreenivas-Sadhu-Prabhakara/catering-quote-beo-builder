package beo

import (
	"sort"
	"strconv"
	"time"
)

// PrepLine is one dish exploded for the kitchen: how many portions to make,
// how much of it that is, what it costs and how long it takes.
type PrepLine struct {
	Name     string `json:"name"`
	Course   string `json:"course"`
	Station  string `json:"station"`
	Portions int64  `json:"portions"`
	// Quantity is in the dish's own unit (g, ml or pc); Bulk is the same
	// figure written for a kitchen ("42.5 kg").
	Quantity int64  `json:"quantity"`
	Unit     Unit   `json:"unit"`
	Bulk     string `json:"bulk"`
	Cost     Money  `json:"cost"`
	Batches  int64  `json:"batches"`
	Minutes  int64  `json:"minutes"`
	// AdvanceAt is when advance work must begin, if the dish has any.
	AdvanceAt string `json:"advanceAt,omitempty"`
	Notes     string `json:"notes,omitempty"`
}

// Station is a kitchen station's load and the cooks it needs.
type Station struct {
	Name    string `json:"name"`
	Minutes int64  `json:"minutes"`
	Cooks   int64  `json:"cooks"`
	// Start is when the station must begin to be done by dispatch.
	Start string `json:"start"`
	at    time.Time
}

// StaffLine is one role on the staffing plan.
type StaffLine struct {
	Role  string `json:"role"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
	Wage  Money  `json:"wage"`
	Cost  Money  `json:"cost"`
	Basis string `json:"basis"`
	// Call is when the role reports, on the venue's clock.
	Call string `json:"call"`
}

// Milestone is one line on the event timeline.
type Milestone struct {
	At   string `json:"at"`
	What string `json:"what"`
	at   time.Time
}

// BEO is the Banquet Event Order: everything the kitchen and the floor need
// to run the job, exploded from the same event the quote was priced from.
type BEO struct {
	Event       string      `json:"event"`
	Client      string      `json:"client"`
	Venue       string      `json:"venue"`
	Date        string      `json:"date"`
	Start       string      `json:"start"`
	Style       Style       `json:"style"`
	Guests      int64       `json:"guests"`
	Cover       int64       `json:"cover"` // guests plus overage: what the kitchen makes for
	Prep        []PrepLine  `json:"prep"`
	Stations    []Station   `json:"stations"`
	Staff       []StaffLine `json:"staff"`
	StaffTotal  int64       `json:"staffTotal"`
	LabourCost  Money       `json:"labourCost"`
	Timeline    []Milestone `json:"timeline"`
	FoodCost    Money       `json:"foodCost"`
	KitchenLoad int64       `json:"kitchenMinutes"`
}

const clock = "Mon 02 Jan 15:04"

// Explode turns a validated event into its BEO. It assumes Validate passed.
func Explode(e Event) BEO {
	p := e.Params
	start, _ := e.ServiceStart()
	b := BEO{
		Event: e.Name, Client: e.Client, Venue: e.Venue, Date: e.Date, Start: e.Start,
		Style: e.Style, Guests: e.Guests,
		Cover: mulDivCeil(e.Guests, 10000+p.OverageBps, 10000),
	}

	dispatch := start.Add(-minutes(p.SetupMinutes + p.TravelMinutes))
	load := map[string]int64{}
	var order []string
	for _, m := range e.Menu {
		l := prepLine(m, e.Guests, p.OverageBps)
		if m.LeadHours > 0 {
			l.AdvanceAt = start.Add(-time.Duration(m.LeadHours) * time.Hour).Format(clock)
		}
		b.Prep = append(b.Prep, l)
		b.FoodCost += l.Cost
		station := stationName(m.Station)
		if _, seen := load[station]; !seen {
			order = append(order, station)
		}
		load[station] += l.Minutes
	}

	// Cooks: enough at each station to finish its minutes inside one cook's
	// kitchen window, and at least one wherever there is a dish.
	var cooks int64
	earliest := dispatch
	for _, name := range order {
		mins := load[name]
		n := max(1, ceilDiv(mins, p.KitchenMinutes))
		// Rounded down to the quarter hour: a kitchen is called for 12:00, not 12:07.
		s := dispatch.Add(-minutes(ceilDiv(mins, n))).Truncate(15 * time.Minute)
		if s.Before(earliest) {
			earliest = s
		}
		b.Stations = append(b.Stations, Station{Name: name, Minutes: mins, Cooks: n, Start: s.Format(clock), at: s})
		cooks += n
		b.KitchenLoad += mins
	}

	servers := int64(0)
	if g := p.GuestsPerServer[e.Style]; g > 0 {
		servers = ceilDiv(e.Guests, g)
	}
	captains := int64(0)
	if servers > 0 {
		captains = ceilDiv(servers, p.ServersPerCaptain)
	}
	helpers := ceilDiv(cooks, p.CooksPerHelper)
	washers := int64(0)
	if e.Style != Packed {
		washers = ceilDiv(e.Guests, p.GuestsPerWasher)
	}
	onSite := start.Add(-minutes(p.SetupMinutes))
	add := func(key string, count int64, basis string, call time.Time) {
		if count == 0 {
			return
		}
		wage, name := p.Wage(key)
		b.Staff = append(b.Staff, StaffLine{Role: key, Name: name, Count: count, Wage: wage,
			Cost: wage * Money(count), Basis: basis, Call: call.Format(clock)})
		b.StaffTotal += count
		b.LabourCost += wage * Money(count)
	}
	add(RoleCook, cooks, "per station: kitchen minutes ÷ one cook's window", earliest)
	add(RoleHelper, helpers, "one per "+itoa(p.CooksPerHelper)+" cooks", earliest)
	add(RoleServer, servers, "one per "+itoa(p.GuestsPerServer[e.Style])+" guests ("+string(e.Style)+")", onSite)
	add(RoleCaptain, captains, "one per "+itoa(p.ServersPerCaptain)+" servers", onSite)
	add(RoleWasher, washers, "one per "+itoa(p.GuestsPerWasher)+" guests", onSite)

	end := start.Add(minutes(p.ServiceMinutes))
	ms := []Milestone{
		{What: "Final guaranteed headcount due from client", at: start.Add(-time.Duration(p.GuaranteeHours) * time.Hour)},
		{What: "Purchasing done, ingredients received", at: earliest.Add(-time.Duration(p.PurchaseHours) * time.Hour)},
		{What: "Kitchen starts (first station)", at: earliest},
		{What: "Food packed, van leaves kitchen", at: dispatch},
		{What: "Team on site, setup begins", at: onSite},
		{What: "Service starts", at: start},
		{What: "Service ends", at: end},
		{What: "Breakdown done, team leaves", at: end.Add(minutes(p.BreakdownMinutes))},
	}
	for _, s := range b.Stations {
		ms = append(ms, Milestone{What: "Station starts: " + s.Name + " (" + itoa(s.Cooks) + " cook" + plural(s.Cooks) + ")", at: s.at})
	}
	for _, m := range e.Menu {
		if m.LeadHours > 0 {
			ms = append(ms, Milestone{What: "Advance prep: " + m.Name, at: start.Add(-time.Duration(m.LeadHours) * time.Hour)})
		}
	}
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].at.Before(ms[j].at) })
	for i := range ms {
		ms[i].At = ms[i].at.Format(clock)
	}
	b.Timeline = ms
	return b
}

// prepLine works out one dish. Portions round up: a kitchen never makes 412.6
// plates of anything.
func prepLine(m MenuItem, guests, overageBps int64) PrepLine {
	portions := mulDivCeil(guests*m.TakePct, 10000+overageBps, 100*10000)
	qty := portions * m.Portion
	var cost int64
	if m.Unit == Pieces {
		cost = qty * int64(m.CostPerBulk)
	} else {
		cost = mulDivRound(qty, int64(m.CostPerBulk), 1000)
	}
	l := PrepLine{Name: m.Name, Course: m.Course, Station: stationName(m.Station), Portions: portions,
		Quantity: qty, Unit: m.Unit, Bulk: bulk(qty, m.Unit), Cost: Money(cost), Notes: m.Notes}
	if m.BatchPortions > 0 {
		l.Batches = ceilDiv(portions, m.BatchPortions)
		l.Minutes = l.Batches * m.BatchMinutes
	}
	return l
}

// bulk writes a quantity the way a kitchen reads it: 42500 g -> "42.5 kg".
func bulk(q int64, u Unit) string {
	if u == Pieces {
		return itoa(q) + " pc"
	}
	s := itoa(q / 1000)
	if r := q % 1000; r != 0 {
		frac := []byte{byte('0' + r/100), byte('0' + r/10%10), byte('0' + r%10)}
		for len(frac) > 0 && frac[len(frac)-1] == '0' {
			frac = frac[:len(frac)-1]
		}
		s += "." + string(frac)
	}
	return s + " " + u.BulkName()
}

func stationName(s string) string {
	if s == "" {
		return "Hot kitchen"
	}
	return s
}

func minutes(n int64) time.Duration { return time.Duration(n) * time.Minute }

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func plural(n int64) string {
	if n == 1 {
		return ""
	}
	return "s"
}
