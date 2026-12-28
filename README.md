# fundingscope

Compare live and past crypto funding rates between Hyperliquid and other exchanges.

![The fundingscope page](docs/screenshot.png)

## Features

- Live rates from Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- The gap between Hyperliquid and each exchange, and the biggest gap for each coin
- Funding that was really paid in the last 8 hours, day, week, month or 3 months
- The number of days when the gap was positive, for the week, month and 3 months
- The best trade for each coin on a typical day, long or short Hyperliquid
- Open interest on all six exchanges
- Search, sorting, favorites and a filter for small markets
- One program to run, with no API keys and no database server to set up

## Download and run

You don't need Go or Node.js for this. Get the file for your computer from the [latest release](https://github.com/dev-dwr/fundingscope/releases/latest):

| Computer | File |
|---|---|
| Mac with Apple chip | `fundingscope-macos-arm64` |
| Mac with Intel chip | `fundingscope-macos-amd64` |
| Linux, ARM | `fundingscope-linux-arm64` |
| Linux, Intel or AMD | `fundingscope-linux-amd64` |
| Windows, Intel or AMD | `fundingscope-windows-amd64.exe` |

Put it in a folder of its own and open a terminal there. On macOS and Linux, make the file executable once and start it, here for a Mac with Apple chip:

```
chmod +x fundingscope-macos-arm64
./fundingscope-macos-arm64
```

On Windows:

```
.\fundingscope-windows-amd64.exe
```

Open http://localhost:8080. Press Ctrl + C in the terminal to stop the program.

The program creates a `data` folder in the folder where you start it, and saves past payments there. Always start it from the same folder, or it begins again with an empty database.

**Warnings:** the files are not signed, so macOS and Windows may show a warning at the first start.

- macOS: open System Settings, then Privacy & Security, and click **Open Anyway**.
- Windows: click **More info**, then **Run anyway**.

To check that your download is complete and unchanged, put `checksums.txt` from the same release next to it. On macOS, run:

```
shasum -a 256 --ignore-missing -c checksums.txt
```

On Linux, use `sha256sum` instead of `shasum -a 256`. On Windows, run `Get-FileHash fundingscope-windows-amd64.exe` in PowerShell and compare the result with the line in `checksums.txt`.

## Run from the code

You need [Go](https://go.dev/dl/) 1.27.5 or newer and the LTS version of [Node.js](https://nodejs.org/).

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

The program listens on `localhost:8080`, so only your own computer can reach it. Use `-addr` to change that, for example `-addr localhost:9000`.

## Run with Docker

With [Docker](https://docs.docker.com/get-started/get-docker/) you don't need Go or Node.js. Start the published image, for Intel, AMD and ARM processors:

```
docker run -d --name fundingscope -p 127.0.0.1:8080:8080 -v fundingscope-data:/app/data ghcr.io/dev-dwr/fundingscope:latest
```

Open http://localhost:8080. The `127.0.0.1` in the command means that only your own computer can open the page.

The payments are saved in the volume `fundingscope-data`. They stay there when you stop, restart or remove the container. This is not the `data` folder of the project, so the first start loads the last 90 days again.

```
docker logs fundingscope
docker stop fundingscope
docker start fundingscope
```

To update, get the new image and remove the old container. Then use the same `docker run` command again:

```
docker pull ghcr.io/dev-dwr/fundingscope:latest
docker rm -f fundingscope
```

Instead of `latest` you can use a version, for example `1.0.0` for release `v1.0.0`. The backtest is not in the image.

To build the image yourself, run this in the main folder. Then use `fundingscope` instead of `ghcr.io/dev-dwr/fundingscope:latest` in the `docker run` command:

```
docker build -t fundingscope .
```

## How to read the page

- **Live:** the current rate per hour. Exchanges pay every 1, 4 or 8 hours, so each rate is first changed to an hourly rate. That makes them easy to compare. It can still change before it is paid.
- **8 Hours, Day, Week, Month and 3 Months:** the total of all payments that were really made in that time, in percent. Fees are not included.
- **8 Hours:** the last full block of 8 hours. Blocks end at 00:00, 08:00 and 16:00 UTC, so all 1, 4 and 8 hour payments fit in one.
- **Day, Week, Month and 3 Months:** the last 1, 7, 30 and 90 full UTC days. Today is not included.
- **New payments:** they need some time to be saved, so a block or day is used only when it ended at least 2 hours ago. Until then you see the one before it. The note below the table shows the exact time.
- **Gap:** the other exchange's rate minus Hyperliquid's. Green means the other exchange is higher, red means Hyperliquid is higher.
- **Gap in the paid views:** a positive (green) gap means that long Hyperliquid and short the other exchange earned funding. The gap uses only the days that both exchanges have, so it can differ from the two totals.
- **"5/7 days" under a gap:** the gap was positive on 5 of the 7 days that both exchanges have.
- **Best trade:** the exchange and direction that earned the most funding on a typical day. For each exchange, the page puts the daily gaps in order and takes the middle one (the median), so one very big day changes it very little. The column shows the exchange with the value furthest from zero:
  - Above zero: long Hyperliquid (HL), short the other exchange.
  - Below zero: short Hyperliquid, long the other exchange.

  The profit is always shown as a positive number, in percent per day, before fees. For example, with +0.05% on Binance and -0.06% on Gate, it shows 0.0600% and "short HL, long Gate". Below it, "35/45 days" means that the gap was on the side of this trade on 35 of the 45 shared days. Days with no gap count for neither side. Click the column name to put the best coins first, and check the days: a coin with only a few shared days tells you little. A `-` means there is no data, no typical gap, or no exchange with enough open interest.
- **"0.13% fees, 8 days to earn back" under Best trade:** the fees for all four orders, opening and closing on both exchanges, and how many typical days it takes to earn them back. The days are the fees divided by the typical daily profit, rounded up. They do not depend on leverage, because fees and funding both grow with the size of the position. The fees do not change the sorting or which exchange is picked.
- **Maker in, taker out, Maker in and out, and Taker in and out:** which fees to use, in Week, Month and 3 Months. "In" is opening the trade and "out" is closing it, on both exchanges. **Maker in, taker out** is the default: Hyperliquid maker + other maker + Hyperliquid taker + other taker. The other two are 2 × (Hyperliquid fee + fee of the other exchange). Your browser remembers your choice. These are standard fees without discounts, as of 28 December 2026, and they can change. Price differences and slippage are not included.

  | Exchange | Maker | Taker |
  | --- | --- | --- |
  | Hyperliquid | 0.015% | 0.045% |
  | Binance, OKX, Gate | 0.02% | 0.05% |
  | Bybit | 0.02% | 0.055% |
  | Bitget | 0.02% | 0.06% |

- **"3 days" under a Hyperliquid total:** there are only 3 days of payments for that coin.
- **Days** and **Best trade** are only shown for Week, Month and 3 Months.
- **`-`** means there is no data for that coin.
- **Open interest:** the current value of all open positions on each exchange, in US dollars. Every long has a short, and we count only one side, so the numbers of all exchanges can be compared. Binance values take a few minutes to load after the start.
- **Any size, $1M+, $5M+ and $20M+:** the minimum open interest. Small markets are harder to trade, and a trade needs two exchanges, so the filter checks both sides. A coin is shown only when Hyperliquid and at least one other exchange have at least that much. If another exchange has less, or its open interest is unknown, its cell is dimmed. Dimmed cells don't count in **Biggest gap** and **Best trade**, and they go last when you sort by that exchange. The filter uses the current open interest in all views. **Any size** shows everything. Your browser remembers your choice.

## Backtest

The backtest tests a simple idea with the saved payments: open one long and one short, leave them, and earn funding. Start the program, wait until it has loaded its history and the open interest, and then run this from the main folder:

```
go run ./cmd/backtest
```

The only flag is `-cost`, the cost in percent for opening and closing both sides together. The default is `0.20`.

**The rule:** a pair is one coin on one exchange, compared with Hyperliquid (HL). All full UTC days are split into two halves. If the number of days is odd, the second half gets the extra day. The daily gaps (the other rate minus Hyperliquid's) of the first half are added up:

- Above zero: long Hyperliquid, short the other exchange.
- Below zero: short Hyperliquid, long the other exchange.

This direction is held for the whole second half and never changes. The cost is paid once.

Pairs with missing days are skipped, and so are pairs with less than $20M open interest on either side. Open interest comes from the running program, so it is today's value, not the value of the past days.

**The table** shows the 10 pairs that earned the most in the first half. Each coin is shown once, with its best exchange in the first half.

- **First half:** the result before costs. The direction was picked from these same days, so it is always positive. Only the second half is a real test.
- **Second half after costs:** the result of holding that direction, minus the cost.
- **Days with a profit:** `32/45` means that 32 of the 45 days in the second half earned funding, before costs.

Results are in percent of the size of one side. Price differences, slippage and liquidations are not included. This is one test on a short time, so it is a first hint, not proof. Coins that were removed from an exchange are missing, which can make the results look better than they were.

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
        "Binance": { "rate": 0.0000061225, "gap": -0.0000063775, "openInterestUsd": 5746656546.79 }
      }
    }
  ]
}
```

Rates are hourly fractions, so `0.0000125` means 0.00125% per hour. `openInterestUsd` is the open interest in US dollars, one side only: in a row it is for Hyperliquid, and in a quote for that exchange. A quote leaves it out when it is unknown.

The API answers with status 503 until the first rates are loaded.

`GET /api/history?period=week` returns the funding that was really paid in a period. Other values of `period` get status 400.

| `period` | Time |
|---|---|
| `8h` | The last full block of 8 hours, ending at 00:00, 08:00 or 16:00 UTC |
| `day` | The last full UTC day |
| `week` | The last 7 full UTC days |
| `month` | The last 30 full UTC days |
| `3months` | The last 90 full UTC days |

A block or day is used only when it ended at least 2 hours ago.

```json
{
  "period": "week",
  "from": "2026-12-21T00:00:00Z",
  "to": "2026-12-28T00:00:00Z",
  "exchanges": ["Binance", "Bybit", "OKX", "Bitget", "Gate"],
  "rows": [
    {
      "coin": "BTC",
      "hyperliquid": 0.0012,
      "days": 7,
      "quotes": {
        "Binance": { "rate": 0.0015, "gap": 0.0003, "typicalGap": 0.00004, "positiveDays": 5, "negativeDays": 1, "days": 7 }
      }
    }
  ]
}
```

Rates and gaps are fractions for the whole time, not hourly, so `0.0012` means 0.12% in that week. `from` and `to` are the start and end of the period. In a quote, `days` counts the days that both exchanges have, `positiveDays` counts those with a positive gap, and `negativeDays` those with a negative gap. A day with no gap is in neither count. `typicalGap` is the median of the daily gaps on those shared days, so it is a fraction for one day.

`rows` is empty until the first payments are saved.

## How it works

The server loads all live rates every 30 seconds and keeps them in memory. Visitors read from memory, so more visitors don't cause more calls to the exchanges.

- If Hyperliquid fails, the last good rates stay on the page.
- If another exchange fails, the rest still show.
- If only the open interest of an exchange fails, its rates still show.
- Binance sends open interest for one contract per call. The server loads it in the background every 5 minutes, only for coins on Hyperliquid, so the live rates never wait for it. After an error it keeps the old values.

Past payments are saved in a SQLite file, `data/funding.db`. The server looks for new payments every hour and loads only the missing ones. Past totals stay in memory for 5 minutes.

| Folder | What it does |
|---|---|
| `cmd/fundingscope` | Starts the program |
| `cmd/backtest` | Runs the backtest in the terminal |
| `internal/exchange` | Gets the rates, one file per exchange |
| `internal/collector` | Loads all exchanges and keeps the latest rates |
| `internal/funding` | Rate and gap math |
| `internal/store` | Saves past payments in the SQLite file |
| `internal/history` | Loads missing payments and adds them up for the past views |
| `internal/backtest` | Picks a direction in the first half of the days and tests it in the second |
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
- [x] Paid funding for 8 hours, day, week, month and 3 months
- [x] Open interest for the other exchanges
- [x] Dockerfile to build and run it with Docker
- [x] Published Docker image and ready program files

## Note

This project is for information only. It is not financial advice. Funding rates change often, and the gap does not include fees, slippage or price differences between exchanges.

## License
[MIT](LICENSE)