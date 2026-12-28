# fundingscope

Compare crypto funding rates between Hyperliquid and other exchanges, and find the best long and short pairs.

![The fundingscope page](docs/screenshot.png)
![The fundingscope page](docs/screenshot2.png)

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

### Views

| View | What it shows |
|---|---|
| **Live** | The rate right now, per hour |
| **8 Hours** to **3 Months** | Funding that was really paid |
| **Open interest** | How big each market is, in dollars |

### Gap

The difference between the other exchange and Hyperliquid (HL).

| Color | What earned funding |
|---|---|
| 🟢 Green | Long HL, short the other exchange |
| 🔴 Red | Short HL, long the other exchange |

**5/7 days** means that the gap was green on 5 of 7 days.

### Best trade

| On the page | What it means |
|---|---|
| **0.0173%** | Profit on a typical day, before fees |
| **short HL, long Gate** | What to open on each exchange |
| **82/90 days** | How often this direction earned |
| **0.13% fees, 8 days to earn back** | Days until opening and closing both sides is paid for |

> **Tip:** look at the days first, then at the profit. A big profit on a few days is often just luck.

### Price swing

How much the price moved in the last 30 days. Use it to choose your leverage.

| On the page | What it means |
|---|---|
| **6% per day** | Low to high on a typical day |
| **max rise +41%** | The worst case for a short |
| **max drop -28%** | The worst case for a long |

With 3x leverage, a move of about 33% against you closes the position.

### Simulate

Click **Simulate** to see what a trade would have earned if you had opened it at the start of the period and left it alone.

| | Two perps | Cash and carry |
|---|---|---|
| **What you hold** | Long and short on two exchanges | The real coin, and a short on HL |
| **What you earn** | The gap | The full HL funding |
| **What can be closed** | Both sides | Only the short |

Fees are included. It is a simple estimate: exchanges close positions a bit earlier, and price differences between them are not included.

### Size filter

With **$20M+**, you see only trades where both exchanges are at least that big. Smaller ones are gray and don't count.

### Good to know

- All times are in UTC, and today is not included.
- New payments appear about 2 hours after they are made.
- Fees are the standard ones without discounts. You can change them in [`fees.ts`](web/src/lib/fees.ts).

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