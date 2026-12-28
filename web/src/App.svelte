<script lang="ts">
  import { onMount } from 'svelte'
  import { loadFavorites, saveFavorites } from './lib/favorites'
  import {
    addOpenInterest,
    formatDates,
    HOURLY,
    LIVE,
    loadHistory,
    loadSnapshot,
    PAST_TOTAL,
    PERIODS,
    searchRows,
    VIEWS,
    type History,
    type PastDays,
    type Period,
    type Snapshot,
    type Sort,
    type View,
  } from './lib/funding'
  import FundingTable from './lib/FundingTable.svelte'

  const REFRESH_MS = 10_000
  const HISTORY_REFRESH_MS = 5 * 60_000

  let snapshot = $state.raw<Snapshot | null>(null)
  let failed = $state(false)

  let view = $state.raw<View>(LIVE)
  let history = $state.raw<History | null>(null)
  let historyFailed = $state(false)

  let search = $state('')
  let sort = $state.raw<Sort>({ column: 'openInterest', descending: true })
  let period = $state.raw<Period>(HOURLY)
  let favorites = $state.raw(loadFavorites())
  let favoritesOnly = $state(false)

  const isLive = $derived(view === LIVE)
  const exchanges = $derived((isLive ? snapshot : history)?.exchanges ?? [])
  const allRows = $derived(
    isLive
      ? (snapshot?.rows ?? [])
      : addOpenInterest(history?.rows ?? [], snapshot?.rows ?? []),
  )
  const showTable = $derived(isLive ? snapshot !== null : allRows.length > 0)

  const rows = $derived(
    searchRows(allRows, search).filter(
      (row) => !favoritesOnly || favorites.has(row.coin),
    ),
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
  }

  // Leaving a view cancels its request, so a late answer is never used.
  $effect(() => {
    const { pastDays } = view
    if (pastDays === null) return

    const controller = new AbortController()
    const { signal } = controller

    async function refreshHistory(days: PastDays) {
      try {
        const loaded = await loadHistory(days, signal)
        if (signal.aborted) return
        history = loaded
        historyFailed = false
      } catch (error) {
        if (signal.aborted) return
        console.error(error)
        historyFailed = true
      }
    }

    refreshHistory(pastDays)
    const timer = setInterval(
      () => refreshHistory(pastDays),
      HISTORY_REFRESH_MS,
    )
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
      Funding rates across exchanges. The small number is the gap against
      Hyperliquid.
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
      <label>
        <input type="checkbox" bind:checked={favoritesOnly} />
        Favorites only
      </label>
      {#if isLive}
        <div class="switch periods" role="group" aria-label="Period">
          {#each PERIODS as option (option.label)}
            <button
              type="button"
              aria-pressed={period === option}
              onclick={() => (period = option)}
            >
              {option.label}
            </button>
          {/each}
        </div>
      {/if}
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
      period={isLive ? period : PAST_TOTAL}
      pastDays={view.pastDays}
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

  {#if isLive && snapshot && period !== HOURLY}
    <p class="note">
      This is an estimate: the current hourly rate times {period.hours.toLocaleString(
        'en-US',
      )} hours. Real rates change often, and fees are not included.
    </p>
  {:else if history && showTable}
    <p class="note">
      {formatDates(history)}, full days in UTC. These are payments that were
      really made. A positive gap means that long Hyperliquid and short the
      other exchange earned funding. Fees are not included. “5/7 days” means
      the gap was positive on 5 of the 7 days that both exchanges have. The gap
      uses only those shared days, so it can differ from the two totals.
    </p>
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

  .switch {
    display: flex;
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

  .periods {
    margin-left: auto;
  }

  .warning {
    color: var(--warning);
  }

  .note {
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>