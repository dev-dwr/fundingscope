<script lang="ts">
  import { onMount } from 'svelte'
  import FundingTable from './lib/FundingTable.svelte'
  import { loadSnapshot, type Snapshot } from './lib/funding'

  const REFRESH_MS = 10_000

  let snapshot = $state.raw<Snapshot | null>(null)
  let failed = $state(false)

  async function refresh() {
    try {
      snapshot = await loadSnapshot()
      failed = false
    } catch (error) {
      console.error(error)
      failed = true
    }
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
      Hourly funding rates. The small number is the gap against Hyperliquid.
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
    <FundingTable {snapshot} />
  {:else if !failed}
    <p>Loading rates...</p>
  {/if}
</main>

<style>
  main {
    max-width: 1200px;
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

  .warning {
    color: var(--warning);
  }
</style>