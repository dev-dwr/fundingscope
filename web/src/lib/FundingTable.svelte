<script lang="ts">
  import { formatCosts, type FeeType } from './fees'
  import {
    BEST_TRADE_DIGITS,
    findBestTrade,
    findBiggestGap,
    formatGap,
    formatRate,
    formatUsd,
    gapDirection,
    isBigEnough,
    OPEN_INTEREST,
    sortRows,
    type BestTrade,
    type ExchangeName,
    type Quote,
    type Row,
    type Sort,
    type SortColumn,
    type View,
  } from './funding'
  import { displayName } from './markets'

  type Props = {
    rows: Row[]
    exchanges: ExchangeName[]
    view: View
    minOpenInterest: number
    feeType: FeeType
    sort: Sort
    favorites: Set<string>
    onToggleFavorite: (coin: string) => void
    onSimulate: (row: Row, trade: BestTrade) => void
  }

  let {
    rows,
    exchanges,
    view,
    minOpenInterest,
    feeType,
    sort = $bindable(),
    favorites,
    onToggleFavorite,
    onSimulate,
  }: Props = $props()

  const showsRates = $derived(view !== OPEN_INTEREST)
  const sortedRows = $derived(
    sortRows(rows, sort, exchanges, view, minOpenInterest),
  )
  const columnCount = $derived(
    exchanges.length + (showsRates ? 4 : 2) + (view.days === null ? 0 : 2),
  )

  function sortBy(column: SortColumn) {
    if (sort.column === column) {
      sort = { column, descending: !sort.descending }
    } else {
      sort = { column, descending: column !== 'coin' }
    }
  }

  function sortDirection(column: SortColumn) {
    if (sort.column !== column) return 'none'
    return sort.descending ? 'descending' : 'ascending'
  }
</script>

{#snippet header(column: SortColumn, label: string)}
  {const direction = $derived(sortDirection(column))}
  <th scope="col" aria-sort={direction}>
    <button type="button" class="sort" onclick={() => sortBy(column)}>
      {label}
      <span class="arrow" aria-hidden="true">
        {direction === 'descending' ? '↓' : direction === 'ascending' ? '↑' : ''}
      </span>
    </button>
  </th>
{/snippet}

{#snippet positiveDays(quote: Quote)}
  {#if view.days !== null}
    <span class="days">{quote.positiveDays}/{quote.days} days</span>
  {/if}
{/snippet}

{#snippet dollars(value: number | null | undefined)}
  {#if value != null}
    {formatUsd(value)}
  {:else}
    <span class="missing">-</span>
  {/if}
{/snippet}

<div class="scroll">
  <table>
    <thead>
      <tr>
        {@render header('coin', 'Market')}
        {#if showsRates}
          {@render header('openInterest', 'HL open interest')}
          {@render header('hyperliquid', 'Hyperliquid')}
        {:else}
          {@render header('openInterest', 'Hyperliquid')}
        {/if}
        {#each exchanges as exchange (exchange)}
          {@render header(exchange, exchange)}
        {/each}
        {#if showsRates}
          {@render header('biggestGap', 'Biggest gap')}
        {/if}
        {#if view.days !== null}
          {@render header('bestTrade', 'Best trade')}
          {@render header('priceSwing', 'Price swing, 30 days')}
        {/if}
      </tr>
    </thead>
    <tbody>
      {#each sortedRows as row (row.coin)}
        {const isFavorite = $derived(favorites.has(row.coin))}
        <tr>
          <th scope="row">
            <button
              type="button"
              class={['star', { active: isFavorite }]}
              aria-pressed={isFavorite}
              aria-label={`Favorite ${displayName(row.coin)}`}
              onclick={() => onToggleFavorite(row.coin)}
            >
              {isFavorite ? '★' : '☆'}
            </button>
            {displayName(row.coin)}
          </th>
          <td>{@render dollars(row.openInterestUsd)}</td>
          {#if showsRates}
            <td>
              {formatRate(row.hyperliquid, view.digits)}
              {#if view.days !== null && row.days !== undefined && row.days < view.days}
                <span class="days">
                  {row.days} {row.days === 1 ? 'day' : 'days'}
                </span>
              {/if}
            </td>
          {/if}
          {#each exchanges as exchange (exchange)}
            {const quote = $derived(row.quotes[exchange])}
            <td
              class={{
                dimmed: !isBigEnough(quote?.openInterestUsd, minOpenInterest),
              }}
            >
              {#if !showsRates}
                {@render dollars(quote?.openInterestUsd)}
              {:else if quote}
                {formatRate(quote.rate, view.digits)}
                <span class="gap {gapDirection(quote.gap, view.digits)}">
                  {formatGap(quote.gap, view.digits)}
                </span>
                {@render positiveDays(quote)}
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
          {/each}
          {#if showsRates}
            {const biggest = $derived(findBiggestGap(row, exchanges, minOpenInterest))}
            <td>
              {#if biggest}
                <span class={gapDirection(biggest.gap, view.digits)}>
                  {formatGap(biggest.gap, view.digits)}
                </span>
                <span class="exchange">{biggest.exchange}</span>
                {@render positiveDays(biggest)}
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
          {/if}
          {#if view.days !== null}
            {const best = $derived(findBestTrade(row, exchanges, minOpenInterest))}
            <td>
              {#if best}
                {formatRate(best.profit, BEST_TRADE_DIGITS)}
                <span class="exchange">
                  {#if best.longHyperliquid}
                    long HL, short {best.exchange}
                  {:else}
                    short HL, long {best.exchange}
                  {/if}
                </span>
                <span class="days">{best.profitDays}/{best.days} days</span>
                <span class="days">{formatCosts(row.coin, best, feeType)}</span>
                <button
                  type="button"
                  class="simulate"
                  aria-label={`Simulate ${displayName(row.coin)}`}
                  onclick={() => onSimulate(row, best)}
                >
                  Simulate
                </button>
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
            <td>
              {#if row.dailySwing !== undefined && row.maxRise !== undefined && row.maxDrop !== undefined}
                {formatRate(row.dailySwing, 0)} per day
                <span class="days">max rise {formatGap(row.maxRise, 0)}</span>
                <span class="days">max drop {formatGap(row.maxDrop, 0)}</span>
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
          {/if}
        </tr>
      {:else}
        <tr>
          <td class="empty" colspan={columnCount}>No markets found.</td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .scroll {
    max-height: calc(100vh - 15rem);
    min-height: 20rem;
    overflow: auto;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: var(--panel);
  }

  table {
    width: 100%;
    border-collapse: separate;
    border-spacing: 0;
    font-variant-numeric: tabular-nums;
  }

  th,
  td {
    padding: 0.6rem 0.4rem;
    border-bottom: 1px solid var(--line);
    text-align: right;
    white-space: nowrap;
  }

  /* Keep the header and the coin names visible while scrolling. */
  thead th {
    position: sticky;
    top: 0;
    z-index: 1;
    padding: 0;
    background: var(--panel);
    color: var(--muted);
    font-size: 0.85rem;
    font-weight: 500;
  }

  th:first-child {
    position: sticky;
    left: 0;
    z-index: 1; /* above dimmed cells */
    background: var(--panel);
    text-align: left;
  }

  thead th:first-child {
    z-index: 2;
  }

  button {
    border: 0;
    background: none;
    cursor: pointer;
  }

  .sort {
    width: 100%;
    padding: 0.7rem 0.4rem;
    text-align: inherit;
  }

  .sort:hover,
  .star:hover {
    color: var(--text);
  }

  .arrow {
    display: inline-block;
    width: 0.8em;
  }

  .star {
    padding: 0.2rem 0.4rem 0.2rem 0;
    color: var(--muted);
  }

  .star.active {
    color: var(--warning);
  }

  .simulate {
    margin-top: 0.25rem;
    padding: 0.1rem 0.5rem;
    border: 1px solid var(--line);
    border-radius: 6px;
    color: var(--muted);
    font-size: 0.8rem;
  }

  .simulate:hover {
    color: var(--text);
  }

  .gap,
  .days,
  .exchange {
    display: block;
    font-size: 0.8rem;
  }

  .higher {
    color: var(--higher);
  }

  .lower {
    color: var(--lower);
  }

  .same,
  .missing,
  .days,
  .exchange {
    color: var(--muted);
  }

  .dimmed {
    opacity: 0.4;
  }

  .empty {
    padding: 2rem;
    color: var(--muted);
    text-align: center;
  }
</style>