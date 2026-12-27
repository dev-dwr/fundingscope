<script lang="ts">
  import {
    formatGap,
    formatRate,
    formatUsd,
    gapDirection,
    type Snapshot,
  } from './funding'

  let { snapshot }: { snapshot: Snapshot } = $props()

  // Biggest open interest first.
  const rows = $derived(
    [...snapshot.rows].sort((a, b) => b.openInterestUsd - a.openInterestUsd),
  )
</script>

<div class="scroll">
  <table>
    <thead>
      <tr>
        <th scope="col">Market</th>
        <th scope="col">HL open interest</th>
        <th scope="col">Hyperliquid</th>
        {#each snapshot.exchanges as exchange (exchange)}
          <th scope="col">{exchange}</th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each rows as row (row.coin)}
        <tr>
          <th scope="row">{row.coin}</th>
          <td>{formatUsd(row.openInterestUsd)}</td>
          <td>{formatRate(row.hyperliquid)}</td>
          {#each snapshot.exchanges as exchange (exchange)}
            {@const quote = row.quotes[exchange]}
            <td>
              {#if quote}
                {formatRate(quote.rate)}
                <span class="gap {gapDirection(quote.gap)}">
                  {formatGap(quote.gap)}
                </span>
              {:else}
                <span class="missing">-</span>
              {/if}
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .scroll {
    max-height: calc(100vh - 11rem);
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

  .gap {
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
  .missing {
    color: var(--muted);
  }
</style>