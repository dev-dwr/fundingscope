import { formatGap, toPercent } from './funding.ts'

const DIGITS = 2

// How much more the short side costs than the long side, as a fraction. Above
// zero is good for the trade. Null when a price is missing.
export function priceDifference(
  hyperliquid: number | undefined,
  other: number | undefined,
  longHyperliquid: boolean,
): number | null {
  if (!hyperliquid || !other) return null
  const long = longHyperliquid ? hyperliquid : other
  const short = longHyperliquid ? other : hyperliquid
  return (short - long) / long
}

export type PriceResult = 'profit' | 'loss' | 'even'

// Even means that the page shows 0.00%.
export function priceResult(difference: number): PriceResult {
  const percent = toPercent(difference, DIGITS)
  if (percent === 0) return 'even'
  return percent > 0 ? 'profit' : 'loss'
}

const WORDS: Record<PriceResult, string> = {
  profit: ' for you',
  loss: ' against you',
  even: '',
}

export function formatPriceDifference(difference: number): string {
  return formatGap(difference, DIGITS) + WORDS[priceResult(difference)]
}

// Cents, but at least 5 digits, so the prices of cheap coins don't look equal.
export function formatPrice(value: number): string {
  const wholeDigits = Math.floor(Math.log10(value)) + 1 // negative below $0.10
  return value.toLocaleString('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: Math.max(2, 5 - wholeDigits),
  })
}
