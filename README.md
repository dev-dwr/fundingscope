# fundingscope

Compare live crypto funding rates between Hyperliquid and other exchanges.

> Early version. It shows the rates in the terminal. A web page is next.

## Exchanges

- Hyperliquid
- Binance
- Bybit
- OKX
- Bitget
- Gate

## Run

You need [Go](https://go.dev/dl/) 1.25 or newer.

```
git clone https://github.com/dev-dwr/fundingscope.git
cd fundingscope
go run ./cmd/fundingscope
```

No API keys are needed.

## Example

```
Market      HL OI (USD)          HL    Binance      Bybit        OKX     Bitget       Gate   Biggest gap
BTC          2543812797    0.00125%   0.00059%   0.00076%   0.00058%  -0.00006%   0.00101%   -0.00131% Bitget
ETH          1060049323    0.00125%   0.00103%   0.00072%   0.00061%   0.00092%   0.00060%   -0.00065% Gate
XMR            49452453   -0.00610%   0.00125%  -0.00249%          -   0.00125%   0.00125%   +0.00735% Binance
```

- It shows the 20 coins with the most open interest on Hyperliquid.
- **All rates are hourly.** Exchanges pay every 1, 4 or 8 hours, so each rate is divided by its own interval.
- **The gap** is the other exchange's rate minus Hyperliquid's. Plus means the other exchange is higher.
- `-` means there is no rate for that coin.

## How it works

| Folder | What it does |
|---|---|
| `cmd/fundingscope` | Starts the program and prints the table |
| `internal/exchange` | Gets the rates, one file per exchange |
| `internal/collector` | Loads the other exchanges at the same time |
| `internal/funding` | Rate and gap math |

If one of the other exchanges fails, the rest still show.

## Test

```
go test ./...
```

The tests use sample data, so they don't call any exchange.

## Roadmap

- [x] Hyperliquid
- [x] Binance
- [x] Bybit, OKX, Bitget and Gate
- [ ] Web page with hourly, 8 hour, day, week and year rates
- [ ] Open interest for other exchanges
- [ ] Docker image

## Note

This project is for information only. It is not financial advice. Funding rates change often, and the gap does not include trading fees or slippage.

## License

MIT