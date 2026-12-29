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
| `npm test` | Tests the math of the simulation, the fees and the filter |
| `npm run build` | Builds the finished page into `dist` |

The Go program contains the files from `dist`. After a change, run `npm run build` and start Go again to see it on http://localhost:8080.

## Files

| File | What it does |
|---|---|
| `src/App.svelte` | The page: views, search and filters |
| `src/lib/FundingTable.svelte` | The table with sorting and stars |
| `src/lib/funding.ts` | Loads the data, sorts it and formats numbers |
| `src/lib/Simulation.svelte` | The simulation panel |
| `src/lib/simulation.ts` | The math of the simulation, with tests in `simulation.test.ts` |
| `src/lib/fees.ts` | The fees of each exchange and the days to earn them back |
| `src/lib/favorites.ts` | Saves your stars in the browser |
| `src/lib/markets.ts` | Stocks and commodities: names and the saved filter |
| `src/lib/minOpenInterest.ts` | Saves the size filter in the browser |
| `src/app.css` | Colors and fonts |
| `vite.config.ts` | Sends `/api` calls to the Go server |
| `embed.go` | Puts the finished page into the Go program |

## Common changes

- **Change a fee:** edit the table in `src/lib/fees.ts`, and update its date.
- **Change a color:** edit the values at the top of `src/app.css`.
- **Add an exchange:** add it in Go first, then its name in `src/lib/funding.ts` and its fees in `src/lib/fees.ts`.