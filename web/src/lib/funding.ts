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

export type BiggestGap = {
  exchange: ExchangeName
  gap: number
}

// Loading

export async function loadSnapshot(): Promise<Snapshot> {
  const response = await fetch('/api/funding')
  if (!response.ok) {
    throw new Error(`Server answered with status ${response.status}`)
  }
  return response.json()
}

// Periods

export type Period = {
  label: string
  hours: number
  digits: number
}

export const HOURLY: Period = { label: 'Hourly', hours: 1, digits: 5 }

export const PERIODS: Period[] = [
  HOURLY,
  { label: '8 Hours', hours: 8, digits: 4 },
  { label: 'Day', hours: 24, digits: 4 },
  { label: 'Week', hours: 24 * 7, digits: 3 },
  { label: 'Year', hours: 24 * 365, digits: 2 },
]

// Search and sorting

export type SortColumn =
  | 'coin'
  | 'openInterest'
  | 'hyperliquid'
  | 'biggestGap'
  | ExchangeName

export type Sort = {
  column: SortColumn
  descending: boolean
}

export function searchRows(rows: Row[], search: string): Row[] {
  const text = search.trim().toLowerCase()
  return rows.filter((row) => row.coin.toLowerCase().includes(text))
}

export function sortRows(
  rows: Row[],
  sort: Sort,
  exchanges: ExchangeName[],
): Row[] {
  const { column, descending } = sort
  const direction = descending ? -1 : 1

  return [...rows].sort((a, b) => {
    if (column === 'coin') {
      return direction * a.coin.localeCompare(b.coin)
    }
    const left = sortValue(a, column, exchanges)
    const right = sortValue(b, column, exchanges)

    // Coins without a value always go last.
    if (left === null && right === null) return 0
    if (left === null) return 1
    if (right === null) return -1
    return direction * (left - right)
  })
}

function sortValue(
  row: Row,
  column: Exclude<SortColumn, 'coin'>,
  exchanges: ExchangeName[],
): number | null {
  switch (column) {
    case 'openInterest':
      return row.openInterestUsd
    case 'hyperliquid':
      return row.hyperliquid
    case 'biggestGap': {
      const biggest = findBiggestGap(row, exchanges)
      return biggest ? Math.abs(biggest.gap) : null
    }
    default:
      return row.quotes[column]?.gap ?? null
  }
}

export function findBiggestGap(
  row: Row,
  exchanges: ExchangeName[],
): BiggestGap | null {
  let biggest: BiggestGap | null = null
  for (const exchange of exchanges) {
    const gap = row.quotes[exchange]?.gap ?? 0
    if (Math.abs(gap) > Math.abs(biggest?.gap ?? 0)) {
      biggest = { exchange, gap }
    }
  }
  return biggest
}

// Formatting

const usd = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
})

export function formatUsd(value: number): string {
  return usd.format(value)
}

export function formatRate(hourly: number, period: Period): string {
  return `${toPercent(hourly, period).toFixed(period.digits)}%`
}

export function formatGap(hourly: number, period: Period): string {
  const sign = toPercent(hourly, period) > 0 ? '+' : ''
  return sign + formatRate(hourly, period)
}

export function gapDirection(
  hourly: number,
  period: Period,
): 'higher' | 'lower' | 'same' {
  const percent = toPercent(hourly, period)
  if (percent > 0) return 'higher'
  if (percent < 0) return 'lower'
  return 'same'
}

// The API sends hourly fractions, so 0.0000125 becomes 0.00125% per hour.
function toPercent(hourly: number, period: Period): number {
  const percent = hourly * period.hours * 100
  const rounded = Number(percent.toFixed(period.digits))
  return rounded === 0 ? 0 : rounded // turns -0 into 0
}