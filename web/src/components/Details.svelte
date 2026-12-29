<script lang="ts">
  import { formatEarnBack, formatFees, type FeeType } from '../lib/fees'
  import {
    BEST_TRADE_DIGITS,
    describeTrade,
    findBestTrade,
    findBiggestGap,
    formatGap,
    formatRate,
    formatUsd,
    gapDirection,
    listExchanges,
    OPEN_INTEREST,
    typicalSide,
    type Direction,
    type ExchangeName,
    type History,
    type Row,
    type SimulatedTrade,
    type View,
  } from '../lib/funding'
  import { displayName } from '../lib/markets'
  import Simulation from './Simulation.svelte'
  import type { SimulationForm } from '../lib/simulation'

  type Props = {
    coin: string
    row: Row | undefined // missing while the data of a new view is loading
    waitingText: string // shown while there is no row
    exchanges: ExchangeName[]
    view: View
    history: History | null // null in live views
    minOpenInterest: number
    feeType: FeeType
    form: SimulationForm
    onClose: () => void
  }

  let {
    coin,
    row,
    waitingText,
    exchanges,
    view,
    history,
    minOpenInterest,
    feeType = $bindable(),
    form = $bindable(),
    onClose,
  }: Props = $props()

  const showsRates = $derived(view !== OPEN_INTEREST)
  const showsDays = $derived(view.days !== null)

  const best = $derived(
    row && showsDays ? findBestTrade(row, exchanges, minOpenInterest) : null,
  )
  const biggest = $derived(
    row && showsRates && !showsDays
      ? findBiggestGap(row, exchanges, minOpenInterest)
      : null,
  )
  const headline = $derived.by(
    (): { direction: Direction; exchange: ExchangeName } | null => {
      if (best) {
        const direction = best.longHyperliquid ? 'long' : 'short'
        return { direction, exchange: best.exchange }
      }
      const direction = biggest && gapDirection(biggest.gap, view.digits)
      return direction && biggest
        ? { direction, exchange: biggest.exchange }
        : null
    },
  )

  const simulated = $derived.by((): SimulatedTrade | null => {
    if (!row || !best || !history || view.days === null) return null
    return {
      coin: row.coin,
      exchange: best.exchange,
      longHyperliquid: best.longHyperliquid,
      funding: best.funding,
      fundingDays: best.days ?? 0,
      hyperliquidFunding: row.hyperliquid,
      hyperliquidDays: row.days ?? 0,
      period: history.period,
      periodDays: view.days,
      from: history.from,
    }
  })
</script>

{#snippet fact(label: string, value: string)}
  <div>
    <dt>{label}</dt>
    <dd>{value}</dd>
  </div>
{/snippet}

<!-- The focus moves here when the details open next to the table. -->
<section id="details" aria-labelledby="details-title" tabindex="-1">
  <div class="top">
    <div>
      <h2 id="details-title">{displayName(coin)}</h2>
      {#if headline}
        <p class={headline.direction}>
          {describeTrade(headline.direction, headline.exchange)}
        </p>
      {/if}
    </div>
    <button type="button" onclick={onClose}>Close</button>
  </div>

  {#if !row}
    <p class="muted">{waitingText}</p>
  {:else}
    {#if best}
      <dl class="facts">
        {@render fact(
          'Typical daily profit',
          formatRate(best.profit, BEST_TRADE_DIGITS),
        )}
        {@render fact(
          'Days on this side',
          `${best.profitDays ?? 0}/${best.days ?? 0}`,
        )}
        {@render fact('Fees', formatFees(coin, best.exchange, feeType))}
        {@render fact('To earn back', formatEarnBack(coin, best, feeType))}
      </dl>
    {:else if showsDays}
      <p class="muted">No best trade in this period, so nothing to simulate.</p>
    {:else if showsRates}
      <dl class="facts">
        {@render fact(
          'Biggest gap',
          biggest ? formatGap(biggest.gap, view.digits) : '-',
        )}
        {@render fact('Hyperliquid', formatRate(row.hyperliquid, view.digits))}
      </dl>
    {:else}
      <dl class="facts">
        {@render fact(
          'Hyperliquid',
          row.openInterestUsd === null ? '-' : formatUsd(row.openInterestUsd),
        )}
      </dl>
    {/if}

    {#if showsRates}
      <h3>Price swing, last 30 days</h3>
      <dl class="facts swing">
        {@render fact(
          'Per day',
          row.dailySwing === undefined ? '-' : formatRate(row.dailySwing, 0),
        )}
        {@render fact(
          'Max rise',
          row.maxRise === undefined ? '-' : formatGap(row.maxRise, 0),
        )}
        {@render fact(
          'Max drop',
          row.maxDrop === undefined ? '-' : formatGap(row.maxDrop, 0),
        )}
      </dl>
    {/if}

    <h3 id="exchanges-title">Exchanges</h3>
    <table aria-labelledby="exchanges-title">
      <thead>
        <tr>
          <th scope="col">Name</th>
          {#if showsRates}
            <th scope="col">Total</th>
            <th scope="col">Gap</th>
          {:else}
            <th scope="col">Open interest</th>
          {/if}
          {#if showsDays}
            <th scope="col">Days</th>
          {/if}
        </tr>
      </thead>
      <tbody>
        {#each listExchanges(row, exchanges, view, minOpenInterest) as { exchange, quote, counts } (exchange)}
          <tr class={{ muted: !quote || !counts }}>
            <th scope="row">{exchange}</th>
            {#if !showsRates}
              <td>
                {quote?.openInterestUsd === undefined
                  ? '-'
                  : formatUsd(quote.openInterestUsd)}
              </td>
            {:else if quote}
              <td>{formatRate(quote.rate, view.digits)}</td>
              <td class={counts ? gapDirection(quote.gap, view.digits) : null}>
                {formatGap(quote.gap, view.digits)}
              </td>
            {:else}
              <td>-</td>
              <td>-</td>
            {/if}
            {#if showsDays}
              {const side = $derived(quote ? typicalSide(quote) : null)}
              <td class={counts ? side?.direction : null}>
                {#if side && quote}
                  {side.days ?? 0}/{quote.days ?? 0}
                  <span class="hidden">{side.direction} HL</span>
                {:else}
                  -
                {/if}
              </td>
            {/if}
          </tr>
        {/each}
      </tbody>
    </table>
    {#if showsDays}
      <p class="muted note">
        Days are for the side that earns on a typical day. The gap is the total
        and can have the other color after a few big days.
      </p>
    {/if}

    {#if simulated}
      <h3>Simulation</h3>
      <Simulation trade={simulated} bind:feeType bind:form />
    {:else if !showsDays}
      <p class="muted">
        Open Week, Month or 3 Months to simulate this trade.
      </p>
    {/if}
  {/if}
</section>

<style>
  section {
    padding: 0.75rem 1rem;
    font-family: system-ui, sans-serif;
    font-size: 0.875rem;
    line-height: 1.35;
    text-align: left;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  section:focus-visible {
    outline-offset: -2px;
  }

  .top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
  }

  h2 {
    margin: 0;
    font-size: 1.15rem;
    font-weight: 600;
  }

  h3 {
    margin: 1.25rem 0 0.5rem;
    padding-top: 1rem;
    border-top: 1px solid var(--line);
    font-size: 0.875rem;
    font-weight: 600;
  }

  .top p {
    margin: 0.15rem 0 0;
  }

  button {
    padding: 0.3rem 0.6rem;
    border: 1px solid var(--line);
    border-radius: 4px;
    background: none;
    color: var(--muted);
    cursor: pointer;
  }

  button:hover {
    color: var(--text);
  }

  .facts {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
    margin: 1rem 0 0;
  }

  .swing {
    grid-template-columns: 1fr 1fr 1fr;
    margin: 0;
  }

  dt {
    color: var(--muted);
    font-size: 0.8rem;
  }

  dd {
    margin: 0.1rem 0 0;
    font-family: var(--numbers);
    font-size: 1rem;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th,
  td {
    padding: 0.3rem 0 0.3rem 0.5rem;
    text-align: right;
    white-space: nowrap;
  }

  th:first-child {
    padding-left: 0;
    text-align: left;
  }

  thead th {
    color: var(--muted);
    font-size: 0.8rem;
    font-weight: 500;
  }

  tbody th {
    font-weight: 400;
  }

  td {
    font-family: var(--numbers);
  }

  .short {
    color: var(--short);
  }

  .long {
    color: var(--long);
  }

  .muted {
    color: var(--muted);
  }

  .note {
    margin-bottom: 0;
    font-size: 0.8rem;
  }
</style>
