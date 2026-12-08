package beo

import (
	"strings"
	"testing"
)

func TestFormat(t *testing.T) {
	cases := []struct {
		m    Market
		v    Money
		want string
	}{
		{India, 0, "₹0.00"},
		{India, 99, "₹0.99"},
		{India, 12345600, "₹1,23,456.00"},
		{India, 1234567805, "₹1,23,45,678.05"},
		{Philippines, 12345600, "₱123,456.00"},
		{Philippines, 123456789000, "₱1,234,567,890.00"},
		{India, -150, "-₹1.50"},
	}
	for _, c := range cases {
		if got := c.m.Format(c.v); got != c.want {
			t.Errorf("Format(%s, %d) = %q, want %q", c.m, c.v, got, c.want)
		}
	}
}

func TestFormatPercent(t *testing.T) {
	for bps, want := range map[int64]string{500: "5%", 1250: "12.5%", 1205: "12.05%", 0: "0%"} {
		if got := FormatPercent(bps); got != want {
			t.Errorf("FormatPercent(%d) = %q, want %q", bps, got, want)
		}
	}
}

// one small event whose every figure can be checked by hand.
func handEvent() Event {
	p := DefaultParams(India)
	p.OverageBps = 1000 // 10%
	p.MarginBps = 2000  // 20% of price
	p.RoundTo = 500
	p.TaxBps = 500
	p.AdvanceBps = 5000
	p.KitchenMinutes = 120
	return Event{
		ID: "x", Name: "Hand-checked", Date: "2027-03-10", Start: "13:00", Guests: 100, Style: Plated, Params: p,
		Menu: []MenuItem{
			// 100 guests x 110% = 110 portions x 200 g = 22 kg at ₹150/kg = ₹3,300
			{Name: "Curry", Station: "Hot kitchen", Unit: Grams, Portion: 200, TakePct: 100, CostPerBulk: 15000, BatchPortions: 50, BatchMinutes: 60},
			// 100 x 50% x 110% = 55 portions x 2 pc = 110 pc at ₹10 = ₹1,100
			{Name: "Roti", Station: "Rice & breads", Unit: Pieces, Portion: 2, TakePct: 50, CostPerBulk: 1000, BatchPortions: 20, BatchMinutes: 15, LeadHours: 0},
			// 110 x 150 ml = 16.5 L at ₹40/L = ₹660
			{Name: "Lassi", Station: "Rice & breads", Unit: Millis, Portion: 150, TakePct: 100, CostPerBulk: 4000, LeadHours: 5},
		},
		Extras: []Extra{
			{Name: "Transport", Cost: 200000, InPlate: true},
			{Name: "Live counter", Cost: 300000, Price: 500000},
		},
	}
}

func TestExplodeByHand(t *testing.T) {
	e := handEvent()
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	b := Explode(e)
	if b.Cover != 110 {
		t.Errorf("cover = %d, want 110", b.Cover)
	}
	want := []struct {
		portions, qty int64
		bulk          string
		cost          Money
		batches, mins int64
	}{
		{110, 22000, "22 kg", 330000, 3, 180},
		{55, 110, "110 pc", 110000, 3, 45},
		{110, 16500, "16.5 L", 66000, 0, 0},
	}
	for i, w := range want {
		l := b.Prep[i]
		if l.Portions != w.portions || l.Quantity != w.qty || l.Bulk != w.bulk || l.Cost != w.cost || l.Batches != w.batches || l.Minutes != w.mins {
			t.Errorf("prep %d = %+v, want %+v", i, l, w)
		}
	}
	if b.FoodCost != 506000 {
		t.Errorf("food cost = %d", b.FoodCost)
	}
	// Hot kitchen 180 min over a 120 min window: 2 cooks, 90 min each.
	// Rice & breads 45 min: 1 cook.
	if len(b.Stations) != 2 || b.Stations[0].Cooks != 2 || b.Stations[1].Cooks != 1 {
		t.Fatalf("stations = %+v", b.Stations)
	}
	counts := map[string]int64{}
	for _, s := range b.Staff {
		counts[s.Role] = s.Count
	}
	// 3 cooks, 2 helpers (1 per 2 cooks), 10 servers (plated 1:10), 1 captain, 1 washer.
	wantStaff := map[string]int64{RoleCook: 3, RoleHelper: 2, RoleServer: 10, RoleCaptain: 1, RoleWasher: 1}
	for k, v := range wantStaff {
		if counts[k] != v {
			t.Errorf("%s = %d, want %d", k, counts[k], v)
		}
	}
	// 3x1500 + 2x800 + 10x900 + 1x1200 + 1x700 = ₹17,000
	if b.LabourCost != 1700000 || b.StaffTotal != 17 {
		t.Errorf("labour = %d staff = %d", b.LabourCost, b.StaffTotal)
	}

	// Timeline: service 13:00, setup 90, travel 45 -> dispatch 10:45;
	// hot kitchen 90 min per cook -> 09:15; first purchase 12 h earlier.
	at := map[string]string{}
	for _, m := range b.Timeline {
		at[m.What] = m.At
	}
	checks := map[string]string{
		"Service starts":                             "Wed 10 Mar 13:00",
		"Food packed, van leaves kitchen":            "Wed 10 Mar 10:45",
		"Kitchen starts (first station)":             "Wed 10 Mar 09:15",
		"Purchasing done, ingredients received":      "Tue 09 Mar 21:15",
		"Final guaranteed headcount due from client": "Sun 07 Mar 13:00",
		"Advance prep: Lassi":                        "Wed 10 Mar 08:00",
		"Breakdown done, team leaves":                "Wed 10 Mar 17:00",
	}
	for what, want := range checks {
		if at[what] != want {
			t.Errorf("%s at %q, want %q", what, at[what], want)
		}
	}
	for i := 1; i < len(b.Timeline); i++ {
		if b.Timeline[i].at.Before(b.Timeline[i-1].at) {
			t.Errorf("timeline out of order at %d", i)
		}
	}
}

func TestPriceByHand(t *testing.T) {
	e := handEvent()
	q := Price(e, Explode(e))
	// plate cost = (5060 + 17000 + 2000) / 100 = ₹240.60
	if q.PlateCost != 24060 {
		t.Fatalf("plate cost = %d", q.PlateCost)
	}
	// 240.60 / 0.8 = 300.75 -> up to ₹5 step = ₹305
	if q.SuggestedPrice != 30500 || q.PlatePrice != 30500 || q.Overridden {
		t.Errorf("price = %d / %d", q.SuggestedPrice, q.PlatePrice)
	}
	// 100 x 305 + live counter 5000 = 35500; GST 5% = 1775; total 37275
	if q.Subtotal != 3550000 || q.Tax != 177500 || q.Total != 3727500 {
		t.Errorf("subtotal %d tax %d total %d", q.Subtotal, q.Tax, q.Total)
	}
	if q.Advance != 1863750 || q.Balance != 1863750 {
		t.Errorf("advance %d balance %d", q.Advance, q.Balance)
	}
	// cost = 5060 + 17000 + 2000 + 3000 = 27060; profit 8440
	if q.TotalCost != 2706000 || q.Profit != 844000 {
		t.Errorf("cost %d profit %d", q.TotalCost, q.Profit)
	}
	// 8440 / 35500 = 23.77%; 8440 / 27060 = 31.19%
	if q.MarginBps != 2377 || q.MarkupBps != 3119 {
		t.Errorf("margin %d markup %d", q.MarginBps, q.MarkupBps)
	}
	if len(q.Lines) != 2 || len(q.Warnings) != 0 {
		t.Errorf("lines %+v warnings %v", q.Lines, q.Warnings)
	}
}

func TestPriceOverrideAndWarnings(t *testing.T) {
	e := handEvent()
	e.PlatePrice = 28000
	q := Price(e, Explode(e))
	if !q.Overridden || q.PlatePrice != 28000 || len(q.Warnings) != 1 || !strings.Contains(q.Warnings[0], "target margin") {
		t.Errorf("override: %+v", q)
	}
	e.PlatePrice = 10000
	e.Extras[1].Price = 100
	e.Menu[0].CostPerBulk = 0
	q = Price(e, Explode(e))
	if q.Profit >= 0 || q.MarginBps >= 0 || len(q.Warnings) != 3 {
		t.Errorf("loss: profit %d margin %d warnings %v", q.Profit, q.MarginBps, q.Warnings)
	}
}

func TestPackedNeedsNoFloorStaff(t *testing.T) {
	e := handEvent()
	e.Style = Packed
	b := Explode(e)
	for _, s := range b.Staff {
		if s.Role == RoleServer || s.Role == RoleCaptain || s.Role == RoleWasher {
			t.Errorf("packed job staffed a %s", s.Role)
		}
	}
}

func TestZeroMarginNoRoundingNoTax(t *testing.T) {
	e := handEvent()
	e.Params.MarginBps, e.Params.RoundTo, e.Params.TaxBps = 0, 0, 0
	q := Price(e, Explode(e))
	if q.PlatePrice != q.PlateCost || q.Tax != 0 {
		t.Errorf("price %d cost %d tax %d", q.PlatePrice, q.PlateCost, q.Tax)
	}
}

func TestValidate(t *testing.T) {
	if err := Sample(India).Validate(); err != nil {
		t.Errorf("India sample: %v", err)
	}
	if err := Sample(Philippines).Validate(); err != nil {
		t.Errorf("Philippines sample: %v", err)
	}
	e := handEvent()
	e.Name, e.Guests, e.Date = "", 0, "10/03/2027"
	e.Menu[0].TakePct = 0
	e.Menu[1].Unit = "kg"
	e.Menu[2].BatchMinutes = 10
	e.Params.MarginBps = 9500
	e.Params.Roles = e.Params.Roles[1:]
	err := e.Validate()
	if err == nil {
		t.Fatal("bad event accepted")
	}
	for _, want := range []string{"name", "date", "guests", "share of guests", "unit", "portions per batch", "margin", "cook"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, err)
		}
	}
	e = handEvent()
	e.Menu = nil
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "at least one dish") {
		t.Errorf("empty menu: %v", err)
	}
}

func TestBook(t *testing.T) {
	b := NewBook()
	late, early := handEvent(), handEvent()
	late.ID, early.ID, early.Date = "late", "early", "2027-01-01"
	if err := b.Put(late); err != nil {
		t.Fatal(err)
	}
	if err := b.Put(early); err != nil {
		t.Fatal(err)
	}
	if b.Events[0].ID != "early" {
		t.Errorf("not sorted by date")
	}
	late.Guests = 250
	if err := b.Put(late); err != nil || len(b.Events) != 2 {
		t.Fatalf("update: %v, %d events", err, len(b.Events))
	}
	if got, _ := b.Get("late"); got.Guests != 250 {
		t.Errorf("update lost")
	}
	bad := handEvent()
	bad.ID, bad.Guests = "bad", -1
	if err := b.Put(bad); err == nil || len(b.Events) != 2 {
		t.Errorf("invalid event stored")
	}
	if err := b.Put(Event{}); err == nil {
		t.Errorf("event without id stored")
	}
	if err := b.Delete("early"); err != nil || len(b.Events) != 1 {
		t.Errorf("delete")
	}
	if err := b.Delete("early"); err != ErrNotFound {
		t.Errorf("second delete = %v", err)
	}
	p := DefaultParams(Philippines)
	if err := b.SetDefaults(" Lola's Kitchen ", p); err != nil || b.Business != "Lola's Kitchen" || b.Defaults.TaxName != "VAT" {
		t.Errorf("defaults: %v", err)
	}
	p.KitchenMinutes = 0
	if err := b.SetDefaults("x", p); err == nil {
		t.Errorf("bad defaults accepted")
	}
}

func TestBulk(t *testing.T) {
	for in, want := range map[int64]string{0: "0 kg", 500: "0.5 kg", 1005: "1.005 kg", 42500: "42.5 kg", 3000: "3 kg"} {
		if got := bulk(in, Grams); got != want {
			t.Errorf("bulk(%d) = %q want %q", in, got, want)
		}
	}
}
