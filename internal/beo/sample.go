package beo

// Sample returns a worked example event for a market, so an empty tool shows
// what it does. Every cost, portion and wage in it is a made-up sample figure
// for illustration, not a market rate: replace them with your own.
func Sample(m Market) Event {
	if m == Philippines {
		return Event{
			Name: "Debut — sample", Client: "Sample client", Venue: "Function hall",
			Date: "2027-02-13", Start: "18:00", Guests: 150, Style: Buffet,
			Params: DefaultParams(Philippines),
			Menu: []MenuItem{
				{Name: "Pancit canton", Course: "Main", Station: "Hot kitchen", Unit: Grams, Portion: 120, TakePct: 100, CostPerBulk: 18000, BatchPortions: 50, BatchMinutes: 40},
				{Name: "Lechon kawali", Course: "Main", Station: "Hot kitchen", Unit: Grams, Portion: 120, TakePct: 90, CostPerBulk: 42000, BatchPortions: 40, BatchMinutes: 60, LeadHours: 18, Notes: "boil and dry the day before"},
				{Name: "Chicken cordon bleu", Course: "Main", Station: "Hot kitchen", Unit: Pieces, Portion: 1, TakePct: 90, CostPerBulk: 6500, BatchPortions: 30, BatchMinutes: 35},
				{Name: "Lumpiang shanghai", Course: "Starter", Station: "Hot kitchen", Unit: Pieces, Portion: 4, TakePct: 100, CostPerBulk: 600, BatchPortions: 60, BatchMinutes: 25, LeadHours: 24, Notes: "roll and freeze the day before"},
				{Name: "Steamed rice", Course: "Rice", Station: "Rice & breads", Unit: Grams, Portion: 200, TakePct: 100, CostPerBulk: 6000, BatchPortions: 60, BatchMinutes: 30},
				{Name: "Buko pandan", Course: "Dessert", Station: "Sweets & pastry", Unit: Grams, Portion: 100, TakePct: 85, CostPerBulk: 16000, BatchPortions: 80, BatchMinutes: 30, LeadHours: 6},
				{Name: "Iced tea", Course: "Drink", Station: "Beverages", Unit: Millis, Portion: 350, TakePct: 100, CostPerBulk: 3000, BatchPortions: 100, BatchMinutes: 15},
			},
			Extras: []Extra{
				{Name: "Transport (van, two trips)", Cost: 350000, InPlate: true},
				{Name: "Chafing dishes, linen and tableware hire", Cost: 600000, InPlate: true},
				{Name: "Lechon belly carving station", Cost: 150000, Price: 300000},
			},
		}
	}
	return Event{
		Name: "Wedding reception — sample", Client: "Sample client", Venue: "Community hall",
		Date: "2027-01-24", Start: "19:30", Guests: 400, Style: Buffet,
		Params: DefaultParams(India),
		Menu: []MenuItem{
			{Name: "Paneer tikka", Course: "Starter", Station: "Tandoor / grill", Unit: Grams, Portion: 60, TakePct: 80, CostPerBulk: 42000, BatchPortions: 40, BatchMinutes: 25, LeadHours: 8, Notes: "marinate in the morning"},
			{Name: "Veg biryani", Course: "Main", Station: "Hot kitchen", Unit: Grams, Portion: 250, TakePct: 100, CostPerBulk: 14000, BatchPortions: 100, BatchMinutes: 75},
			{Name: "Dal makhani", Course: "Main", Station: "Hot kitchen", Unit: Grams, Portion: 150, TakePct: 90, CostPerBulk: 11000, BatchPortions: 120, BatchMinutes: 60, LeadHours: 16, Notes: "soak overnight"},
			{Name: "Butter naan", Course: "Bread", Station: "Tandoor / grill", Unit: Pieces, Portion: 2, TakePct: 85, CostPerBulk: 900, BatchPortions: 40, BatchMinutes: 20},
			{Name: "Jeera rice", Course: "Rice", Station: "Rice & breads", Unit: Grams, Portion: 150, TakePct: 70, CostPerBulk: 9000, BatchPortions: 100, BatchMinutes: 40},
			{Name: "Gulab jamun", Course: "Dessert", Station: "Sweets & pastry", Unit: Pieces, Portion: 2, TakePct: 90, CostPerBulk: 800, BatchPortions: 150, BatchMinutes: 45, LeadHours: 6},
			{Name: "Masala chaas", Course: "Drink", Station: "Beverages", Unit: Millis, Portion: 200, TakePct: 75, CostPerBulk: 4000, BatchPortions: 150, BatchMinutes: 15},
		},
		Extras: []Extra{
			{Name: "Transport (tempo, two trips)", Cost: 600000, InPlate: true},
			{Name: "Gas cylinders and fuel", Cost: 450000, InPlate: true},
			{Name: "Live chaat counter", Cost: 800000, Price: 1500000},
		},
	}
}
