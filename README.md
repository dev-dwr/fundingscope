# fundingscope

Compare live and past crypto funding rates between Hyperliquid and other exchanges.

![The fundingscope page](docs/screenshot.png)

## Features

- Live rates from Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- The gap between Hyperliquid and each exchange, and the biggest gap for each coin
- Hourly, 8 hour, day, week and year view
- Funding that was really paid in the past 7 or 30 days, with the number of days when the gap was positive
- Search, sorting and favorites
- One program to run, with no API keys and no database server to set up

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

Always start the program from the main folder. It saves past payments in `data/funding.db`, and that path starts at the folder you run it from. The first start loads the last 90 days in the background, which takes about an hour. Live rates work during that time, and the past views fill up step by step.

To build a single program file that you can copy and run without Go or Node.js:

```
go build ./cmd/fundingscope
```

## How to read the page

- **Rate:** exchanges pay every 1, 4 or 8 hours, so each rate is first changed to an hourly rate. That makes them easy to compare.
- **Gap:** the other exchange's rate minus Hyperliquid's. Green means the other exchange is higher, red means Hyperliquid is higher.
- **8 hours, day, week and year:** the current hourly rate multiplied by the number of hours. This is an estimate, not past data.
- **Past 7 days and past 30 days:** the total of all payments that were really made, in percent. Only full UTC days count, so today is not included. Fees are not included.
- **Gap in the past views:** a positive (green) gap means that long Hyperliquid and short the other exchange earned funding. The gap uses only the days that both exchanges have, so it can differ from the two totals.
- **"5/7 days":** the gap was positive on 5 of the 7 days that both exchanges have.
- **"3 days" under a Hyperliquid total:** there are only 3 days of payments for that coin.
- **`-`** means there is no data for that coin.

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

`GET /api/history?days=7` returns the funding paid in the last 7 full UTC days. `days` must be 7 or 30, other values get status 400.

```json
{
  "days": 7,
  "from": "2026-12-20T00:00:00Z",
  "to": "2026-12-27T00:00:00Z",
  "exchanges": ["Binance", "Bybit", "OKX", "Bitget", "Gate"],
  "rows": [
    {
      "coin": "BTC",
      "hyperliquid": 0.0012,
      "days": 7,
      "quotes": {
        "Binance": { "rate": 0.0015, "gap": 0.0003, "positiveDays": 5, "days": 7 }
      }
    }
  ]
}
```

Rates and gaps are fractions for the whole time, not hourly, so `0.0012` means 0.12% in 7 days. `to` is the midnight after the last day. In a quote, `days` counts the days that both exchanges have, and `positiveDays` counts those with a positive gap.

`rows` is empty until the first payments are saved.

## How it works

The server loads all live rates every 30 seconds and keeps them in memory. Visitors read from memory, so more visitors don't cause more calls to the exchanges.

- If Hyperliquid fails, the last good rates stay on the page.
- If another exchange fails, the rest still show.

Past payments are saved in a SQLite file, `data/funding.db`. The server looks for new payments every hour and loads only the missing ones. Past totals stay in memory for 5 minutes.

| Folder | What it does |
|---|---|
| `cmd/fundingscope` | Starts the program |
| `internal/exchange` | Gets the rates, one file per exchange |
| `internal/collector` | Loads all exchanges and keeps the latest rates |
| `internal/funding` | Rate and gap math |
| `internal/store` | Saves past payments in the SQLite file |
| `internal/history` | Loads missing payments and adds them up for the past views |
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
- [x] History of real funding payments
- [ ] Open interest for the other exchanges
- [ ] Docker image and ready program files

## Note

This project is for information only. It is not financial advice. Funding rates change often, and the gap does not include fees, slippage or price differences between exchanges.

## License
[MIT](LICENSE)