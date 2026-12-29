import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  findBestTrade,
  formatShortUsd,
  gapDirection,
  gapStrength,
  historyDelay,
  listExchanges,
  LIVE,
  OPEN_INTEREST,
  sortRows,
  typicalSide,
  VIEWS,
  type History,
  type Row,
} from '../lib/funding.ts'

function historyWith(pricesChecked: boolean): History {
  return {
    period: 'week',
    from: '2026-12-01T00:00:00Z',
    to: '2026-12-08T00:00:00Z',
    exchanges: [],
    rows: [],
    pricesChecked,
  }
}

test('a history from before the price check is loaded again after 10 seconds', () => {
  // Arrange
  const early = historyWith(false)
  const complete = historyWith(true)

  // Act
  const delays = [early, complete, null].map(historyDelay)

  // Assert: null means that loading failed.
  assert.deepEqual(delays, [10_000, 300_000, 300_000])
})

test('a bigger gap has a stronger color, up to a limit', () => {
  // Arrange: gaps in percent, compared to the strong gap of each view.
  const views = VIEWS.filter((view) => view !== OPEN_INTEREST)
  const sizes = [0, 0.5, -0.5, 1, 20]

  for (const view of views) {
    // Act
    const got = sizes.map((size) =>
      gapStrength((size * view.strongGap) / 100, view),
    )

    // Assert: rounding to the digits of the view changes the values a bit.
    const want = [0, 0.5, 0.5, 1, 1]
    got.forEach((value, i) => {
      assert.ok(Math.abs(value - want[i]) < 0.01, `${view.label}: ${value}`)
    })
  }
})

test('a gap that is shown as zero has no color and no direction', () => {
  // Arrange: 0.000004% is 0.00000% in the live view.
  const gap = 0.00000004

  // Act
  const got = [gapStrength(gap, LIVE), gapDirection(gap, LIVE.digits)]

  // Assert
  assert.deepEqual(got, [0, null])
})

test('best trade sorts by typical profit, or by gap in views without one', () => {
  // Arrange
  const rowOf = (coin: string, gap: number, typicalGap: number): Row => ({
    coin,
    openInterestUsd: 0,
    hyperliquid: 0,
    quotes: { Gate: { rate: 0, gap, typicalGap } },
  })
  const rows = [
    rowOf('A', 0.01, 0.003),
    rowOf('B', -0.03, 0.001),
    rowOf('C', 0.02, -0.002),
  ]
  const week = VIEWS.find((view) => view.label === 'Week')!

  // Act
  const got = [week, LIVE].map((view) =>
    sortRows(rows, { column: 'bestTrade', descending: true }, ['Gate'], view, 0)
      .map((row) => row.coin)
      .join(''),
  )

  // Assert
  assert.deepEqual(got, ['ACB', 'BCA'])
})

test('sizes are short', () => {
  // Arrange
  const values = [2_512_345_678, 20_000_000, 950_000]

  // Act
  const got = values.map(formatShortUsd)

  // Assert
  assert.deepEqual(got, ['$2.5B', '$20M', '$950K'])
})

test('the list has the best exchange first, then small and missing ones', () => {
  // Arrange: OKX is too small and Gate has no such market.
  const row: Row = {
    coin: 'A',
    openInterestUsd: 100,
    hyperliquid: 0,
    quotes: {
      Binance: { rate: 0, gap: 0.09, typicalGap: 0.001, openInterestUsd: 50 },
      Bybit: { rate: 0, gap: 0.01, typicalGap: -0.004, openInterestUsd: 40 },
      OKX: { rate: 0, gap: 0.5, typicalGap: 0.5, openInterestUsd: 1 },
    },
  }
  const exchanges = ['Gate', 'OKX', 'Binance', 'Bybit'] as const
  const week = VIEWS.find((view) => view.label === 'Week')!

  // Act
  const got = [week, LIVE, OPEN_INTEREST].map((view) =>
    listExchanges(row, [...exchanges], view, 10).map((item) => item.exchange),
  )

  // Assert: by typical gap, by total gap and by size.
  assert.deepEqual(got, [
    ['Bybit', 'Binance', 'OKX', 'Gate'],
    ['Binance', 'Bybit', 'OKX', 'Gate'],
    ['Binance', 'Bybit', 'OKX', 'Gate'],
  ])
})

test('days are counted on the side of the typical gap, not the total gap', () => {
  // Arrange: a few big days made the total gap positive.
  const quote = {
    rate: 0,
    gap: 0.05,
    typicalGap: -0.001,
    positiveDays: 2,
    negativeDays: 5,
    days: 7,
  }
  const row: Row = {
    coin: 'A',
    openInterestUsd: 0,
    hyperliquid: 0,
    quotes: { Gate: quote },
  }

  // Act
  const side = typicalSide(quote)
  const best = findBestTrade(row, ['Gate'], 0)
  const none = typicalSide({ ...quote, typicalGap: 0 })

  // Assert: the best trade counts the same days.
  assert.deepEqual(side, { direction: 'short', days: 5 })
  assert.equal(best?.profitDays, 5)
  assert.equal(none, null)
})
