# fundingscope

Compare crypto funding rates between Hyperliquid and other exchanges.

## Run

You need [Go](https://go.dev/dl/). The version is in `go.mod`.

```
git clone https://github.com/dev-dwr/fundingscope.git
cd fundingscope
go run ./cmd/fundingscope
```


## Test

```
go test ./...
```

## Roadmap

- [x] Hyperliquid
- [ ] Binance
- [ ] Bybit, OKX, Bitget and Gate
- [ ] Web page with hourly, 8 hour, day, week and year rates
- [ ] Docker image
