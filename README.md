# fundingscope

See which funding trades really pay. Crypto, stocks and gold on Hyperliquid and five other exchanges.

![The table with the best trades and the details of a market](docs/ss1.png)

- **Six exchanges:** Hyperliquid, Binance, Bybit, OKX, Bitget and Gate
- **Real payments** of the last 3 months, not only the rate right now
- **Best trade** for each market, with fees and the days to earn them back
- **Simulation** with your money and leverage: what you would have earned, and if you would have been closed
- **Stocks and commodities** like NVIDIA, gold and oil
- **Runs on your computer.** No account and no API keys

## Start

Choose one of three ways, and then open http://localhost:8080.

### 1. Download

Get the file for your computer from the [latest release](https://github.com/dev-dwr/fundingscope/releases/latest), put it in its own folder, and start it there.

Mac with an Apple chip:

```
chmod +x fundingscope-macos-arm64
./fundingscope-macos-arm64
```

Windows:

```
.\fundingscope-windows-amd64.exe
```

The files are not signed, so you may see a warning the first time:

- **macOS:** System Settings, Privacy & Security, **Open Anyway**
- **Windows:** **More info**, **Run anyway**

### 2. Docker

```
docker run -p 127.0.0.1:8080:8080 -v fundingscope-data:/app/data ghcr.io/dev-dwr/fundingscope:latest
```

### 3. From the code

You need [Go](https://go.dev/dl/) 1.27.5 or newer and [Node.js](https://nodejs.org/) LTS.

```
git clone https://github.com/dev-dwr/fundingscope.git
cd fundingscope/web
npm ci
npm run build
cd ..
go run ./cmd/fundingscope
```

### The first start

| What | Ready after |
|---|---|
| Live rates | A few seconds |
| Price swings | About 30 minutes, big markets first |
| History of 90 days | About 1 hour |

You can use the page during that time. The history is saved in a `data` folder, so always start the program from the same folder.

## How to use it

1. Choose **3 Months** and **$20M+**, to see only big markets.
2. Look at **Best trade**. The best one is at the top.
3. Click a market to open its details.
4. Check the days first, then the profit. Many good days are better than a few lucky ones.
5. Enter your money and leverage in the simulation.

![Details and simulation](docs/ss2.png)

### Colors

| Color | The trade that earned funding |
|---|---|
| **Amber** | Short Hyperliquid (HL), long the other exchange |
| **Teal** | Long Hyperliquid (HL), short the other exchange |

A stronger color means a bigger gap between the two exchanges.

### Views

| View | What it shows |
|---|---|
| **Live** | The rate right now, per hour |
| **8 Hours** to **3 Months** | Funding that was really paid |
| **Open interest** | How big each market is, in dollars |

### Words in the details

| Word | What it means |
|---|---|
| **Typical day** | The middle value of all days, so a few wild days don't change it much |
| **Days on this side** | How often this trade earned |
| **To earn back** | Days until the fees for opening and closing are paid |
| **Price now** | The price difference between the two sides right now. You win or lose it only if both prices are equal again when you close |
| **Max rise** | The biggest price rise in 30 days, the worst case for a short |
| **Max drop** | The biggest price drop in 30 days, the worst case for a long |

### Two ways to trade

The simulation compares both:

| | Two perps | Cash and carry |
|---|---|---|
| **You hold** | Long and short on two exchanges | The real asset, and a short on Hyperliquid |
| **You earn** | The gap | The full Hyperliquid funding |
| **Can be closed by a price move** | Both sides | Only the short |

With 3x leverage, a move of about 33% closes a position.

### Good to know

- All days are full days in UTC. Today is not included.
- The simulation is a simple estimate. Exchanges close positions a bit earlier, and price differences between exchanges are not included.
- Fees are the standard ones without discounts. You can change them in [`fees.ts`](web/src/lib/fees.ts).
- Stocks and commodities only follow a price. You don't own a stock, and prices can jump when the real market opens.

![More of the page](docs/ss3.png)

## For developers

| Read this | To learn about |
|---|---|
| [`internal/README.md`](internal/README.md) | How the Go server works, and why |
| [`web/README.md`](web/README.md) | How the page works |

### API

| Address | What it returns |
|---|---|
| `/api/funding` | Live rates, mark prices, open interest and price swing |
| `/api/history?period=week` | Paid funding for `8h`, `day`, `week`, `month` or `3months` |
| `/api/prices?coin=ENA&period=month` | Daily prices for `week`, `month` or `3months` |

Rates are fractions: `0.0000125` means 0.00125%. `markPrice` is in dollars for one coin, also when an exchange trades 1000 at once. It is left out when it is unknown or old. Stocks and commodities start with `xyz:`, like `xyz:GOLD`.

### Checks

```
go vet ./...
go test -race ./...
cd web
npm run check
npm test
```

## Note

For information only, not financial advice. Past funding says little about the future.

## License

[MIT](LICENSE)