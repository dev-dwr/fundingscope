# How the server works

This folder has most of the Go code of [fundingscope](../README.md). The program starts in [main.go](../cmd/fundingscope/main.go). This page explains how the parts fit together, and why they are built this way.

## The big picture

Four jobs run in the background: the two below, one that loads Binance's open interest every 5 minutes, and one that loads the price swings every 6 hours. Visitors only read what is already there. The one exception is the simulation, see below.

```
Live rates, every 30 seconds
  exchanges  ->  collector  ->  memory  ->  /api/funding

Past payments, every hour
  exchanges  ->  history  ->  SQLite  ->  /api/history
```

## Packages

| Package | What it does | Uses |
|---|---|---|
| `funding` | Small math: hourly rate, gap, median | nothing |
| `exchange` | Gets data, one file per exchange | `funding` |
| `store` | Saves payments in SQLite | nothing |
| `swing` | Loads daily prices and calculates the price swing | `exchange`, `funding` |
| `match` | Finds coins that only share a name | `exchange` |
| `collector` | Keeps the latest rates in memory | `exchange`, `funding`, `match`, `swing` |
| `history` | Loads missing payments and adds them up | `exchange`, `store`, `funding`, `match` |
| `prices` | Loads daily prices for the simulation | `exchange`, `history` |
| `server` | The API and the web page | `collector`, `history`, `prices` |


## Decisions

### Everything is compared per hour

Exchanges usually pay every 1, 4 or 8 hours, but this can change. Live rates are divided by their interval, so they can be compared. Past payments don't need this: we add up what was really paid in the same days.

### Coins have one common name

`kPEPE`, `1000PEPE` and `PEPE` all become `PEPE`. This is safe for funding, because it is a percentage. Prices are divided by the unit size. `Contract` keeps the exchange's own name for later calls.

### The same name can be a different asset

PURR is a coin on Hyperliquid and a stock on other exchanges. So we compare the mark prices. If a price is more than 35% away from Hyperliquid's, that exchange is left out for this coin: in the live rates, the open interest and the history. 35% is a lot on purpose, so a coin in a crash is not hidden by mistake.

- A market with a missing price keeps its last decision. Without one, it stays.
- After a start, an exchange is used only when at least one of its prices was compared. The history sync checks the prices before it loads payments. While an exchange is still missing, the page asks for the history again after 10 seconds.
- Wrong payments that are already saved stay in the database. They are ignored when reading.
- The log gets one line when a market is newly left out or comes back, not one every 30 seconds. Markets that are left out in the first check of an exchange after a start are not logged.

### Stocks and commodities use a fixed name list

Ten markets come from Hyperliquid's xyz dex, and keep the `xyz:` prefix in the database and the API. Other exchanges use other names, for example `XAU` for `xyz:GOLD`. So the pairs are written by hand in [xyz.go](exchange/xyz.go), and the price check above still applies.

They are in the same list as the coins, so they use the same loading loops and pauses. They are always loaded first.

### One exchange can fail

The other exchanges are loaded at the same time. If one fails, the rest still show. Only Hyperliquid is required, because every row starts from it. If it fails, the last good rates stay. If only the xyz dex fails, its last good markets stay and the coins are still updated.

Old mark prices are left out of the API, because the page compares prices right now. The price check above still uses them.

### Live rates are in memory

They are small and only useful while they are fresh, so they don't need a database. After a restart they are back in a few seconds.

### Past payments are in SQLite

It is one file and needs no server. Exchange, coin and time must be unique, so a payment can't be saved twice. After a restart, the sync continues from the newest saved payment.

### Loading depends on the order

- **Hyperliquid and Binance** send the oldest payments first. We save after every page.
- **Bybit, OKX, Bitget and Gate** send the newest first. We save only when all pages of a coin are loaded. Saving earlier could hide a hole in the older payments.

### Only finished days count

A day or a block of 8 hours is used only when it ended at least 2 hours ago. The sync runs once per hour, so newer payments may still be missing.

Two exchanges are compared only on days that both have. A payment at 00:00 belongs to the day that just ended.

### The best trade uses the median

A few extreme days can make a big total. The median shows a typical day, and the number of days shows how steady it was. Tiny gaps are ignored, because they are only rounding errors.

### Open interest counts one side

Every long has a short. Bitget adds both together, so we divide by 2. Bybit sends both numbers, and we use the single one. Binance allows only one contract per call, so it is loaded slowly in the background.

### Price swings load slowly

Hyperliquid needs one call per coin, and the history sync uses the same request limit. So we make one call every 10 seconds: stocks and commodities first, then the biggest coins. After a start, all coins take about 30 minutes. Coins with fewer than 30 full days are left out.

### Simulation prices load on request

Daily prices are loaded only when someone opens the simulation, and stay in memory for 1 hour. They cover exactly the same days as the history, so they are loaded again when a new day starts. Only coins from the live rates are accepted.

### Few packages

The server uses Go's standard library for HTTP and JSON. SQLite is the only outside package we chose, in a version that needs no C compiler.

## Tests

Tests are next to the code. They use small handwritten samples in each exchange's format and never call an exchange.

```
go test -race ./...
```