import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  formatShortUsd,
  gapDirection,
  gapStrength,
  historyDelay,
  LIVE,
  OPEN_INTEREST,
  sortRows,
  VIEWS,
  type History,
  type Row,
} from './funding.ts'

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
