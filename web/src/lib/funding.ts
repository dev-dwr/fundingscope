import { displayName } from './markets.ts'
import type { Prices } from './simulation.ts'

export type ExchangeName = 'Binance' | 'Bybit' | 'OKX' | 'Bitget' | 'Gate'

export type Quote = {
  rate: number
  gap: number // compared to Hyperliquid
  markPrice?: number // in dollars for one coin, missing when unknown or old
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
  markPrice?: number // on Hyperliquid, missing when unknown or old
  days?: number // only in past views
  quotes: QuotesByExchange
}

export type Snapshot = {
  updatedAt: string
  exchanges: ExchangeName[]
  rows: Row[]
}

export type Period = '8h' | 'day' | 'week' | 'month' | '3months'

export type HistoryRow = Omit<
  Row,
  'openInterestUsd' | 'markPrice' | keyof PriceSwing
>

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

// The trade in the simulation.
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
  // Without a limit, a server that hangs would leave old data on the page
  // without a warning.
  return loadJson('/api/funding', AbortSignal.timeout(10_000))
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
  strongGap: number // in percent, this gap and bigger ones get the full color
  about: string
}

// About 1 in 10 gaps was bigger than strongGap in December 2026, so every view
// has weak and strong colors.
export const LIVE: View = {
  label: 'Live',
  period: null,
  digits: 5,
  days: null,
  strongGap: 0.004,
  about: 'Current funding rates per hour.',
}

export const OPEN_INTEREST: View = {
  label: 'Open interest',
  period: null,
  digits: 0,
  days: null,
  strongGap: 0,
  about: 'The value of all open positions now, in US dollars. One side only.',
}

export const VIEWS: View[] = [
  LIVE,
  {
    label: '8 Hours',
    period: '8h',
    digits: 4,
    days: null,
    strongGap: 0.025,
    about: 'Funding paid in the last full block of 8 hours.',
  },
  {
    label: 'Day',
    period: 'day',
    digits: 4,
    days: null,
    strongGap: 0.08,
    about: 'Funding paid in the last full day.',
  },
  {
    label: 'Week',
    period: 'week',
    digits: 3,
    days: 7,
    strongGap: 0.35,
    about: 'Funding paid in the last 7 full days.',
  },
  {
    label: 'Month',
    period: 'month',
    digits: 3,
    days: 30,
    strongGap: 1.25,
    about: 'Funding paid in the last 30 full days.',
  },
  {
    label: '3 Months',
    period: '3months',
    digits: 3,
    days: 90,
    strongGap: 2.5,
    about: 'Funding paid in the last 90 full days.',
  },
  OPEN_INTEREST,
]

// Past payments have no open interest, mark price and price swing, so these
// come from the live data.
export function addLiveData(rows: HistoryRow[], liveRows: Row[]): Row[] {
  const byCoin = new Map(liveRows.map((row) => [row.coin, row]))
  return rows.map((row) => {
    const live = byCoin.get(row.coin)
    const quotes: QuotesByExchange = {}
    for (const [name, quote] of Object.entries(row.quotes)) {
      const exchange = name as ExchangeName
      const { openInterestUsd, markPrice } = live?.quotes[exchange] ?? {}
      quotes[exchange] = { ...quote, openInterestUsd, markPrice }
    }
    return {
      ...row,
      openInterestUsd: live?.openInterestUsd ?? null,
      markPrice: live?.markPrice,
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
    case 'bestTrade': {
      if (view.days !== null) {
        return findBestTrade(row, exchanges, minimum)?.profit ?? null
      }
      // These views show the biggest gap instead.
      const biggest = findBiggestGap(row, exchanges, minimum)
      return biggest ? Math.abs(biggest.gap) : null
    }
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
      profitDays: typicalSide(quote)?.days,
      days: quote.days,
      funding: longHyperliquid ? quote.gap : -quote.gap,
    }
  }
  return best
}

export type Direction = 'long' | 'short' // on Hyperliquid

// The side that earns on a typical day, and how many days it earned. Null in
// live views, and when a typical day has no gap.
export function typicalSide(
  quote: Quote,
): { direction: Direction; days?: number } | null {
  const { typicalGap = 0, positiveDays, negativeDays } = quote
  if (Math.abs(typicalGap) <= MIN_GAP) return null
  return typicalGap > 0
    ? { direction: 'long', days: positiveDays }
    : { direction: 'short', days: negativeDays }
}

export type ListedExchange = {
  exchange: ExchangeName
  quote?: Quote // missing when the exchange has no such market
  counts: boolean // false below the size filter
}

// All exchanges for the details, best first. Exchanges below the size filter
// come later, and exchanges without a value last.
export function listExchanges(
  row: Row,
  exchanges: ExchangeName[],
  view: View,
  minimum: number,
): ListedExchange[] {
  const value = ({ quote }: ListedExchange): number | undefined => {
    if (!quote) return undefined
    if (view === OPEN_INTEREST) return quote.openInterestUsd
    return Math.abs((view.days === null ? quote.gap : quote.typicalGap) ?? 0)
  }
  const group = (item: ListedExchange): number => {
    if (value(item) === undefined) return 2
    return item.counts ? 0 : 1
  }
  return exchanges
    .map((exchange) => {
      const quote = row.quotes[exchange]
      const counts = isBigEnough(quote?.openInterestUsd, minimum)
      return { exchange, quote, counts }
    })
    .sort((a, b) => group(a) - group(b) || (value(b) ?? 0) - (value(a) ?? 0))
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

const shortUsd = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  notation: 'compact',
  maximumFractionDigits: 1,
})

// 2512345678 becomes $2.5B.
export function formatShortUsd(value: number): string {
  return shortUsd.format(value)
}

export function formatRate(rate: number, digits: number): string {
  return `${toPercent(rate, digits).toFixed(digits)}%`
}

export function formatGap(gap: number, digits: number): string {
  const sign = toPercent(gap, digits) > 0 ? '+' : ''
  return sign + formatRate(gap, digits)
}

// The side on Hyperliquid that earns this gap. Null when the page shows zero.
export function gapDirection(
  gap: number,
  digits: number,
): Direction | null {
  const percent = toPercent(gap, digits)
  if (percent > 0) return 'long'
  if (percent < 0) return 'short'
  return null
}

export function describeTrade(
  direction: Direction,
  exchange: ExchangeName,
): string {
  return direction === 'long'
    ? `long HL, short ${exchange}`
    : `short HL, long ${exchange}`
}

// How strong the color of a gap is, from 0 to 1.
export function gapStrength(gap: number, view: View): number {
  const percent = Math.abs(toPercent(gap, view.digits))
  return percent === 0 ? 0 : Math.min(percent / view.strongGap, 1)
}

// The API sends fractions, so 0.0000125 becomes 0.00125%.
export function toPercent(fraction: number, digits: number): number {
  const rounded = Number((fraction * 100).toFixed(digits))
  return rounded === 0 ? 0 : rounded // turns -0 into 0
}
