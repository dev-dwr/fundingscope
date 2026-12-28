# fundingscope

Compare crypto funding rates between Hyperliquid and other exchanges, and find the best long and short pairs.

![The fundingscope page](docs/screenshot.png)

- **Exchanges:** Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- **Live rates** and **funding that was really paid** in the last 3 months
- **Best trade** for each coin, with fees and the days to earn them back
- **Open interest**, with a filter to hide small markets
- No API keys needed

## Start

### Download

1. Get the file for your computer from the [latest release](https://github.com/dev-dwr/fundingscope/releases/latest).
2. Put it in its own folder and open a terminal there.
3. Start it. On a Mac with an Apple chip:

```
chmod +x fundingscope-macos-arm64
./fundingscope-macos-arm64
```

On Windows:

```
.\fundingscope-windows-amd64.exe
```

4. Open http://localhost:8080

The files are not signed, so you may see a warning at the first start. On macOS, go to System Settings, Privacy & Security, and click **Open Anyway**. On Windows, click **More info**, then **Run anyway**.

### Docker

```
docker run -p 127.0.0.1:8080:8080 -v fundingscope-data:/app/data ghcr.io/dev-dwr/fundingscope:latest
```

### From the code

You need [Go](https://go.dev/dl/) 1.27.5 or newer and [Node.js](https://nodejs.org/) LTS.

```
git clone https://github.com/dev-dwr/fundingscope.git
cd fundingscope/web
npm ci
npm run build
cd ..
go run ./cmd/fundingscope
```

## How to read the page

| View | What it shows |
|---|---|
| **Live** | The current rate per hour. It can still change before it is paid |
| **8 Hours, Day, Week, Month, 3 Months** | Funding that was really paid, in percent |
| **Open interest** | The value of all open positions, one side only |

All times are in UTC, and only full days count. New payments appear after about 2 hours.

**Gap** is the other exchange's rate minus Hyperliquid's:

- **Green:** the other exchange is higher. Long Hyperliquid and short the other one earns funding.
- **Red:** Hyperliquid is higher. Short Hyperliquid and long the other one earns funding.

"5/7 days" below a gap means that it was green on 5 of 7 days.

**Best trade** shows which side to take on which exchange. For example:

```
0.0173%
short HL, long Gate
82/90 days
0.13% fees, 8 days to earn back
```

- You earn 0.0173% on a typical day (the median), before fees.
- This direction earned on 82 of the last 90 days.
- After 8 typical days, you have earned back the fees for opening and closing both sides.

Look at the days first, and then at the profit. A big profit on a few days is often just luck.

**Price swing** shows how much the price moves. It is always the last 30 full days, also in Week and 3 Months.
"6% per day" is the move from low to high on a typical day (the median).
"max rise" and "max drop" are the biggest moves from one day to a later day.

**Simulate**, in the best trade cell, shows what would have happened if you had opened this trade at the start of the period and left it alone.

- Half of your money goes to each exchange. The position on each side is that half times the leverage.
- The profit is the funding that was paid, minus the fees.
- A side is closed when the price moves 100% / leverage against it, for example 20% with leverage 5. Prices are daily highs and lows from Hyperliquid.
- It is a simple estimate. Exchanges close positions earlier than this, and no money is moved between the exchanges.
- **Cash and carry** buys the real coin (spot) and shorts the same amount, both on Hyperliquid, so it earns Hyperliquid's funding.
- Its position is your money × leverage / (leverage + 1). Only the short uses leverage and can be closed.
- Its fees are Hyperliquid's standard perp and spot fees, with the chosen fee option.

**Size filter:** with $20M+, you see only trades where both exchanges have at least $20M of open interest. Cells below that are gray and don't count.

### Fees

| Exchange | Maker | Taker |
|---|---|---|
| Hyperliquid | 0.015% | 0.045% |
| Hyperliquid spot | 0.04% | 0.07% |
| Binance, OKX, Gate | 0.02% | 0.05% |
| Bybit | 0.02% | 0.055% |
| Bitget | 0.02% | 0.06% |

These are standard fees without discounts, from 28 December 2026.

## API

| Address | What it returns |
|---|---|
| `/api/funding` | Live rates per hour, open interest and price swing |
| `/api/history?period=week` | Paid funding. Periods: `8h`, `day`, `week`, `month`, `3months` |
| `/api/prices?coin=ENA&period=month` | Start price and daily highs and lows from Hyperliquid. Periods: `week`, `month`, `3months` |

Rates are fractions, so `0.0000125` means 0.00125%.

## Development

Run these in two terminals, and open http://localhost:5173:

```
go run ./cmd/fundingscope
```

```
cd web
npm run dev
```

Run the checks:

```
go vet ./...
go test -race ./...
cd web
npm run check
npm test
```

| Folder | What it does |
|---|---|
| `cmd/fundingscope` | Starts the program |
| `internal/exchange` | Gets the data, one file per exchange |
| `internal/collector` | Keeps the latest rates in memory |
| `internal/history`, `internal/store` | Load past payments and save them in SQLite |
| `internal/swing` | Loads daily prices and calculates the price swing |
| `internal/prices` | Loads the daily prices for the simulation |
| `internal/server` | The web page and the API |
| `web` | The page, made with Svelte |

## Note

For information only, not financial advice. Funding rates change often. Price differences between exchanges, slippage and liquidations are not included.

## License

[MIT](LICENSE)