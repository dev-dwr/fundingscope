<script lang="ts">
  import type { Snippet } from 'svelte'
  import {
    BEST_TRADE_DIGITS,
    describeTrade,
    findBestTrade,
    findBiggestGap,
    formatGap,
    formatRate,
    formatShortUsd,
    formatUsd,
    gapDirection,
    gapStrength,
    isBigEnough,
    OPEN_INTEREST,
    sortRows,
    type Direction,
    type ExchangeName,
    type Row,
    type Sort,
    type SortColumn,
    type View,
  } from '../lib/funding'
  import { displayName } from '../lib/markets'

  type Props = {
    rows: Row[]
    exchanges: ExchangeName[]
    view: View
    minOpenInterest: number
    sort: Sort
    onSort: (sort: Sort) => void
    favorites: Set<string>
    onToggleFavorite: (coin: string) => void
    selected: string | null // the coin with open details
    onSelect: (coin: string, byKeyboard: boolean) => void
    details?: Snippet // shown below the chosen row
  }

  let {
    rows,
    exchanges,
    view,
    minOpenInterest,
    sort,
    onSort,
    favorites,
    onToggleFavorite,
    selected,
    onSelect,
    details,
  }: Props = $props()

  const showsRates = $derived(view !== OPEN_INTEREST)
  const sortedRows = $derived(
    sortRows(rows, sort, exchanges, view, minOpenInterest),
  )
  const columnCount = $derived(exchanges.length + (showsRates ? 5 : 2))

  function sortBy(column: SortColumn) {
    if (sort.column === column) {
      onSort({ column, descending: !sort.descending })
    } else {
      onSort({ column, descending: column !== 'coin' })
    }
  }

  // The buttons in a row have their own clicks. Selecting text is not a click.
  function clickRow(event: MouseEvent, coin: string) {
    if ((event.target as Element).closest('button')) return
    if (getSelection()?.type === 'Range') return
    onSelect(coin, false)
  }

  function sortDirection(column: SortColumn) {
    if (sort.column !== column) return 'none'
    return sort.descending ? 'descending' : 'ascending'
  }
</script>

{#snippet header(column: SortColumn, label: string, className = '')}
  {const direction = $derived(sortDirection(column))}
  <th scope="col" class={className} aria-sort={direction}>
    <button type="button" class="sort" onclick={() => sortBy(column)}>
      <span class="label">
        {label}
        <span class="arrow" aria-hidden="true">
          {direction === 'descending' ? '↓' : direction === 'ascending' ? '↑' : ''}
        </span>
      </span>
    </button>
  </th>
{/snippet}

{#snippet trade(value: string, direction: Direction | null, exchange: ExchangeName)}
  <span class={['value', direction]}>{value}</span>
  {#if direction}
    <span class="sides">{describeTrade(direction, exchange)}</span>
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
          {@render header(
            'bestTrade',
            view.days === null ? 'Biggest gap' : 'Best trade',
          )}
          {@render header('hyperliquid', 'Hyperliquid')}
        {:else}
          {@render header('openInterest', 'Hyperliquid')}
        {/if}
        {#each exchanges as exchange (exchange)}
          {@render header(exchange, exchange)}
        {/each}
        {#if showsRates}
          {@render header('openInterest', 'HL size', 'wide')}
          {@render header('priceSwing', 'Swing', 'wide')}
        {/if}
      </tr>
    </thead>
    <tbody>
      {#each sortedRows as row (row.coin)}
        {const isFavorite = $derived(favorites.has(row.coin))}
        {const best = $derived(
          view.days === null ? null : findBestTrade(row, exchanges, minOpenInterest),
        )}
        {const isOpen = $derived(row.coin === selected)}
        <!-- With the keyboard, the button with the name does the same. -->
        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
        <tr
          class={['market', { open: isOpen }]}
          onclick={(event) => clickRow(event, row.coin)}
        >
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
            <button
              type="button"
              class="name"
              aria-expanded={isOpen}
              aria-controls={isOpen ? 'details' : undefined}
              onclick={(event) => onSelect(row.coin, event.detail === 0)}
            >
              {displayName(row.coin)}
            </button>
          </th>
          {#if showsRates}
            {const biggest = $derived(
              view.days === null
                ? findBiggestGap(row, exchanges, minOpenInterest)
                : null,
            )}
            <td>
              {#if best}
                {@render trade(
                  formatRate(best.profit, BEST_TRADE_DIGITS),
                  best.longHyperliquid ? 'long' : 'short',
                  best.exchange,
                )}
              {:else if biggest}
                {@render trade(
                  formatGap(biggest.gap, view.digits),
                  gapDirection(biggest.gap, view.digits),
                  biggest.exchange,
                )}
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
            <td>{formatRate(row.hyperliquid, view.digits)}</td>
          {:else}
            <td>{@render dollars(row.openInterestUsd)}</td>
          {/if}
          {#each exchanges as exchange (exchange)}
            {const quote = $derived(row.quotes[exchange])}
            {const counts = $derived(
              isBigEnough(quote?.openInterestUsd, minOpenInterest),
            )}
            {#if !showsRates}
              <td class={{ small: !counts }}>
                {@render dollars(quote?.openInterestUsd)}
              </td>
            {:else if !quote}
              <td class="missing">-</td>
            {:else if !counts}
              <td class="small">{formatGap(quote.gap, view.digits)}</td>
            {:else}
              <td
                class={['gap', gapDirection(quote.gap, view.digits)]}
                style:--strength={gapStrength(quote.gap, view)}
              >
                {formatGap(quote.gap, view.digits)}
              </td>
            {/if}
          {/each}
          {#if showsRates}
            <td class="wide">
              {#if row.openInterestUsd !== null}
                {formatShortUsd(row.openInterestUsd)}
              {:else}
                -
              {/if}
            </td>
            <td class="wide">
              {row.dailySwing === undefined ? '-' : formatRate(row.dailySwing, 0)}
            </td>
          {/if}
        </tr>
        {#if isOpen && details}
          <tr>
            <td class="details" colspan={columnCount}>
              <div>{@render details()}</div>
            </td>
          </tr>
        {/if}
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
    container-type: inline-size;
    flex: 1;
    min-width: 0;
    overflow: auto;
    /* So the sticky header and the names never cover a focused button. */
    scroll-padding: 3rem 1rem 1rem 9rem;
    border-top: 1px solid var(--line);
    border-bottom: 1px solid var(--line);
  }

  table {
    width: 100%;
    border-collapse: separate;
    border-spacing: 2px;
    font-size: 0.875rem;
  }

  th,
  td {
    box-sizing: border-box;
    height: 44px;
    padding: 0 0.6rem;
    border-radius: 4px;
    line-height: 1.25;
    text-align: right;
    white-space: nowrap;
  }

  td {
    font-family: var(--numbers);
  }

  /* Keep the header and the coin names visible while scrolling. */
  thead th {
    position: sticky;
    top: 0;
    z-index: 1;
    height: 36px;
    padding: 0;
    border-radius: 0;
    background: var(--background);
    color: var(--muted);
    font-size: 0.8rem;
    font-weight: 500;
  }

  th:first-child {
    position: sticky;
    left: 0;
    z-index: 1;
    border-radius: 0;
    background: var(--background);
    text-align: left;
  }

  tbody th {
    padding: 0;
    border-left: 2px solid transparent;
    font-weight: 600;
  }

  .market {
    cursor: pointer;
  }

  .market:hover .name {
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }

  /* The colored cells keep their color. */
  .open > th,
  .open > td:not(.short, .long) {
    background: var(--line);
  }

  .open > th {
    border-left-color: var(--text);
  }

  /* As wide as the visible part of the table, also when it scrolls sideways. */
  .details {
    padding: 0;
  }

  .details div {
    position: sticky;
    left: 2px;
    width: calc(100cqw - 4px);
  }

  thead th:first-child {
    z-index: 2;
  }

  button {
    border: 0;
    background: none;
    cursor: pointer;
  }

  button:focus-visible {
    outline-offset: -2px;
  }

  .sort {
    width: 100%;
    height: 100%;
    padding: 0 0.6rem;
    text-align: inherit;
  }

  .sort:hover,
  .star:hover,
  [aria-sort='ascending'],
  [aria-sort='descending'] {
    color: var(--text);
  }

  /* The arrow takes no space, so the names line up with the numbers. */
  .label {
    position: relative;
  }

  .arrow {
    position: absolute;
    left: 100%;
  }

  .name {
    height: 44px;
    padding: 0 0.6rem 0 0.2rem;
    font-weight: inherit;
  }

  .star {
    padding: 0.3rem 0.4rem;
    color: var(--muted);
  }

  .star.active {
    color: var(--text);
  }

  .value,
  .sides {
    display: block;
  }

  .value.short {
    color: var(--short);
  }

  .value.long {
    color: var(--long);
  }

  .sides {
    font-family: system-ui, sans-serif;
    font-size: 0.75rem;
  }

  /* At most 50%, so the text stays easy to read. */
  .gap.short {
    background: rgb(var(--short-rgb) / calc(0.08 + 0.42 * var(--strength)));
  }

  .gap.long {
    background: rgb(var(--long-rgb) / calc(0.08 + 0.42 * var(--strength)));
  }

  .sides,
  .small,
  .missing,
  td.wide {
    color: var(--muted);
  }

  .wide {
    display: none;
    font-size: 0.8rem;
  }

  @container (max-width: 900px) {
    td:not(.details),
    .sort {
      padding: 0 0.3rem;
    }
  }

  /* Hidden when the open details leave too little space. */
  @container (min-width: 1080px) {
    .wide {
      display: table-cell;
    }
  }

  .empty {
    color: var(--muted);
    font-family: inherit;
    text-align: center;
  }
</style>
