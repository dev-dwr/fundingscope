import type { BestTrade, ExchangeName } from './funding.ts'
import { isXyz } from './markets.ts'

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
//
// The xyz lines are for our stocks and commodities, as of 29 December 2026:
// - Hyperliquid: gold is not in "growth mode", so it costs 10 times more.
//   https://hyperliquid.gitbook.io/hyperliquid-docs/trading/fees
// - Binance: this is a promotion that can end at any time. Then the normal
//   Binance fees are right again.
//   https://www.binance.com/en/support/announcement/detail/e3424d3a781841eb8b507bc694c0ca3a
// - Bybit: Pre-IPO markets are excluded. ANT and SPCX were Pre-IPO before, but
//   are standard contracts now.
//   https://announcements.bybit.com/en/article/tradfi-perpetuals-lower-fees-across-all-tiers-bltb196506dada4be39/
//   https://announcements.bybit.com/en/article/bybit-to-convert-antusdt-pre-market-perpetual-contract-to-standard-perpetual-contract--art2b5b655d2b6d/
//   https://announcements.bybit.com/en/article/new-listing-spcxusdt-perpetual-contract-with-up-to-10x-leverage-blt19bef84ccc826df8/
// - OKX, Bitget and Gate charge the same as for coins.
//
// The type makes TypeScript show an error when an exchange has no fees.
const FEES: Record<
  | 'Hyperliquid'
  | 'Hyperliquid spot'
  | 'Hyperliquid xyz'
  | 'Hyperliquid xyz:GOLD'
  | 'Binance xyz'
  | 'Bybit xyz'
  | ExchangeName,
  Record<OrderType, number>
> = {
  Hyperliquid: { maker: 0.015, taker: 0.045 },
  'Hyperliquid spot': { maker: 0.04, taker: 0.07 },
  'Hyperliquid xyz': { maker: 0.003, taker: 0.009 },
  'Hyperliquid xyz:GOLD': { maker: 0.03, taker: 0.09 },
  'Binance xyz': { maker: 0, taker: 0.04 },
  'Bybit xyz': { maker: 0, taker: 0.0275 },
  Binance: { maker: 0.02, taker: 0.05 },
  Bybit: { maker: 0.02, taker: 0.055 },
  OKX: { maker: 0.02, taker: 0.05 },
  Bitget: { maker: 0.02, taker: 0.06 },
  Gate: { maker: 0.02, taker: 0.05 },
}

// Buying and selling the real stock or commodity at Interactive Brokers (IBKR
// Pro Tiered), in dollars, as of 29 December 2026. An order costs at least
// $0.35. That is enough for up to 100 shares.
// https://www.interactivebrokers.com/en/pricing/commissions-stocks.php
const IBKR_ORDER = 0.35

export const DEFAULT_BROKER_COST = 2 * IBKR_ORDER

// Only the text is rounded. 4 decimals, so 0.0395% does not look like 0.04%.
const percent = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
})

// In percent, for all four orders: opening and closing on both exchanges.
export function tradeCosts(
  coin: string,
  exchange: ExchangeName,
  feeType: FeeType,
): number {
  return (
    roundTrip(hyperliquidFees(coin), feeType) +
    roundTrip(otherFees(coin, exchange), feeType)
  )
}

function hyperliquidFees(coin: string): keyof typeof FEES {
  if (coin === 'xyz:GOLD') return 'Hyperliquid xyz:GOLD'
  return isXyz(coin) ? 'Hyperliquid xyz' : 'Hyperliquid'
}

function otherFees(coin: string, exchange: ExchangeName): keyof typeof FEES {
  if (isXyz(coin) && exchange === 'Binance') return 'Binance xyz'
  if (isXyz(coin) && exchange === 'Bybit') return 'Bybit xyz'
  return exchange
}

// In percent, for the orders on Hyperliquid: the short, and for coins also the
// spot coin. A real stock or commodity is bought at a broker, which costs
// dollars instead.
export function cashAndCarryCosts(coin: string, feeType: FeeType): number {
  const short = roundTrip(hyperliquidFees(coin), feeType)
  return isXyz(coin) ? short : short + roundTrip('Hyperliquid spot', feeType)
}

// Opening and closing on one exchange.
function roundTrip(exchange: keyof typeof FEES, feeType: FeeType): number {
  const open = feeType === 'mixed' ? 'maker' : feeType
  const close = feeType === 'mixed' ? 'taker' : feeType
  return FEES[exchange][open] + FEES[exchange][close]
}

export function formatFees(
  coin: string,
  exchange: ExchangeName,
  feeType: FeeType,
): string {
  return `${percent.format(tradeCosts(coin, exchange, feeType))}%`
}

export function formatEarnBack(
  coin: string,
  trade: BestTrade,
  feeType: FeeType,
): string {
  const costs = tradeCosts(coin, trade.exchange, feeType)
  const days = daysToEarnBack(costs, trade.profit)
  if (days > 365) return 'over a year'
  return `${days} ${days === 1 ? 'day' : 'days'}`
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
