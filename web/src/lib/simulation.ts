// The math of the simulation. All rates and moves are fractions: 0.05 is 5%.

export type DayPrices = {
  date: string // for example 2026-12-05
  high: number
  low: number
}

// Daily prices from Hyperliquid. A new coin can have fewer days than the
// period.
export type Prices = {
  from: string
  to: string
  startPrice: number
  days: DayPrices[] // oldest first
}

export type Settings = {
  total: number // in dollars, for both exchanges together
  leverage: number
  funding: number // earned in the whole period, can be negative
  costs: number // fees of all four orders
}

export type Result = {
  funding: number // in dollars
  fees: number // in dollars
  profit: number // in dollars
  profitRate: number // compared to the total money
}

export type Closed = {
  side: 'long' | 'short' | 'both'
  date: string
  limit: number // how far the price moved, always above zero
}

const MIN_LEVERAGE = 1
const MAX_LEVERAGE = 10

// So a move of exactly the limit counts, also with a tiny rounding error.
const ROUNDING = 1e-9

export function simulate(settings: Settings): Result {
  const { total, leverage, funding, costs } = settings
  const position = (total / 2) * leverage // on each exchange
  const earned = position * funding
  const fees = position * costs
  const profit = earned - fees
  return { funding: earned, fees, profit, profitRate: profit / total }
}

// Finds the first day when the price moved too far for one side. Returns null
// when both sides survived.
export function findClosed(prices: Prices, leverage: number): Closed | null {
  const limit = 1 / leverage
  for (const { date, high, low } of prices.days) {
    const short = move(high, prices.startPrice) >= limit - ROUNDING
    const long = move(low, prices.startPrice) <= -limit + ROUNDING
    if (short && long) return { side: 'both', date, limit }
    if (short) return { side: 'short', date, limit }
    if (long) return { side: 'long', date, limit }
  }
  return null
}

export function priceMoves(prices: Prices): { highest: number; lowest: number } {
  const { days, startPrice } = prices
  return {
    highest: move(Math.max(...days.map((day) => day.high)), startPrice),
    lowest: move(Math.min(...days.map((day) => day.low)), startPrice),
  }
}

function move(price: number, startPrice: number): number {
  return price / startPrice - 1
}

// Inputs. Both return null when the text is not a number we can use.

export function parseMoney(text: string): number | null {
  const value = parseNumber(text)
  return value !== null && value > 0 ? value : null
}

export function parseLeverage(text: string): number | null {
  const value = parseNumber(text)
  return value !== null && value >= MIN_LEVERAGE && value <= MAX_LEVERAGE
    ? value
    : null
}

// A comma is not accepted, because it can mean 1,000 or 2,5.
function parseNumber(text: string): number | null {
  const trimmed = text.trim()
  if (!/^\d+(\.\d*)?$/.test(trimmed)) return null
  const value = Number(trimmed)
  return Number.isFinite(value) ? value : null
}

// Formatting

const dollars = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  signDisplay: 'negative', // no minus for -0.00
})

const shortDate = new Intl.DateTimeFormat('en-GB', {
  day: 'numeric',
  month: 'short',
  timeZone: 'UTC',
})

export function formatDollars(value: number): string {
  return dollars.format(value)
}

// 2026-12-05 becomes 5 Dec.
export function formatDate(date: string): string {
  return shortDate.format(new Date(date))
}
