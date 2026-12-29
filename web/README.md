# The web page

The page of [fundingscope](../README.md), made with [Svelte](https://svelte.dev/) and TypeScript. It has no other packages in the finished page.

## Start

You need [Node.js](https://nodejs.org/) LTS and [Go](https://go.dev/dl/).

**1. Build the page once:**

```
cd web
npm ci
npm run build
```

**2. Start the server** from the main folder:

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
| `npm test` | Tests the math |
| `npm run build` | Builds the finished page into `dist` |

The Go program contains the files from `dist`. To see a change on http://localhost:8080, run `npm run build` and start Go again.

## How it fits together

```
App.svelte                 views, search, filters, loads the data
├── FundingTable.svelte    the table, sorting and stars
└── Details.svelte         the details of one market
    └── Simulation.svelte  money, leverage and results
```

| Folder in `src` | What is in it |
|---|---|
| `components` | The Svelte files, except `App.svelte` |
| `lib` | The TypeScript files, except `main.ts` |
| `tests` | The tests. They are not part of the finished page |

`App.svelte`, `main.ts` and `app.css` are directly in `src`.

The math is in plain TypeScript files in `src/lib`, without any page code. That makes it easy to test.

| File in `src/lib` | What it does |
|---|---|
| `funding.ts` | Loads the data, finds the best trade, sorts and formats |
| `priceDifference.ts` | Compares the prices of both sides of a trade |
| `simulation.ts` | Calculates profits, and when a position is closed |
| `fees.ts` | The fees of each exchange and the broker |
| `markets.ts` | Stocks and commodities: their names and the saved filter |
| `favorites.ts`, `minOpenInterest.ts` | Save your choices in the browser |

## Design rules

- **Amber** means short Hyperliquid, **teal** means long Hyperliquid. Use them for nothing else.
- **Green and red** are only for profit, loss and warnings.
- One number per cell. Everything else belongs in the details.
- Numbers use a monospace font, so they line up.
- Everything must work with the keyboard.

## Common changes

| I want to | Change |
|---|---|
| Update a fee | The table in `src/lib/fees.ts`, and its date |
| Change a color | The values at the top of `src/app.css` |
| Make the cell colors stronger or weaker | `strongGap` in `src/lib/funding.ts` |
| Add an exchange | Go first, then its name in `src/lib/funding.ts` and its fees in `src/lib/fees.ts` |