<script lang="ts">
  import { onMount } from 'svelte'
  import { loadFavorites, saveFavorites } from './lib/favorites'
  import { FEE_OPTIONS, loadFeeType, saveFeeType } from './lib/fees'
  import {
    addOpenInterest,
    filterByOpenInterest,
    formatDates,
    LIVE,
    loadHistory,
    loadSnapshot,
    OPEN_INTEREST,
    searchRows,
    VIEWS,
    type History,
    type Period,
    type Snapshot,
    type Sort,
    type View,
  } from './lib/funding'
  import FundingTable from './lib/FundingTable.svelte'
  import {
    loadMinOpenInterest,
    MIN_OPEN_INTEREST_OPTIONS,
    saveMinOpenInterest,
  } from './lib/minOpenInterest'

  const REFRESH_MS = 10_000
  const HISTORY_REFRESH_MS = 5 * 60_000

  let snapshot = $state.raw<Snapshot | null>(null)
  let failed = $state(false)

  let view = $state.raw<View>(LIVE)
  let history = $state.raw<History | null>(null)
  let historyFailed = $state(false)

  let search = $state('')
  let sort = $state.raw<Sort>({ column: 'openInterest', descending: true })
  let favorites = $state.raw(loadFavorites())
  let favoritesOnly = $state(false)
  let minOpenInterest = $state(loadMinOpenInterest())
  let feeType = $state(loadFeeType())

  // The open interest view uses the live data too.
  const isLive = $derived(view.period === null)
  const exchanges = $derived((isLive ? snapshot : history)?.exchanges ?? [])
  const allRows = $derived(
    isLive
      ? (snapshot?.rows ?? [])
      : addOpenInterest(history?.rows ?? [], snapshot?.rows ?? []),
  )
  const showTable = $derived(isLive ? snapshot !== null : allRows.length > 0)

  const rows = $derived(
    filterByOpenInterest(
      searchRows(allRows, search),
      exchanges,
      minOpenInterest,
    ).filter((row) => !favoritesOnly || favorites.has(row.coin)),
  )

  async function refresh() {
    try {
      snapshot = await loadSnapshot()
      failed = false
    } catch (error) {
      console.error(error)
      failed = true
    }
  }

  function chooseView(next: View) {
    if (next === view) return
    view = next
    history = null // never show old numbers under the new label
    historyFailed = false
    const { column } = sort
    const missing =
      (next.days === null && column === 'bestTrade') ||
      (next === OPEN_INTEREST &&
        (column === 'hyperliquid' || column === 'biggestGap'))
    if (missing) {
      sort = { column: 'openInterest', descending: true } // no such column here
    }
  }

  // Leaving a view cancels its request, so a late answer is never used.
  $effect(() => {
    const { period } = view
    if (period === null) return

    const controller = new AbortController()
    const { signal } = controller

    async function refreshHistory(period: Period) {
      try {
        const loaded = await loadHistory(period, signal)
        if (signal.aborted) return
        history = loaded
        historyFailed = false
      } catch (error) {
        if (signal.aborted) return
        console.error(error)
        historyFailed = true
      }
    }

    refreshHistory(period)
    const timer = setInterval(() => refreshHistory(period), HISTORY_REFRESH_MS)
    return () => {
      clearInterval(timer)
      controller.abort()
    }
  })

  function toggleFavorite(coin: string) {
    const next = new Set(favorites)
    if (next.has(coin)) {
      next.delete(coin)
    } else {
      next.add(coin)
    }
    favorites = next
    saveFavorites(next)
  }

  onMount(() => {
    refresh()
    const timer = setInterval(refresh, REFRESH_MS)
    return () => clearInterval(timer)
  })
</script>

<main>
  <header>
    <h1>Fundingscope</h1>
    <p>
      {view.about}
      {#if view !== OPEN_INTEREST}
        The small number is the gap against Hyperliquid.
      {/if}
      {#if isLive && snapshot}
        Updated at {new Date(snapshot.updatedAt).toLocaleTimeString()}.
      {/if}
    </p>
  </header>

  <div class="controls">
    <div class="switch" role="group" aria-label="View">
      {#each VIEWS as option (option.label)}
        <button
          type="button"
          aria-pressed={view === option}
          onclick={() => chooseView(option)}
        >
          {option.label}
        </button>
      {/each}
    </div>
    {#if showTable}
      <input
        type="search"
        placeholder="Search by market"
        aria-label="Search by market"
        bind:value={search}
      />
      <select
        aria-label="Minimum open interest on both sides"
        bind:value={minOpenInterest}
        onchange={() => saveMinOpenInterest(minOpenInterest)}
      >
        {#each MIN_OPEN_INTEREST_OPTIONS as option (option.value)}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
      {#if view.days !== null}
        <select
          aria-label="Fees for the best trade"
          bind:value={feeType}
          onchange={() => saveFeeType(feeType)}
        >
          {#each FEE_OPTIONS as option (option.value)}
            <option value={option.value}>{option.label}</option>
          {/each}
        </select>
      {/if}
      <label>
        <input type="checkbox" bind:checked={favoritesOnly} />
        Favorites only
      </label>
      <span class="count">{rows.length} of {allRows.length} coins</span>
    {/if}
  </div>

  {#if isLive && failed}
    <p class="warning" role="alert">
      {snapshot
        ? 'Can’t load new rates. You are seeing older ones.'
        : 'Rates are not ready yet. Trying again in a few seconds.'}
    </p>
  {:else if !isLive && historyFailed}
    <p class="warning" role="alert">
      {history
        ? 'Can’t load new past funding. You are seeing older data.'
        : 'Can’t load past funding. Trying again in 5 minutes.'}
    </p>
  {/if}

  {#if showTable}
    <FundingTable
      {rows}
      {exchanges}
      {view}
      {minOpenInterest}
      {feeType}
      bind:sort
      {favorites}
      onToggleFavorite={toggleFavorite}
    />
  {:else if isLive && !failed}
    <p>Loading rates...</p>
  {:else if history}
    <p>
      No past funding yet. The first load can take about an hour. This page
      checks again every 5 minutes.
    </p>
  {:else if !isLive && !historyFailed}
    <p>Loading past funding...</p>
  {/if}

  {#if showTable && minOpenInterest > 0}
    <p class="note">
      Dimmed cells are below the minimum open interest, or their open interest
      is unknown. They don’t count in the biggest gap or the best trade.
    </p>
  {/if}

  {#if history && showTable}
    <p class="note">
      {formatDates(history)}. These are payments that were really made. A
      positive gap means that long Hyperliquid and short the other exchange
      earned funding. Fees are not included.
      {#if view.days !== null}
        “5/7 days” means the gap was positive on 5 of the 7 days that both
        exchanges have. The gap uses only those shared days, so it can differ
        from the two totals. “Best trade” shows the exchange with
        the typical daily gap furthest from zero, the direction that earned
        funding, and the days with a gap on that side.
      {/if}
    </p>
    {#if view.days !== null}
      <p class="note">
        The fees under “Best trade” are for all four orders: opening and closing
        on both exchanges. “Maker in, taker out” means opening with maker orders
        and closing with taker orders. They are standard fees without discounts,
        and they can change. Price differences and slippage are not included.
        The days to earn back are the fees divided by the typical daily profit,
        rounded up. They do not depend on leverage.
      </p>
    {/if}
  {/if}
</main>

<style>
  main {
    max-width: 1280px;
    margin: 0 auto;
    padding: 1.5rem 1rem;
  }

  h1 {
    margin: 0;
    font-size: 1.75rem;
  }

  header p {
    margin: 0.35rem 0 1.25rem;
    color: var(--muted);
  }

  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem 1.25rem;
    margin-bottom: 1rem;
  }

  input[type='search'] {
    width: 16rem;
    max-width: 100%;
    box-sizing: border-box;
    padding: 0.55rem 0.8rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--panel);
  }

  select {
    padding: 0.55rem 0.8rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--panel);
    color: var(--text);
    font: inherit;
  }

  .count {
    color: var(--muted);
  }

  .switch {
    display: flex;
    flex-wrap: wrap;
    padding: 0.2rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--panel);
  }

  .switch button {
    padding: 0.35rem 0.75rem;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--muted);
    cursor: pointer;
  }

  .switch button:hover {
    color: var(--text);
  }

  .switch button[aria-pressed='true'] {
    background: var(--line);
    color: var(--text);
  }

  .warning {
    color: var(--warning);
  }

  .note {
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>