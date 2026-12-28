# fundingscope

Compare live crypto funding rates between Hyperliquid and other exchanges.

![The fundingscope page](docs/screenshot.png)

## Features

- Live rates from Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- The gap between Hyperliquid and each exchange, and the biggest gap for each coin
- Hourly, 8 hour, day, week and year view
- Search, sorting and favorites
- One program to run, with no API keys and no database

## Run

You need [Go](https://go.dev/dl/) 1.25 or newer and the LTS version of [Node.js](https://nodejs.org/).

```
git clone https://github.com/dev-dwr/fundingscope.git
cd fundingscope/web
npm ci
npm run build
cd ..
go run ./cmd/fundingscope
```

Open http://localhost:8080. The first rates take a few seconds to load.

To build a single program file that you can copy and run without Go or Node.js:

```
go build ./cmd/fundingscope
```

## How to read the page

- **Rate:** exchanges pay every 1, 4 or 8 hours, so each rate is first changed to an hourly rate. That makes them easy to compare.
- **Gap:** the other exchange's rate minus Hyperliquid's. Green means the other exchange is higher, red means Hyperliquid is higher.
- **8 hours, day, week and year:** the current hourly rate multiplied by the number of hours. This is an estimate, not past data.
- **`-`** means there is no rate for that coin.

## API

`GET /api/funding` returns the latest rates:

```json
{
  "updatedAt": "2026-12-27T22:09:21+01:00",
  "exchanges": ["Binance", "Bybit", "OKX", "Bitget", "Gate"],
  "rows": [
    {
      "coin": "BTC",
      "openInterestUsd": 2525362830.35,
      "hyperliquid": 0.0000125,
      "quotes": {
        "Binance": { "rate": 0.0000061225, "gap": -0.0000063775 }
      }
    }
  ]
}
```

Rates are hourly fractions, so `0.0000125` means 0.00125% per hour. `openInterestUsd` is the open interest on Hyperliquid.

The API answers with status 503 until the first rates are loaded.

## How it works

The server loads all rates every 30 seconds and keeps them in memory. Visitors read from memory, so more visitors don't cause more calls to the exchanges.

- If Hyperliquid fails, the last good rates stay on the page.
- If another exchange fails, the rest still show.

| Folder | What it does |
|---|---|
| `cmd/fundingscope` | Starts the program |
| `internal/exchange` | Gets the rates, one file per exchange |
| `internal/collector` | Loads all exchanges and keeps the latest rates |
| `internal/funding` | Rate and gap math |
| `internal/server` | The API and the web page |
| `web` | The page, made with Svelte and TypeScript |

## Development

Run the server and the page in two terminals:

```
go run ./cmd/fundingscope
```

```
cd web
npm run dev
```

Open http://localhost:5173. The page updates when you save a file.

Go needs `web/dist` to build, so run `npm run build` once first.

Run the checks:

```
go vet ./...
go test -race ./...
cd web
npm run check
```

The tests use sample data, so they don't call any exchange.

## Roadmap

- [x] Live rates from six exchanges
- [x] Web page
- [ ] History of real funding payments
- [ ] Open interest for the other exchanges
- [ ] Docker image and ready program files

## Note

This project is for information only. It is not financial advice. Funding rates change often, and the gap does not include fees, slippage or price differences between exchanges.

## License
[MIT](LICENSE)