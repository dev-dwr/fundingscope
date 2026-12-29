import assert from 'node:assert/strict'
import { test } from 'node:test'
import { historyDelay, type History } from './funding.ts'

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
