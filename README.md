# fundingscope

Compare crypto funding rates between Hyperliquid and other exchanges, and find the best long and short pairs.

![The fundingscope page](docs/screenshot.png)
![The fundingscope page](docs/screenshot2.png)

- **Exchanges:** Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- **Live rates** and **funding that was really paid** in the last 3 months
- **Stocks and commodities** next to the coins, for example NVDA and gold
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
| Teal | Long HL, short the other exchange |
| Amber | Short HL, long the other exchange |

A bigger gap has a stronger color. Each view has its own scale.

### Best trade

| On the page | What it means |
|---|---|
| **0.0173%** | Profit on a typical day, before fees |
| **short HL, long Gate** | What to open on each exchange |

**Live**, **8 Hours** and **Day** show the biggest gap here instead.

### Details

Click a row to open the details of a market. With the keyboard, press Enter on its name. Close them with Esc, the **Close** button or a second click on the row.

| In the details | What it means |
|---|---|
| **Days on this side: 82/90** | How often this direction earned |
| **To earn back: 8 days** | Days until the fees for opening and closing both sides are paid for |
| **Exchanges** | All exchanges, the best one first. Gray ones are below the size filter |

In the list, the days are for the side that earns on a typical day. The gap is the total, so it can have the other color after a few big days.

> **Tip:** look at the days first, then at the profit. A big profit on a few days is often just luck.

### Swing

How much the price moved in the last 30 days. Use it to choose your leverage. The table shows the typical day on wide screens, the details show the rest.

| On the page | What it means |
|---|---|
| **6%** | Low to high on a typical day |
| **Max rise +41%** | The worst case for a short |
| **Max drop -28%** | The worst case for a long |

With 3x leverage, a move of about 33% against you closes the position.

### Simulation

Open **Week**, **Month** or **3 Months** and click a row. Below the list, you see what the best trade would have earned if you had opened it at the start of the period and left it alone.

| | Two perps | Cash and carry |
|---|---|---|
| **What you hold** | Long and short on two exchanges | The real coin or asset, and a short on HL |
| **What you earn** | The gap | The full HL funding |
| **What can be closed** | Both sides | Only the short |

You can change the money, the leverage and the orders (maker or taker). Fees are included. It is a simple estimate: exchanges close positions a bit earlier, and price differences between them are not included.

### Stocks and commodities

The page also has 10 markets from Hyperliquid's xyz dex: GOLD, SILVER, CL (oil), NVDA, GOOGL, MU, SNDK, SKHX (SK Hynix), SPCX (SpaceX) and ANT (Anthropic). Use the filter **All, Crypto, Stocks, Commodities** to find them.

- They only follow a price. You don't own a stock or any gold.
- The real markets close at night and on weekends. Prices can jump when they open again.
- For cash and carry, the simulation adds the broker cost in dollars, which you can change: $0.70 to buy and sell.
- PAXG is a normal coin that follows gold, so it is under Crypto and Commodities.

### Size filter

With **$20M+**, you see only trades where both exchanges are at least that big. Smaller ones are gray and don't count.

### Good to know

- All times are in UTC, and today is not included.
- New payments appear about 2 hours after they are made.
- Fees are the standard ones without discounts. For stocks and commodities, the Binance fee is a promotion that can end at any time. You can change them in [`fees.ts`](web/src/lib/fees.ts).

## API

| Address | What it returns |
|---|---|
| `/api/funding` | Live rates per hour, open interest and price swing |
| `/api/history?period=week` | Paid funding. Periods: `8h`, `day`, `week`, `month`, `3months` |
| `/api/prices?coin=ENA&period=month` | Start price and daily highs and lows from Hyperliquid. Periods: `week`, `month`, `3months` |

Rates are fractions, so `0.0000125` means 0.00125%. Stocks and commodities have the prefix `xyz:`, for example `xyz:GOLD`.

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