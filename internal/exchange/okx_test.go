package exchange

import "testing"

func TestParseOKX(t *testing.T) {
	// Arrange: the two times are 4 hours apart.
	data := []byte(`{"code": "0", "data": [
		{"instId": "CHIP-USDT-SWAP", "fundingRate": "0.00005", "fundingTime": "1798416000000", "nextFundingTime": "1798430400000"},
		{"instId": "BTC-USD-SWAP", "fundingRate": "0.00005", "fundingTime": "1798416000000", "nextFundingTime": "1798430400000"}
	]}`)
	want := Market{Symbol: "CHIP", Contract: "CHIP-USDT-SWAP", HourlyRate: 0.0000125}

	// Act
	got, err := parseOKX(data, nil, nil)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseOKX_ErrorCode(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "50011", "msg": "Too Many Requests"}`)

	// Act
	_, err := parseOKX(data, nil, nil)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}

func TestParseOKX_OpenInterest(t *testing.T) {
	// Arrange
	rates := []byte(`{"code": "0", "data": [
		{"instId": "BTC-USDT-SWAP", "fundingRate": "0.00005", "fundingTime": "1798416000000", "nextFundingTime": "1798430400000"}
	]}`)
	openInterestData := []byte(`{"code": "0", "data": [
		{"instId": "ETH-USDT-SWAP", "oiUsd": "5"},
		{"instId": "BTC-USDT-SWAP", "oiUsd": "9000000.5"}
	]}`)
	want := Market{Symbol: "BTC", Contract: "BTC-USDT-SWAP", HourlyRate: 0.0000125, OpenInterestUSD: 9000000.5}

	// Act
	openInterest, err := parseOKXOpenInterest(openInterestData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := parseOKX(rates, openInterest, nil)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseOKX_Price(t *testing.T) {
	// Arrange
	rates := []byte(`{"code": "0", "data": [
		{"instId": "BTC-USDT-SWAP", "fundingRate": "0.00005", "fundingTime": "1798416000000", "nextFundingTime": "1798430400000"}
	]}`)
	pricesData := []byte(`{"code": "0", "data": [{"instId": "BTC-USDT-SWAP", "instType": "SWAP", "markPx": "90000"}]}`)
	want := Market{Symbol: "BTC", Contract: "BTC-USDT-SWAP", HourlyRate: 0.0000125, MarkPrice: 90000}

	// Act
	prices, err := parseOKXPrices(pricesData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := parseOKX(rates, nil, prices)

	// Assert
	checkOneMarket(t, got, err, want)
}
