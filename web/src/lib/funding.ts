export type ExchangeName = 'Binance' | 'Bybit' | 'OKX' | 'Bitget' | 'Gate'

export type Quote = {
  rate: number
  gap: number // compared to Hyperliquid
}

export type QuotesByExchange = Partial<Record<ExchangeName, Quote>>

export type Row = {
  coin: string
  openInterestUsd: number
  hyperliquid: number
  quotes: QuotesByExchange
}

export type Snapshot = {
  updatedAt: string
  exchanges: ExchangeName[]
  rows: Row[]
}

const DIGITS = 5

const usd = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
})

export async function loadSnapshot(): Promise<Snapshot> {
  const response = await fetch('/api/funding')
  if (!response.ok) {
    throw new Error(`Server answered with status ${response.status}`)
  }
  return response.json()
}

export function formatUsd(value: number): string {
  return usd.format(value)
}

// The API sends fractions, so 0.0000125 becomes 0.00125%.
export function formatRate(fraction: number): string {
  return `${roundPercent(fraction).toFixed(DIGITS)}%`
}

export function formatGap(fraction: number): string {
  const sign = roundPercent(fraction) > 0 ? '+' : ''
  return sign + formatRate(fraction)
}

export function gapDirection(fraction: number): 'higher' | 'lower' | 'same' {
  const percent = roundPercent(fraction)
  if (percent > 0) return 'higher'
  if (percent < 0) return 'lower'
  return 'same'
}

function roundPercent(fraction: number): number {
  const rounded = Number((fraction * 100).toFixed(DIGITS))
  return rounded === 0 ? 0 : rounded // turns -0 into 0
}