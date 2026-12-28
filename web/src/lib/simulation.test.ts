import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  findClosed,
  formatDate,
  formatDollars,
  parseLeverage,
  parseMoney,
  priceMoves,
  simulate,
  type Prices,
} from './simulation.ts'

function pricesOf(...days: [date: string, high: number, low: number][]): Prices {
  return {
    from: '2026-12-01T00:00:00Z',
    to: '2026-12-08T00:00:00Z',
    startPrice: 100,
    days: days.map(([date, high, low]) => ({ date, high, low })),
  }
}

function assertClose(got: number, want: number) {
  assert.ok(Math.abs(got - want) < 1e-9, `got ${got}, want ${want}`)
}

test('half of the money, times the leverage, is on each side', () => {
  // Arrange: $500 on each side, times 2, is a position of $1000.
  const settings = { total: 1000, leverage: 2, funding: 0.03, costs: 0.001 }

  // Act
  const got = simulate(settings)

  // Assert
  assertClose(got.funding, 30)
  assertClose(got.fees, 1)
  assertClose(got.profit, 29)
  assertClose(got.profitRate, 0.029)
})

test('negative funding makes a loss', () => {
  // Arrange
  const settings = { total: 1000, leverage: 1, funding: -0.01, costs: 0.001 }

  // Act
  const got = simulate(settings)

  // Assert
  assertClose(got.funding, -5)
  assertClose(got.profit, -5.5)
})

test('a high above the limit closes the short on the first such day', () => {
  // Arrange: the limit is +33.3% with leverage 3.
  const prices = pricesOf(
    ['2026-12-04', 133, 100],
    ['2026-12-05', 134, 100],
    ['2026-12-06', 200, 10],
  )

  // Act
  const got = findClosed(prices, 3)

  // Assert
  assert.deepEqual(got, { side: 'short', date: '2026-12-05', limit: 1 / 3 })
})

test('a low at exactly the limit closes the long', () => {
  // Arrange: the limit is -10% with leverage 10.
  const prices = pricesOf(['2026-12-05', 105, 90])

  // Act
  const got = findClosed(prices, 10)

  // Assert
  assert.deepEqual(got, { side: 'long', date: '2026-12-05', limit: 0.1 })
})

test('both sides can pass the limit on the same day', () => {
  // Arrange
  const prices = pricesOf(['2026-12-05', 120, 80])

  // Act
  const got = findClosed(prices, 10)

  // Assert
  assert.equal(got?.side, 'both')
})

test('both sides survive small moves', () => {
  // Arrange: with leverage 1, the price must double to close the short.
  const prices = pricesOf(['2026-12-05', 199, 1])

  // Act
  const got = findClosed(prices, 1)

  // Assert
  assert.equal(got, null)
})

test('price moves are measured from the start price', () => {
  // Arrange
  const prices = pricesOf(['2026-12-04', 110, 95], ['2026-12-05', 125, 80])

  // Act
  const got = priceMoves(prices)

  // Assert
  assertClose(got.highest, 0.25)
  assertClose(got.lowest, -0.2)
})

test('money must be a number above zero', () => {
  // Arrange
  const texts = ['1000', ' 2.5 ', '2.', '', '0', '-5', '1,000', 'abc', '1e3']

  // Act
  const got = texts.map(parseMoney)

  // Assert
  assert.deepEqual(got, [1000, 2.5, 2, null, null, null, null, null, null])
})

test('leverage must be from 1 to 10', () => {
  // Arrange
  const texts = ['1', '2.5', '10', '0.9', '10.1', '']

  // Act
  const got = texts.map(parseLeverage)

  // Assert
  assert.deepEqual(got, [1, 2.5, 10, null, null, null])
})

test('dollars and dates are easy to read', () => {
  // Arrange
  const amounts = [1234.5, -3.5, -0.001]

  // Act
  const dollars = amounts.map(formatDollars)
  const date = formatDate('2026-12-05')

  // Assert
  assert.deepEqual(dollars, ['$1,234.50', '-$3.50', '$0.00'])
  assert.equal(date, '5 Dec')
})
