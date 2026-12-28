const STORAGE_KEY = 'fundingscope.minOpenInterest'

export const MIN_OPEN_INTEREST_OPTIONS = [
  { label: 'Any size', value: 0 },
  { label: '$1M+', value: 1_000_000 },
  { label: '$5M+', value: 5_000_000 },
  { label: '$20M+', value: 20_000_000 },
]

export function loadMinOpenInterest(): number {
  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '0')
    const known = MIN_OPEN_INTEREST_OPTIONS.some(({ value }) => value === saved)
    return known ? saved : 0
  } catch {
    return 0
  }
}

export function saveMinOpenInterest(minimum: number): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(minimum))
  } catch (error) {
    console.warn('Could not save the minimum open interest', error)
  }
}
