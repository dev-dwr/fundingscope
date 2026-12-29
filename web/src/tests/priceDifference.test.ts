import assert from 'node:assert/strict'
import { test } from 'node:test'
import { addLiveData, type HistoryRow, type Row } from '../lib/funding.ts'
import {
  formatPrice,
  formatPriceDifference,
  priceDifference,
  priceResult,
} from '../lib/priceDifference.ts'

test('the price difference is for you when the short side costs more', () => {
  // Arrange
  const trades = [
    { hyperliquid: 100.1, other: 100, longHyperliquid: false },
    { hyperliquid: 99.9, other: 100, longHyperliquid: false },
    { hyperliquid: 100, other: 100.1, longHyperliquid: true },
    { hyperliquid: 100, other: 99.9, longHyperliquid: true },
  ]

  // Act
  const got = trades.map(({ hyperliquid, other, longHyperliquid }) => {
    const difference = priceDifference(hyperliquid, other, longHyperliquid)
    assert.ok(difference !== null)
    return [formatPriceDifference(difference), priceResult(difference)]
  })

  // Assert
  assert.deepEqual(got, [
    ['+0.10% for you', 'profit'],
    ['-0.10% against you', 'loss'],
    ['+0.10% for you', 'profit'],
    ['-0.10% against you', 'loss'],
  ])
})

test('a missing price gives no result', () => {
  // Act
  const got = [
    priceDifference(undefined, 100, false),
    priceDifference(100, undefined, false),
    priceDifference(undefined, undefined, true),
  ]

  // Assert
  assert.deepEqual(got, [null, null, null])
})

test('a difference that is shown as zero has no words and no color', () => {
  // Arrange
  const differences = [0.00004, 0, -0.00004]

  // Act
  const texts = differences.map(formatPriceDifference)
  const results = differences.map(priceResult)

  // Assert
  assert.deepEqual(texts, ['0.00%', '0.00%', '0.00%'])
  assert.deepEqual(results, ['even', 'even', 'even'])
})

test('prices of cheap coins have enough digits', () => {
  // Act
  const got = [90000, 100.1, 1.23456, 0.0000035123].map(formatPrice)

  // Assert
  assert.deepEqual(got, ['$90,000.00', '$100.10', '$1.2346', '$0.0000035123'])
})

test('past views use the live prices', () => {
  // Arrange
  const past: HistoryRow[] = [
    { coin: 'BTC', hyperliquid: 0, quotes: { Gate: { rate: 0, gap: 0 } } },
  ]
  const live: Row[] = [
    {
      coin: 'BTC',
      openInterestUsd: 0,
      hyperliquid: 0,
      markPrice: 100.1,
      quotes: { Gate: { rate: 0, gap: 0, markPrice: 100 } },
    },
  ]

  // Act
  const [row] = addLiveData(past, live)

  // Assert
  assert.equal(row.markPrice, 100.1)
  assert.equal(row.quotes.Gate?.markPrice, 100)
})
