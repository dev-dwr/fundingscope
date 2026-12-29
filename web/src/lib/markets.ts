const STORAGE_KEY = 'fundingscope.marketType'

// Stocks and commodities come from Hyperliquid's xyz dex.
const XYZ_PREFIX = 'xyz:'

export type MarketType = 'all' | 'crypto' | 'stocks' | 'commodities'

export const MARKET_TYPE_OPTIONS: { label: string; value: MarketType }[] = [
  { label: 'All', value: 'all' },
  { label: 'Crypto', value: 'crypto' },
  { label: 'Stocks', value: 'stocks' },
  { label: 'Commodities', value: 'commodities' },
]

// PAXG is a normal coin that follows gold, so it is crypto too.
const COMMODITIES = new Set(['xyz:GOLD', 'xyz:SILVER', 'xyz:CL', 'PAXG'])

export function isXyz(coin: string): boolean {
  return coin.startsWith(XYZ_PREFIX)
}

// The name on the page. The API and the favorites use the full name.
export function displayName(coin: string): string {
  return isXyz(coin) ? coin.slice(XYZ_PREFIX.length) : coin
}

export function hasMarketType(coin: string, type: MarketType): boolean {
  switch (type) {
    case 'all':
      return true
    case 'crypto':
      return !isXyz(coin)
    case 'stocks':
      return isXyz(coin) && !COMMODITIES.has(coin)
    case 'commodities':
      return COMMODITIES.has(coin)
  }
}

export function loadMarketType(): MarketType {
  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null')
    const known = MARKET_TYPE_OPTIONS.some(({ value }) => value === saved)
    return known ? saved : 'all'
  } catch {
    return 'all'
  }
}

export function saveMarketType(type: MarketType): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(type))
  } catch (error) {
    console.warn('Could not save the market type', error)
  }
}
