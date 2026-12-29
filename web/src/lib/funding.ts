import { displayName } from './markets.ts'
import type { Prices } from './simulation.ts'

export type ExchangeName = 'Binance' | 'Bybit' | 'OKX' | 'Bitget' | 'Gate'

export type Quote = {
  rate: number
  gap: number // compared to Hyperliquid
  openInterestUsd?: number // missing when unknown
  typicalGap?: number // median of the daily gaps, only in past views
  positiveDays?: number // only in past views
  negativeDays?: number // only in past views
  days?: number // only in past views
}

export type QuotesByExchange = Partial<Record<ExchangeName, Quote>>

// How much the price moved in the last 30 full days, as fractions.
export type PriceSwing = {
  dailySwing: number // on a typical day
  maxRise: number
  maxDrop: number // zero or negative
}

// The price swing is missing when unknown.
export type Row = Partial<PriceSwing> & {
  coin: string
  openInterestUsd: number | null
  hyperliquid: number
  days?: number // only in past views
  quotes: QuotesByExchange
}

export type Snapshot = {
  updatedAt: string
  exchanges: ExchangeName[]
  rows: Row[]
}

export type Period = '8h' | 'day' | 'week' | 'month' | '3months'

export type HistoryRow = Omit<Row, 'openInterestUsd' | keyof PriceSwing>

export type History = {
  period: Period
  from: string
  to: string // the end, so midnight after the last day
  exchanges: ExchangeName[]
  rows: HistoryRow[]
  pricesChecked: boolean // false while the server still leaves out an exchange
}

export type BiggestGap = Quote & {
  exchange: ExchangeName
}

export type BestTrade = {
  exchange: ExchangeName
  longHyperliquid: boolean // false means short Hyperliquid
  profit: number // on a typical day, always above zero
  profitDays?: number // days with a gap on the side of this trade
  days?: number
  funding: number // earned in the whole period, can be negative
}

// The trade in the simulation panel. It does not change while the panel is
// open.
export type SimulatedTrade = {
  coin: string
  exchange: ExchangeName
  longHyperliquid: boolean
  funding: number // earned in the whole period, can be negative
  fundingDays: number
  hyperliquidFunding: number // paid to a short in the whole period, can be negative
  hyperliquidDays: number // can be more than fundingDays
  period: Period
  periodDays: number
  from: string // start of the period
}

// Smaller gaps are only rounding errors. The server uses the same limit.
const MIN_GAP = 1e-9

// Loading

export function loadSnapshot(): Promise<Snapshot> {
  return loadJson('/api/funding')
}

export function loadHistory(
  period: Period,
  signal: AbortSignal,
): Promise<History> {
  return loadJson(`/api/history?period=${period}`, signal)
}

// How long to wait before loading the history again. Right after the server
// starts, exchanges can be missing until their prices are checked.
export function historyDelay(history: History | null): number {
  return history?.pricesChecked === false ? 10_000 : 5 * 60_000
}

export function loadPrices(
  coin: string,
  period: Period,
  signal: AbortSignal,
): Promise<Prices> {
  const query = new URLSearchParams({ coin, period })
  return loadJson(`/api/prices?${query}`, signal)
}

async function loadJson<T>(url: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(url, { signal })
  if (!response.ok) {
    throw new Error(`Server answered with status ${response.status}`)
  }
  return response.json() as Promise<T>
}

// Views

export type View = {
  label: string
  period: Period | null // null means live data
  digits: number
  days: number | null // only in views where counting days is useful
  about: string
}

export const LIVE: View = {
  label: 'Live',
  period: null,
  digits: 5,
  days: null,
  about: 'Current funding rates per hour.',
}

export const OPEN_INTEREST: View = {
  label: 'Open interest',
  period: null,
  digits: 0,
  days: null,
  about: 'The value of all open positions now, in US dollars. One side only.',
}

export const VIEWS: View[] = [
  LIVE,
  {
    label: '8 Hours',
    period: '8h',
    digits: 4,
    days: null,
    about: 'Funding paid in the last full block of 8 hours.',
  },
  {
    label: 'Day',
    period: 'day',
    digits: 4,
    days: null,
    about: 'Funding paid in the last full day.',
  },
  {
    label: 'Week',
    period: 'week',
    digits: 3,
    days: 7,
    about: 'Funding paid in the last 7 full days.',
  },
  {
    label: 'Month',
    period: 'month',
    digits: 3,
    days: 30,
    about: 'Funding paid in the last 30 full days.',
  },
  {
    label: '3 Months',
    period: '3months',
    digits: 3,
    days: 90,
    about: 'Funding paid in the last 90 full days.',
  },
  OPEN_INTEREST,
]

// Past payments have no open interest and no price swing, so both come from
// the live data.
export function addLiveData(rows: HistoryRow[], liveRows: Row[]): Row[] {
  const byCoin = new Map(liveRows.map((row) => [row.coin, row]))
  return rows.map((row) => {
    const live = byCoin.get(row.coin)
    const quotes: QuotesByExchange = {}
    for (const [name, quote] of Object.entries(row.quotes)) {
      const exchange = name as ExchangeName
      const openInterestUsd = live?.quotes[exchange]?.openInterestUsd
      quotes[exchange] = { ...quote, openInterestUsd }
    }
    return {
      ...row,
      openInterestUsd: live?.openInterestUsd ?? null,
      dailySwing: live?.dailySwing,
      maxRise: live?.maxRise,
      maxDrop: live?.maxDrop,
      quotes,
    }
  })
}

// Search and sorting

export type SortColumn =
  | 'coin'
  | 'openInterest'
  | 'hyperliquid'
  | 'biggestGap'
  | 'bestTrade'
  | 'priceSwing'
  | ExchangeName

export type Sort = {
  column: SortColumn
  descending: boolean
}

export function searchRows(rows: Row[], search: string): Row[] {
  const text = search.trim().toLowerCase()
  return rows.filter((row) =>
    displayName(row.coin).toLowerCase().includes(text),
  )
}

// Unknown open interest is only big enough when there is no minimum.
export function isBigEnough(
  openInterestUsd: number | null | undefined,
  minimum: number,
): boolean {
  return minimum === 0 || (openInterestUsd ?? 0) >= minimum
}

// Keeps coins that are big enough on Hyperliquid and on at least one other
// exchange, because a trade needs both sides.
export function filterByOpenInterest(
  rows: Row[],
  exchanges: ExchangeName[],
  minimum: number,
): Row[] {
  if (minimum === 0) return rows
  return rows.filter(
    (row) =>
      isBigEnough(row.openInterestUsd, minimum) &&
      exchanges.some((exchange) =>
        isBigEnough(row.quotes[exchange]?.openInterestUsd, minimum),
      ),
  )
}

export function sortRows(
  rows: Row[],
  sort: Sort,
  exchanges: ExchangeName[],
  view: View,
  minimum: number,
): Row[] {
  const { column, descending } = sort
  const direction = descending ? -1 : 1

  return [...rows].sort((a, b) => {
    if (column === 'coin') {
      return direction * displayName(a.coin).localeCompare(displayName(b.coin))
    }
    const left = sortValue(a, column, exchanges, view, minimum)
    const right = sortValue(b, column, exchanges, view, minimum)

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
  view: View,
  minimum: number,
): number | null {
  switch (column) {
    case 'openInterest':
      return row.openInterestUsd
    case 'hyperliquid':
      return row.hyperliquid
    case 'biggestGap': {
      const biggest = findBiggestGap(row, exchanges, minimum)
      return biggest ? Math.abs(biggest.gap) : null
    }
    case 'bestTrade':
      return findBestTrade(row, exchanges, minimum)?.profit ?? null
    case 'priceSwing':
      return row.dailySwing ?? null
    default: {
      const quote = row.quotes[column]
      // Dimmed cells go last, like missing values.
      if (!quote || !isBigEnough(quote.openInterestUsd, minimum)) return null
      return view === OPEN_INTEREST
        ? (quote.openInterestUsd ?? null)
        : quote.gap
    }
  }
}

export function findBiggestGap(
  row: Row,
  exchanges: ExchangeName[],
  minimum: number,
): BiggestGap | null {
  let biggest: BiggestGap | null = null
  for (const exchange of exchanges) {
    const quote = row.quotes[exchange]
    if (!quote || !isBigEnough(quote.openInterestUsd, minimum)) continue
    if (Math.abs(quote.gap) > Math.abs(biggest?.gap ?? 0)) {
      biggest = { ...quote, exchange }
    }
  }
  return biggest
}

// The exchange with the typical gap furthest from zero. A gap above zero earns
// with long Hyperliquid, a gap below zero with short Hyperliquid.
export function findBestTrade(
  row: Row,
  exchanges: ExchangeName[],
  minimum: number,
): BestTrade | null {
  let best: BestTrade | null = null
  for (const exchange of exchanges) {
    const quote = row.quotes[exchange]
    if (quote?.typicalGap === undefined) continue
    if (!isBigEnough(quote.openInterestUsd, minimum)) continue

    const profit = Math.abs(quote.typicalGap)
    if (profit <= MIN_GAP || profit <= (best?.profit ?? 0)) continue

    const longHyperliquid = quote.typicalGap > 0
    best = {
      exchange,
      longHyperliquid,
      profit,
      profitDays: longHyperliquid ? quote.positiveDays : quote.negativeDays,
      days: quote.days,
      funding: longHyperliquid ? quote.gap : -quote.gap,
    }
  }
  return best
}

// Formatting

export const BEST_TRADE_DIGITS = 4

const usd = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
})

export function formatUsd(value: number): string {
  return usd.format(value)
}

export function formatRate(rate: number, digits: number): string {
  return `${toPercent(rate, digits).toFixed(digits)}%`
}

export function formatGap(gap: number, digits: number): string {
  const sign = toPercent(gap, digits) > 0 ? '+' : ''
  return sign + formatRate(gap, digits)
}

export function gapDirection(
  gap: number,
  digits: number,
): 'higher' | 'lower' | 'same' {
  const percent = toPercent(gap, digits)
  if (percent > 0) return 'higher'
  if (percent < 0) return 'lower'
  return 'same'
}

// The API sends fractions, so 0.0000125 becomes 0.00125%.
function toPercent(fraction: number, digits: number): number {
  const rounded = Number((fraction * 100).toFixed(digits))
  return rounded === 0 ? 0 : rounded // turns -0 into 0
}
