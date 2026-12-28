<script lang="ts">
  import {
    findBiggestGap,
    findTypicalDay,
    formatGap,
    formatRate,
    formatUsd,
    gapDirection,
    sortRows,
    TYPICAL_DAY_DIGITS,
    type ExchangeName,
    type Quote,
    type Row,
    type Sort,
    type SortColumn,
    type View,
  } from './funding'

  type Props = {
    rows: Row[]
    exchanges: ExchangeName[]
    view: View
    sort: Sort
    favorites: Set<string>
    onToggleFavorite: (coin: string) => void
  }

  let {
    rows,
    exchanges,
    view,
    sort = $bindable(),
    favorites,
    onToggleFavorite,
  }: Props = $props()

  const sortedRows = $derived(sortRows(rows, sort, exchanges))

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
  {@const direction = sortDirection(column)}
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

<div class="scroll">
  <table>
    <thead>
      <tr>
        {@render header('coin', 'Market')}
        {@render header('openInterest', 'HL open interest')}
        {@render header('hyperliquid', 'Hyperliquid')}
        {#each exchanges as exchange (exchange)}
          {@render header(exchange, exchange)}
        {/each}
        {@render header('biggestGap', 'Biggest gap')}
        {#if view.days !== null}
          {@render header('typicalDay', 'Typical day, long HL')}
        {/if}
      </tr>
    </thead>
    <tbody>
      {#each sortedRows as row (row.coin)}
        {@const isFavorite = favorites.has(row.coin)}
        {@const biggest = findBiggestGap(row, exchanges)}
        <tr>
          <th scope="row">
            <button
              type="button"
              class="star"
              class:active={isFavorite}
              aria-pressed={isFavorite}
              aria-label={`Favorite ${row.coin}`}
              onclick={() => onToggleFavorite(row.coin)}
            >
              {isFavorite ? '★' : '☆'}
            </button>
            {row.coin}
          </th>
          <td>
            {#if row.openInterestUsd !== null}
              {formatUsd(row.openInterestUsd)}
            {:else}
              <span class="missing">-</span>
            {/if}
          </td>
          <td>
            {formatRate(row.hyperliquid, view.digits)}
            {#if view.days !== null && row.days !== undefined && row.days < view.days}
              <span class="days">
                {row.days} {row.days === 1 ? 'day' : 'days'}
              </span>
            {/if}
          </td>
          {#each exchanges as exchange (exchange)}
            {@const quote = row.quotes[exchange]}
            <td>
              {#if quote}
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
          {#if view.days !== null}
            {@const typical = findTypicalDay(row, exchanges)}
            <td>
              {#if typical}
                <span class={gapDirection(typical.typicalGap, TYPICAL_DAY_DIGITS)}>
                  {formatGap(typical.typicalGap, TYPICAL_DAY_DIGITS)}
                </span>
                <span class="exchange">{typical.exchange}</span>
                {@render positiveDays(typical)}
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
          {/if}
        </tr>
      {:else}
        <tr>
          <td
            class="empty"
            colspan={exchanges.length + (view.days === null ? 4 : 5)}
          >
            No coins found.
          </td>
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
    padding: 0.6rem 1rem;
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
    padding: 0.7rem 1rem;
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

  .empty {
    padding: 2rem;
    color: var(--muted);
    text-align: center;
  }
</style>