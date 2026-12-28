import type { BestTrade, ExchangeName } from './funding.ts'

const STORAGE_KEY = 'fundingscope.feeType'

type OrderType = 'maker' | 'taker'

// Which orders open and close the trade. "mixed" opens with maker orders and
// closes with taker orders.
export type FeeType = 'mixed' | OrderType

const DEFAULT_FEE_TYPE: FeeType = 'mixed'

export const FEE_OPTIONS: { label: string; value: FeeType }[] = [
  { label: 'Maker in, taker out', value: 'mixed' },
  { label: 'Maker in and out', value: 'maker' },
  { label: 'Taker in and out', value: 'taker' },
]

// Standard fees in percent, without discounts, as of 28 December 2026.
// The type makes TypeScript show an error when an exchange has no fees.
const FEES: Record<
  'Hyperliquid' | 'Hyperliquid spot' | ExchangeName,
  Record<OrderType, number>
> = {
  Hyperliquid: { maker: 0.015, taker: 0.045 },
  'Hyperliquid spot': { maker: 0.04, taker: 0.07 },
  Binance: { maker: 0.02, taker: 0.05 },
  Bybit: { maker: 0.02, taker: 0.055 },
  OKX: { maker: 0.02, taker: 0.05 },
  Bitget: { maker: 0.02, taker: 0.06 },
  Gate: { maker: 0.02, taker: 0.05 },
}

const percent = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 3,
})

// In percent, for all four orders: opening and closing on both exchanges.
export function tradeCosts(exchange: ExchangeName, feeType: FeeType): number {
  return roundTrip('Hyperliquid', feeType) + roundTrip(exchange, feeType)
}

// In percent, for all four orders: the short and the spot coin, both on
// Hyperliquid.
export function cashAndCarryCosts(feeType: FeeType): number {
  return roundTrip('Hyperliquid', feeType) + roundTrip('Hyperliquid spot', feeType)
}

// Opening and closing on one exchange.
function roundTrip(exchange: keyof typeof FEES, feeType: FeeType): number {
  const open = feeType === 'mixed' ? 'maker' : feeType
  const close = feeType === 'mixed' ? 'taker' : feeType
  return FEES[exchange][open] + FEES[exchange][close]
}

export function formatCosts(trade: BestTrade, feeType: FeeType): string {
  const costs = tradeCosts(trade.exchange, feeType)
  const days = daysToEarnBack(costs, trade.profit)
  const time =
    days > 365 ? 'over a year' : `${days} ${days === 1 ? 'day' : 'days'}`
  return `${percent.format(costs)}% fees, ${time} to earn back`
}

// Costs are in percent, the daily profit is a fraction like in the API.
function daysToEarnBack(costs: number, dailyProfit: number): number {
  const days = costs / (dailyProfit * 100)
  return Math.ceil(days - 1e-9) // so 10.000000000000002 stays 10
}

export function loadFeeType(): FeeType {
  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null')
    const known = FEE_OPTIONS.some(({ value }) => value === saved)
    return known ? saved : DEFAULT_FEE_TYPE
  } catch {
    return DEFAULT_FEE_TYPE
  }
}

export function saveFeeType(feeType: FeeType): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(feeType))
  } catch (error) {
    console.warn('Could not save the fee type', error)
  }
}
