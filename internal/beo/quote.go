package beo

// QuoteLine is one line a client sees on the quote.
type QuoteLine struct {
	Label  string `json:"label"`
	Qty    int64  `json:"qty"`
	Rate   Money  `json:"rate"`
	Amount Money  `json:"amount"`
}

// CostLine is one line of the caterer's own costing, which the client never sees.
type CostLine struct {
	Label    string `json:"label"`
	Amount   Money  `json:"amount"`
	PerPlate Money  `json:"perPlate"`
}

// Quote is the priced event: the client-facing lines, the caterer's costing
// behind them, and the margin that is left.
type Quote struct {
	Market   Market      `json:"market"`
	Guests   int64       `json:"guests"`
	Lines    []QuoteLine `json:"lines"`
	Subtotal Money       `json:"subtotal"`
	TaxName  string      `json:"taxName"`
	TaxRate  string      `json:"taxRate"`
	Tax      Money       `json:"tax"`
	Total    Money       `json:"total"`
	Advance  Money       `json:"advance"`
	Balance  Money       `json:"balance"`

	Costing []CostLine `json:"costing"`
	// PlateCost is the full cost of one guaranteed plate: food, labour and
	// the extras folded into the plate.
	PlateCost Money `json:"plateCost"`
	// SuggestedPrice is the plate price that earns the target margin, rounded
	// up to the rounding step. PlatePrice is the one actually quoted.
	SuggestedPrice Money `json:"suggestedPrice"`
	PlatePrice     Money `json:"platePrice"`
	Overridden     bool  `json:"overridden"`
	TotalCost      Money `json:"totalCost"`
	Profit         Money `json:"profit"`
	// MarginBps is profit over the pre-tax subtotal, and MarkupBps profit over cost.
	MarginBps int64 `json:"marginBps"`
	MarkupBps int64 `json:"markupBps"`
	// Warnings are things the caterer should look at before sending it.
	Warnings []string `json:"warnings"`
}

// Price costs and prices a validated event. It uses the BEO's food and labour
// figures, so the quote and the kitchen plan can never disagree about how many
// cooks or how much paneer the job takes.
func Price(e Event, b BEO) Quote {
	p := e.Params
	q := Quote{Market: p.Market, Guests: e.Guests, TaxName: p.TaxName, TaxRate: FormatPercent(p.TaxBps), Warnings: []string{}}
	g := e.Guests

	var inPlate, extrasCost Money
	var separate []Extra
	for _, x := range e.Extras {
		extrasCost += x.Cost
		if x.InPlate {
			inPlate += x.Cost
		} else {
			separate = append(separate, x)
		}
	}
	plateBase := b.FoodCost + b.LabourCost + inPlate
	q.Costing = []CostLine{
		{"Food (incl. " + FormatPercent(p.OverageBps) + " overage)", b.FoodCost, perPlate(b.FoodCost, g)},
		{"Staff (" + itoa(b.StaffTotal) + " people)", b.LabourCost, perPlate(b.LabourCost, g)},
	}
	if inPlate > 0 {
		q.Costing = append(q.Costing, CostLine{"Extras in the plate price", inPlate, perPlate(inPlate, g)})
	}
	q.PlateCost = perPlate(plateBase, g)

	// Margin on selling price: price = cost / (1 - margin), then up to the step.
	price := Money(mulDivCeil(int64(q.PlateCost), 10000, 10000-p.MarginBps))
	if p.RoundTo > 0 {
		price = Money(ceilDiv(int64(price), int64(p.RoundTo))) * p.RoundTo
	}
	q.SuggestedPrice = price
	q.PlatePrice = price
	if e.PlatePrice > 0 {
		q.PlatePrice, q.Overridden = e.PlatePrice, true
	}

	q.Lines = append(q.Lines, QuoteLine{Label: "Menu per plate (" + string(e.Style) + ")", Qty: g, Rate: q.PlatePrice, Amount: q.PlatePrice * Money(g)})
	for _, x := range separate {
		q.Lines = append(q.Lines, QuoteLine{Label: x.Name, Qty: 1, Rate: x.Price, Amount: x.Price})
		q.Costing = append(q.Costing, CostLine{x.Name + " (billed separately)", x.Cost, 0})
	}
	for _, l := range q.Lines {
		q.Subtotal += l.Amount
	}
	q.Tax = Money(mulDivRound(int64(q.Subtotal), p.TaxBps, 10000))
	q.Total = q.Subtotal + q.Tax
	q.Advance = Money(mulDivRound(int64(q.Total), p.AdvanceBps, 10000))
	q.Balance = q.Total - q.Advance

	q.TotalCost = b.FoodCost + b.LabourCost + extrasCost
	q.Profit = q.Subtotal - q.TotalCost
	if q.Subtotal > 0 {
		q.MarginBps = signedDiv(int64(q.Profit)*10000, int64(q.Subtotal))
	}
	if q.TotalCost > 0 {
		q.MarkupBps = signedDiv(int64(q.Profit)*10000, int64(q.TotalCost))
	}

	if q.Profit < 0 {
		q.Warnings = append(q.Warnings, "this quote loses money: the price is below the cost")
	} else if q.Overridden && q.PlatePrice < q.SuggestedPrice {
		q.Warnings = append(q.Warnings, "the quoted plate price is below the price that earns your target margin of "+FormatPercent(p.MarginBps))
	}
	for _, x := range separate {
		if x.Price < x.Cost {
			q.Warnings = append(q.Warnings, x.Name+" is billed for less than it costs")
		}
	}
	for _, l := range b.Prep {
		if l.Cost == 0 {
			q.Warnings = append(q.Warnings, l.Name+" has no cost entered, so it is free in this quote")
		}
	}
	return q
}

// perPlate spreads an amount over the guaranteed guests, rounding up so the
// per-plate figure never understates the cost.
func perPlate(total Money, guests int64) Money { return Money(ceilDiv(int64(total), guests)) }

// signedDiv divides rounding half away from zero.
func signedDiv(a, b int64) int64 {
	if a < 0 {
		return -((-a + b/2) / b)
	}
	return (a + b/2) / b
}
