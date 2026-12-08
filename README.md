# Catering Quote & BEO Builder

Enter the guests and the menu for an itemised per-plate quote, with your margin and a GST or VAT line. Then one click explodes the same event into a **Banquet Event Order**: prep sheet, stations, staffing and timeline.

It is part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/), free software for micro and small businesses in India and the Philippines. It is a single Go binary with no dependencies outside the standard library. It serves a small web interface on loopback and keeps everything in one local JSON file.

Explainer: <https://sreenivas-sadhu-prabhakara.github.io/catering-quote-beo-builder/>

## What it does

**Quote.** For each dish you give what one kg, litre or piece of the finished dish costs you to make, the portion one guest eats, and the share of guests who will take it. The tool:

- adds your overage to the guaranteed guests and rounds portions up;
- works out quantities and food cost per dish;
- builds the staffing plan and uses its wage cost as the labour line;
- adds the extras you fold into the plate (transport, hire, fuel);
- prices one plate at your target **margin on the selling price**, rounded up to your step (₹5, ₱5);
- bills the remaining extras as separate lines (live counters, carving stations);
- adds the tax line and works out the total, the advance on booking and the balance.

If you type in a price you have already quoted, the tool shows the margin and markup it leaves and warns you if it is below target, below cost, or if a dish has no cost entered.

**Banquet Event Order** from the same figures:

- **Prep sheet:** portions, quantity (kg / L / pc), batches, minutes, and advance-prep start time for each dish.
- **Stations:** minutes of work per station, the cooks it needs inside one cook's kitchen window, and the start time (rounded down to the quarter hour) to finish before dispatch.
- **Staffing:** cooks, helpers, servers by service style, captains and dishwashers, each with its ratio, call time and cost.
- **Timeline:** final headcount due, purchasing done, advance prep, station starts, van leaves, team on site, service, breakdown.

The quote and the BEO both print from the browser. The internal costing is left off the printed quote.

All money is held as integer minor units (paise / centavos) and all rates as basis points. No currency figure goes through a binary float.

## Who it's for

Caterers, banquet and event cooks, and tiffin units scaling to events, in India and the Philippines.

## The named rules it implements

| Rule | Instrument | How the tool treats it |
| --- | --- | --- |
| GST on catering services | Central Goods and Services Tax Act, 2017 (with the State / Integrated GST Acts) | Tax line named "GST". The default is 5%, the rate commonly applied to outdoor catering without input tax credit. It is an editable parameter labelled **check current rules**. |
| VAT on the sale of services, 12% | National Internal Revenue Code of 1997, s. 108, as amended | Tax line named "VAT", default 12%. Editable. |
| Percentage tax for non-VAT-registered sellers | National Internal Revenue Code of 1997, s. 116 | Not a default. Set the tax name and rate yourself if this is your registration; **check current rules**. |

There is no licensing hook. The tool does not track FSSAI registration or any permit.

## Install and run

With Go 1.25 or later:

```sh
go build -o catering-quote-beo-builder .
./catering-quote-beo-builder                 # http://127.0.0.1:8080/
./catering-quote-beo-builder -addr 127.0.0.1:8137 -data ~/catering.json
go test ./...
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on (loopback only by default). |
| `-data` | `./catering-quote-beo-builder-data.json` | The local data file. |

Load the India or Philippines sample to see a full event worked through. Then replace its figures with your own. Under **Working figures**, "Use these figures for new events" saves your ratios, wages, tax and timings as the default.

Code layout: `internal/beo` is the pure logic and its tests (`plan.go` for the BEO explosion, `quote.go` for pricing, `model.go` for validation). `server.go` and `store.go` are the JSON API and the atomic file store. `web/` is the embedded interface and `docs/` is the Pages explainer.

## Scope and accuracy

- **Tax rates are parameters, not assertions.** Confirm your GST rate, or your VAT or percentage-tax position, before quoting. The tax is added on top of the pre-tax subtotal and rounded half up to the paisa or centavo.
- **The costing works per dish, not per ingredient.** You give the cost of a kg, litre or piece of the finished dish. There is no recipe bill of materials and no shopping list broken down by ingredient.
- **Every ratio and duration is a convention** that you can edit: guests per server (buffet 25, plated 10, family 15), servers per captain 10, cooks per helper 2, guests per dishwasher 100, one cook's kitchen window of 360 minutes, and the timeline defaults. Cooks are counted per station. The kitchen schedule assumes stations work in parallel and finish together at dispatch.
- **Sample menus, costs and wages are made up** for illustration. They are not market rates.
- **Not handled:** Philippine senior citizen / PWD discounts (RA 9994, RA 10754), mixed-rate GST invoices, service charges, multi-day events, a menu split by veg / non-veg headcount (use the take-rate share instead), and multi-currency.
- **Privacy:** nothing leaves your machine. There are no outbound calls, no telemetry and no CDN. The data file is written with owner-only permissions and replaced atomically.

This is a costing and planning aid, not tax advice. MIT licensed.
