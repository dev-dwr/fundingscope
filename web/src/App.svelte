<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { MediaQuery } from 'svelte/reactivity'
  import Details from './components/Details.svelte'
  import { loadFavorites, saveFavorites } from './lib/favorites'
  import { DEFAULT_BROKER_COST, loadFeeType } from './lib/fees'
  import {
    addLiveData,
    filterByOpenInterest,
    LIVE,
    historyDelay,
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
  import FundingTable from './components/FundingTable.svelte'
  import {
    hasMarketType,
    loadMarketType,
    MARKET_TYPE_OPTIONS,
    saveMarketType,
  } from './lib/markets'
  import {
    loadMinOpenInterest,
    MIN_OPEN_INTEREST_OPTIONS,
    saveMinOpenInterest,
  } from './lib/minOpenInterest'
  import type { SimulationForm } from './lib/simulation'

  const REFRESH_MS = 10_000

  let snapshot = $state.raw<Snapshot | null>(null)
  let failed = $state(false)

  let view = $state.raw<View>(LIVE)
  let history = $state.raw<History | null>(null)
  let historyFailed = $state(false)

  let search = $state('')
  let sort = $state.raw<Sort>({ column: 'bestTrade', descending: true })
  let favorites = $state.raw(loadFavorites())
  let favoritesOnly = $state(false)
  let marketType = $state(loadMarketType())
  let minOpenInterest = $state(loadMinOpenInterest())
  let feeType = $state(loadFeeType())

  let selected = $state<string | null>(null) // the coin with open details
  // Kept here, so it stays when the view, the market or the layout changes.
  let form = $state<SimulationForm>({
    strategy: 'perps',
    money: '1000',
    leverage: '1',
    brokerCost: DEFAULT_BROKER_COST.toFixed(2),
  })

  // The details are next to the table, or below the row on smaller screens.
  const isWide = new MediaQuery('(width > 1200px)')

  // The open interest view uses the live data too.
  const isLive = $derived(view.period === null)
  const exchanges = $derived((isLive ? snapshot : history)?.exchanges ?? [])
  const allRows = $derived(
    isLive
      ? (snapshot?.rows ?? [])
      : addLiveData(history?.rows ?? [], snapshot?.rows ?? []),
  )
  const showTable = $derived(isLive ? snapshot !== null : allRows.length > 0)

  // The open interest view has only dollars to sort by. The chosen order comes
  // back in the next view.
  const shownSort = $derived<Sort>(
    view === OPEN_INTEREST &&
      ['hyperliquid', 'bestTrade', 'priceSwing'].includes(sort.column)
      ? { column: 'openInterest', descending: true }
      : sort,
  )

  const rows = $derived(
    filterByOpenInterest(
      searchRows(allRows, search),
      exchanges,
      minOpenInterest,
    ).filter(
      (row) =>
        hasMarketType(row.coin, marketType) &&
        (!favoritesOnly || favorites.has(row.coin)),
    ),
  )

  const selectedRow = $derived(rows.find((row) => row.coin === selected))
  const waitingText = $derived(
    history || historyFailed
      ? 'No past funding to show yet.'
      : 'Loading past funding...',
  )

  // A filter, the search or new data can hide the chosen market. While a new
  // view is loading there are no rows, and the details stay open.
  $effect(() => {
    if (showTable && !selectedRow) selected = null
  })

  async function toggleDetails(coin: string, byKeyboard: boolean) {
    if (coin === selected) {
      closeDetails()
      return
    }
    selected = coin
    await tick()
    showOpenRow()
    if (isWide.current && byKeyboard) {
      // The details come after the whole table, too far for the Tab key.
      document.getElementById('details')?.focus()
    }
  }

  // On smaller screens the row goes to the top, to make space for the details.
  function showOpenRow() {
    findOpenName()
      ?.closest('tr')
      ?.scrollIntoView({ block: isWide.current ? 'nearest' : 'start' })
  }

  // Every view has its own order, so the chosen row can be somewhere else.
  $effect(() => {
    void view
    if (showTable) showOpenRow()
  })

  function closeDetails() {
    const name = findOpenName()
    selected = null
    name?.focus()
  }

  function findOpenName() {
    return document.querySelector<HTMLElement>('[aria-controls="details"]')
  }

  function closeWithEscape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.isComposing || !selected) return
    // In a search with text, the browser clears the text first.
    const { target } = event
    if (
      target instanceof HTMLInputElement &&
      target.type === 'search' &&
      target.value !== ''
    ) {
      return
    }
    closeDetails()
  }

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
    const { period } = view
    if (period === null) return

    const controller = new AbortController()
    const { signal } = controller
    let timer: ReturnType<typeof setTimeout> | undefined

    async function refreshHistory(period: Period) {
      let loaded: History | null = null
      try {
        loaded = await loadHistory(period, signal)
        if (signal.aborted) return
        history = loaded
        historyFailed = false
      } catch (error) {
        if (signal.aborted) return
        console.error(error)
        historyFailed = true
      }
      timer = setTimeout(() => refreshHistory(period), historyDelay(loaded))
    }

    refreshHistory(period)
    return () => {
      clearTimeout(timer)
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

<svelte:window onkeydown={closeWithEscape} />

{#snippet details()}
  {#if selected}
    <Details
      coin={selected}
      row={selectedRow}
      {waitingText}
      {exchanges}
      {view}
      {history}
      {minOpenInterest}
      pricesAreLive={!failed}
      bind:feeType
      bind:form
      onClose={closeDetails}
    />
  {/if}
{/snippet}

<main>
  <header>
    <h1>Fundingscope</h1>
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
  </header>

  {#if showTable}
    <div class="controls">
      <input
        type="search"
        placeholder="Search by market"
        aria-label="Search by market"
        bind:value={search}
      />
      <select
        aria-label="Type of market"
        bind:value={marketType}
        onchange={() => saveMarketType(marketType)}
      >
        {#each MARKET_TYPE_OPTIONS as option (option.value)}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
      <select
        aria-label="Minimum open interest on both sides"
        bind:value={minOpenInterest}
        onchange={() => saveMinOpenInterest(minOpenInterest)}
      >
        {#each MIN_OPEN_INTEREST_OPTIONS as option (option.value)}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
      <label>
        <input type="checkbox" bind:checked={favoritesOnly} />
        Favorites only
      </label>
      <span>
        <span class="numbers">{rows.length}</span> of
        <span class="numbers">{allRows.length}</span> markets
      </span>
      {#if view !== OPEN_INTEREST}
        <ul class="legend" aria-label="Colors">
          <li class="short">short HL</li>
          <li class="long">long HL</li>
        </ul>
      {/if}
    </div>
  {/if}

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

  <div class="layout">
    {#if showTable}
      <FundingTable
        {rows}
        {exchanges}
        {view}
        {minOpenInterest}
        sort={shownSort}
        onSort={(next) => (sort = next)}
        {favorites}
        onToggleFavorite={toggleFavorite}
        {selected}
        onSelect={toggleDetails}
        details={isWide.current ? undefined : details}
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

    {#if selected && isWide.current}
      {#key selected}
        <div class="side">{@render details()}</div>
      {/key}
    {/if}
  </div>

  {#if showTable}
    <p class="about">
      {view.about}
      {#if view !== OPEN_INTEREST}
        The exchange columns show the gap to Hyperliquid (HL).
      {/if}
      {#if view.days !== null}
        Best trade is the profit on a typical day, before fees.
      {/if}
      {#if isLive && snapshot}
        Updated at
        <span class="numbers"
          >{new Date(snapshot.updatedAt).toLocaleTimeString()}</span
        >.
      {/if}
    </p>
  {/if}
</main>

<style>
  /* The table and the details take the height that is left. */
  main {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    box-sizing: border-box;
    max-width: 1600px;
    height: 100dvh;
    margin: 0 auto;
    padding: 1rem;
  }

  .layout {
    display: flex;
    gap: 1rem;
    min-height: 20rem;
  }

  .layout > p {
    flex: 1;
  }

  /* Scrolls on its own. */
  .side {
    box-sizing: border-box;
    flex: none;
    width: 23rem;
    margin-left: auto;
    overflow: auto;
    border: 1px solid var(--line);
    border-radius: 4px;
  }

  header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 1.5rem;
  }

  h1 {
    margin: 0;
    font-size: 1.15rem;
    font-weight: 600;
  }

  p {
    margin: 0;
  }

  .switch {
    display: flex;
    flex-wrap: wrap;
  }

  .switch button {
    padding: 0.4rem 0.7rem;
    border: 0;
    border-radius: 4px;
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

  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 1rem;
    color: var(--muted);
    font-size: 0.875rem;
  }

  input[type='search'],
  select {
    box-sizing: border-box;
    height: 2rem;
    padding: 0 0.6rem;
    border: 1px solid var(--line);
    border-radius: 4px;
    background: var(--background);
    color: var(--text);
    font: inherit;
  }

  input[type='search'] {
    width: 14rem;
    max-width: 100%;
  }

  input::placeholder {
    color: var(--muted);
    opacity: 1;
  }

  input[type='checkbox'] {
    margin: 0;
    accent-color: var(--text);
  }

  label {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }

  .legend {
    display: flex;
    gap: 1rem;
    margin: 0 0 0 auto;
    padding: 0;
    list-style: none;
  }

  .legend li::before {
    content: '';
    display: inline-block;
    width: 0.7rem;
    height: 0.7rem;
    margin-right: 0.4rem;
    border-radius: 2px;
    vertical-align: -0.05rem;
  }

  .legend .short::before {
    background: rgb(var(--short-rgb));
  }

  .legend .long::before {
    background: rgb(var(--long-rgb));
  }

  .about {
    color: var(--muted);
    font-size: 0.8rem;
  }

  .warning {
    color: var(--warning);
  }
</style>
