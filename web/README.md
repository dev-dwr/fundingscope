# fundingscope web page

The page of [fundingscope](../README.md), made with [Svelte](https://svelte.dev/) and TypeScript.

## Start

You need [Node.js](https://nodejs.org/) LTS and [Go](https://go.dev/dl/).

**1. Install and build the page once:**

```
cd web
npm ci
npm run build
```

**2. Start the Go server** from the main folder. The page gets its data from it:

```
go run ./cmd/fundingscope
```

**3. Start the page** in a second terminal:

```
cd web
npm run dev
```

Open http://localhost:5173. The page updates when you save a file.

## Commands

| Command | What it does |
|---|---|
| `npm run dev` | Starts the page for development |
| `npm run check` | Looks for type errors |
| `npm test` | Tests the simulation, the fees, the filter, the search, the colors, the sorting, the list of exchanges and when the history is loaded again |
| `npm run build` | Builds the finished page into `dist` |

The Go program contains the files from `dist`. After a change, run `npm run build` and start Go again to see it on http://localhost:8080.

## Files

| File | What it does |
|---|---|
| `src/App.svelte` | The page: views, search, filters and which details are open |
| `src/lib/FundingTable.svelte` | The table with sorting, stars and rows to open |
| `src/lib/Details.svelte` | The details of one market: facts, price swing, all exchanges and the simulation |
| `src/lib/funding.ts` | Loads the data, sorts it and formats numbers |
| `src/lib/Simulation.svelte` | The simulation inside the details, with the fee choice |
| `src/lib/simulation.ts` | The math of the simulation |
| `src/lib/fees.ts` | The fees of each exchange, the broker cost, the days to earn them back and the saved fee type |
| `src/lib/favorites.ts` | Saves your stars in the browser |
| `src/lib/markets.ts` | Stocks and commodities: names and the saved filter |
| `src/lib/minOpenInterest.ts` | Saves the size filter in the browser |
| `src/lib/*.test.ts` | The tests, named after the file they test. `markets.test.ts` also tests the fees and the search |
| `src/app.css` | Colors and fonts |
| `vite.config.ts` | Sends `/api` calls to the Go server |
| `embed.go` | Puts the finished page into the Go program |

## Common changes

- **Change a fee:** edit the table in `src/lib/fees.ts`, and update the date above the fees you changed. Standard fees, stocks and commodities, and the broker cost each have their own date.
- **Change a color:** edit the values at the top of `src/app.css`. Amber and teal are only for the direction, green and red only for profit, loss and warnings.
- **Change how strong the colors in the table are:** edit `strongGap` of each view in `src/lib/funding.ts`.
- **Add an exchange:** add it in Go first, then its name in `src/lib/funding.ts` and its fees in `src/lib/fees.ts`. If it has other fees for stocks and commodities, add them there too, and use them in `otherFees`.
- **Add a stock or commodity:** add it in [xyz.go](../internal/exchange/xyz.go). For a commodity, also add it to `COMMODITIES` in `src/lib/markets.ts`, or the page shows it as a stock. Check its fees in `src/lib/fees.ts`.