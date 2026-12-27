<script lang="ts">
  import { onMount } from 'svelte'
  import { loadFavorites, saveFavorites } from './lib/favorites'
  import {
    HOURLY,
    loadSnapshot,
    PERIODS,
    searchRows,
    type Period,
    type Snapshot,
  } from './lib/funding'
  import FundingTable from './lib/FundingTable.svelte'

  const REFRESH_MS = 10_000

  let snapshot = $state.raw<Snapshot | null>(null)
  let failed = $state(false)

  let search = $state('')
  let period = $state.raw<Period>(HOURLY)
  let favorites = $state.raw(loadFavorites())
  let favoritesOnly = $state(false)

  const rows = $derived(
    searchRows(snapshot?.rows ?? [], search).filter(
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
      {#if snapshot}
        Updated at {new Date(snapshot.updatedAt).toLocaleTimeString()}.
      {/if}
    </p>
  </header>

  {#if failed}
    <p class="warning" role="alert">
      {snapshot
        ? 'Can’t load new rates. You are seeing older ones.'
        : 'Rates are not ready yet. Trying again in a few seconds.'}
    </p>
  {/if}

  {#if snapshot}
    <div class="controls">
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
      <div class="periods" role="group" aria-label="Period">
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
    </div>

    <FundingTable
      {rows}
      exchanges={snapshot.exchanges}
      {period}
      {favorites}
      onToggleFavorite={toggleFavorite}
    />

    {#if period !== HOURLY}
      <p class="note">
        This is an estimate: the current hourly rate times {period.hours.toLocaleString(
          'en-US',
        )} hours. Real rates change often, and fees are not included.
      </p>
    {/if}
  {:else if !failed}
    <p>Loading rates...</p>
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

  .periods {
    display: flex;
    margin-left: auto;
    padding: 0.2rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--panel);
  }

  .periods button {
    padding: 0.35rem 0.75rem;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--muted);
    cursor: pointer;
  }

  .periods button:hover {
    color: var(--text);
  }

  .periods button[aria-pressed='true'] {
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