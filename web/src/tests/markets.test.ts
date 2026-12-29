import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  cashAndCarryCosts,
  formatEarnBack,
  formatFees,
  tradeCosts,
} from '../lib/fees.ts'
import { searchRows, type BestTrade, type Row } from '../lib/funding.ts'
import { displayName, hasMarketType, isXyz } from '../lib/markets.ts'

function rowOf(coin: string): Row {
  return { coin, openInterestUsd: 0, hyperliquid: 0, quotes: {} }
}

function assertClose(got: number, want: number) {
  assert.ok(Math.abs(got - want) < 1e-9, `got ${got}, want ${want}`)
}

test('the filter shows the right markets', () => {
  // Arrange
  const coins = ['BTC', 'PAXG', 'xyz:GOLD', 'xyz:CL', 'xyz:NVDA', 'xyz:ANT']
  const types = ['all', 'crypto', 'stocks', 'commodities'] as const

  // Act
  const got = types.map((type) =>
    coins.filter((coin) => hasMarketType(coin, type)),
  )

  // Assert
  assert.deepEqual(got, [
    coins,
    ['BTC', 'PAXG'],
    ['xyz:NVDA', 'xyz:ANT'],
    ['PAXG', 'xyz:GOLD', 'xyz:CL'],
  ])
})

test('names are shown without the prefix', () => {
  // Arrange
  const coins = ['xyz:GOLD', 'BTC']

  // Act
  const got = coins.map(displayName)

  // Assert
  assert.deepEqual(got, ['GOLD', 'BTC'])
})

test('the search uses the name on the page', () => {
  // Arrange
  const rows = [rowOf('BTC'), rowOf('xyz:GOLD')]

  // Act
  const byName = searchRows(rows, 'gold')
  const byPrefix = searchRows(rows, 'xyz')

  // Assert
  assert.deepEqual(byName, [rowOf('xyz:GOLD')])
  assert.deepEqual(byPrefix, [])
})

test('stocks and commodities have their own fees, and gold costs more', () => {
  // Arrange: opening with maker and closing with taker orders on both sides.
  const okx = 0.02 + 0.05
  const coins = ['xyz:NVDA', 'xyz:SILVER', 'xyz:GOLD']

  // Act
  const got = coins.map((coin) => tradeCosts(coin, 'OKX', 'mixed'))

  // Assert
  assertClose(got[0], 0.003 + 0.009 + okx)
  assertClose(got[1], 0.003 + 0.009 + okx)
  assertClose(got[2], 0.03 + 0.09 + okx)
})

test('only Binance and Bybit are cheaper for stocks and commodities', () => {
  // Arrange
  const exchanges = ['Binance', 'Bybit', 'OKX', 'Bitget', 'Gate'] as const
  const hyperliquid = 0.003 + 0.009

  // Act
  const got = exchanges.map((name) => tradeCosts('xyz:NVDA', name, 'mixed'))

  // Assert
  assertClose(got[0], hyperliquid + 0 + 0.04)
  assertClose(got[1], hyperliquid + 0 + 0.0275)
  assertClose(got[2], hyperliquid + 0.02 + 0.05)
  assertClose(got[3], hyperliquid + 0.02 + 0.06)
  assertClose(got[4], hyperliquid + 0.02 + 0.05)
})

test('ANT and SPCX get the lower Bybit fee, because they are not Pre-IPO', () => {
  // Arrange
  const coins = ['xyz:ANT', 'xyz:SPCX']

  // Act
  const got = coins.map((coin) => tradeCosts(coin, 'Bybit', 'mixed'))

  // Assert
  assertClose(got[0], 0.0395)
  assertClose(got[1], 0.0395)
})

test('small fees are not rounded away', () => {
  // Arrange: 0.0395% in total takes 4 days with 0.01% per day.
  const trade: BestTrade = {
    exchange: 'Bybit',
    longHyperliquid: true,
    profit: 0.0001,
    funding: 0,
  }

  // Act
  const got = ['xyz:NVDA', 'BTC'].map((coin) => [
    formatFees(coin, trade.exchange, 'mixed'),
    formatEarnBack(coin, trade, 'mixed'),
  ])

  // Assert
  assert.deepEqual(got, [
    ['0.0395%', '4 days'],
    ['0.135%', '14 days'],
  ])
})

test('cash and carry with a real asset pays only the perp fees in percent', () => {
  // Arrange
  const feeTypes = ['mixed', 'maker', 'taker'] as const

  // Act
  const stock = feeTypes.map((type) => cashAndCarryCosts('xyz:NVDA', type))
  const gold = feeTypes.map((type) => cashAndCarryCosts('xyz:GOLD', type))

  // Assert
  const wantStock = [0.012, 0.006, 0.018]
  const wantGold = [0.12, 0.06, 0.18]
  wantStock.forEach((want, i) => assertClose(stock[i], want))
  wantGold.forEach((want, i) => assertClose(gold[i], want))
})

test('PAXG keeps the normal fees and cash and carry', () => {
  // Arrange
  const coin = 'PAXG'

  // Act
  const exchanges = ['Binance', 'Bybit'] as const
  const costs = exchanges.map((name) => tradeCosts(coin, name, 'mixed'))
  const carryCosts = cashAndCarryCosts(coin, 'mixed')

  // Assert: only xyz markets are bought at a broker.
  assertClose(costs[0], 0.015 + 0.045 + 0.02 + 0.05)
  assertClose(costs[1], 0.015 + 0.045 + 0.02 + 0.055)
  assertClose(carryCosts, 0.17)
  assert.equal(isXyz(coin), false)
})
