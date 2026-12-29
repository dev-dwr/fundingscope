<script lang="ts">
  import { onMount } from 'svelte'
  import {
    cashAndCarryCosts,
    FEE_OPTIONS,
    tradeCosts,
    type FeeType,
  } from './fees'
  import { formatGap, loadPrices, type SimulatedTrade } from './funding'
  import { displayName, isXyz } from './markets'
  import {
    findClosed,
    findClosedShort,
    formatDate,
    formatDollars,
    parseLeverage,
    parseMoney,
    priceMoves,
    simulate,
    simulateCashAndCarry,
    type Closed,
    type Prices,
    type Result,
  } from './simulation'

  type Props = {
    trade: SimulatedTrade
    feeType: FeeType
    onClose: () => void
  }

  let { trade, feeType, onClose }: Props = $props()

  type Strategy = 'perps' | 'carry'

  const STRATEGIES: { label: string; value: Strategy }[] = [
    { label: 'Two perps', value: 'perps' },
    { label: 'Cash and carry', value: 'carry' },
  ]

  // The real stock or commodity can't be bought on Hyperliquid.
  const hasCarry = $derived(!isXyz(trade.coin))
  const strategies = $derived(
    STRATEGIES.filter(({ value }) => hasCarry || value !== 'carry'),
  )

  let dialog: HTMLDialogElement
  let strategy = $state<Strategy>('perps')
  let prices = $state.raw<Prices | null>(null)
  let failed = $state(false)

  // Text and not numbers, so we never change what someone is typing.
  let moneyText = $state('1000')
  let leverageText = $state('1')

  const money = $derived(parseMoney(moneyText))
  const leverage = $derived(parseLeverage(leverageText))

  // Both are always calculated, so their profits can be compared.
  const closed = $derived<Record<Strategy, Closed | null>>({
    perps: prices && leverage !== null ? findClosed(prices, leverage) : null,
    carry:
      prices && leverage !== null ? findClosedShort(prices, leverage) : null,
  })
  const results = $derived<Record<Strategy, Result> | null>(
    money !== null && leverage !== null
      ? {
          perps: simulate({
            total: money,
            leverage,
            funding: trade.funding,
            costs: tradeCosts(trade.coin, trade.exchange, feeType) / 100,
          }),
          carry: simulateCashAndCarry({
            total: money,
            leverage,
            funding: trade.hyperliquidFunding,
            costs: cashAndCarryCosts(feeType) / 100,
          }),
        }
      : null,
  )
  const selectedClosed = $derived(closed[strategy])
  const selectedResult = $derived(results?.[strategy])
  const moves = $derived(prices && priceMoves(prices))
  const feeLabel = $derived(
    FEE_OPTIONS.find(({ value }) => value === feeType)?.label.toLowerCase(),
  )

  // A new day can start between loading the table and opening the panel.
  const otherDays = $derived(
    prices !== null && Date.parse(prices.from) !== Date.parse(trade.from),
  )

  onMount(() => {
    dialog.showModal() // the browser closes it with the Esc key

    const controller = new AbortController()
    const { signal } = controller
    loadPrices(trade.coin, trade.period, signal)
      .then((loaded) => {
        if (!signal.aborted) prices = loaded
      })
      .catch((error) => {
        if (signal.aborted) return
        console.error(error)
        failed = true
      })
    return () => controller.abort()
  })

  // The content fills the whole dialog, so only a press outside hits the
  // dialog itself. A click would also close it after selecting text.
  function closeOutside(event: PointerEvent) {
    if (event.target === dialog) dialog.close()
  }
</script>

<dialog
  bind:this={dialog}
  aria-labelledby="simulation-title"
  onclose={onClose}
  onpointerdown={closeOutside}
>
  <div class="content">
    <div class="top">
      <h2 id="simulation-title">Simulate {displayName(trade.coin)}</h2>
      <button type="button" onclick={() => dialog.close()}>Close</button>
    </div>

    {#if hasCarry}
      <div class="switch" role="group" aria-label="Strategy">
        {#each strategies as option (option.value)}
          <button
            type="button"
            aria-pressed={strategy === option.value}
            onclick={() => (strategy = option.value)}
          >
            {option.label}
          </button>
        {/each}
      </div>
    {/if}

    <p class="muted">
      {#if strategy === 'carry'}
        Buy the coin (spot) and short the same amount on Hyperliquid. Leverage is
        only for the short.
      {:else if trade.longHyperliquid}
        Long Hyperliquid, short {trade.exchange}.
      {:else}
        Short Hyperliquid, long {trade.exchange}.
      {/if}
      Opened at the start of the last {trade.periodDays} full days and left alone.
    </p>

    <div class="inputs">
      <label>
        Total money in $
        <input
          type="text"
          inputmode="decimal"
          autocomplete="off"
          aria-invalid={money === null}
          bind:value={moneyText}
        />
      </label>
      <label>
        Leverage, 1 to 10
        <input
          type="text"
          inputmode="decimal"
          autocomplete="off"
          aria-invalid={leverage === null}
          bind:value={leverageText}
        />
      </label>
    </div>

    <div aria-live="polite">
      {#if money === null}
        <p class="hint">Money must be a number above 0, like 1000 or 1000.50.</p>
      {/if}
      {#if leverage === null}
        <p class="hint">Leverage must be a number from 1 to 10, like 2 or 2.5.</p>
      {/if}

      {#if failed}
        <p class="hint">Can’t load the prices. Close this and try again.</p>
      {:else if !prices || !moves}
        <p class="muted">Loading prices...</p>
      {:else if otherDays}
        <p class="hint">
          A new day has just started. Close this and try again in a few minutes.
        </p>
      {:else}
        {#if selectedClosed}
          <p class="closed">
            {#if selectedClosed.side === 'both'}
              Both sides would have been closed on
              {formatDate(selectedClosed.date)}, the short at about
              {formatGap(selectedClosed.limit, 0)} and the long at about
              {formatGap(-selectedClosed.limit, 0)}
            {:else}
              The {selectedClosed.side} would have been closed on
              {formatDate(selectedClosed.date)}, at about
              {formatGap(
                selectedClosed.side === 'short'
                  ? selectedClosed.limit
                  : -selectedClosed.limit,
                0,
              )}
            {/if}
          </p>
        {:else if selectedResult}
          <dl>
            {#if strategy === 'carry'}
              <dt>Position, spot and short each</dt>
              <dd>{formatDollars(selectedResult.position)}</dd>
            {/if}
            <dt>Funding earned</dt>
            <dd>{formatDollars(selectedResult.funding)}</dd>
            <dt>
              Fees, {feeLabel}{#if strategy === 'carry'}, plus spot{/if}
            </dt>
            <dd>{formatDollars(selectedResult.fees)}</dd>
          </dl>
        {/if}

        {#if results}
          <dl class="compare">
            {#each strategies as { label, value } (value)}
              {const { profit, profitRate } = $derived(results[value])}
              {const closing = $derived(closed[value])}
              <div class={{ selected: strategy === value }}>
                <dt>{label}, profit</dt>
                {#if closing}
                  <dd class="lower">Closed {formatDate(closing.date)}</dd>
                {:else}
                  <dd class={profit < 0 ? 'lower' : 'higher'}>
                    {formatDollars(profit)}
                    <span>{formatGap(profitRate, 2)}</span>
                  </dd>
                {/if}
              </div>
            {/each}
          </dl>
        {/if}

        <dl>
          <dt>Highest price since the start</dt>
          <dd>{formatGap(moves.highest, 1)}</dd>
          <dt>Lowest price since the start</dt>
          <dd>{formatGap(moves.lowest, 1)}</dd>
        </dl>

        {#if trade.fundingDays < trade.periodDays}
          <p class="hint">
            Two perps: funding covers {trade.fundingDays} of {trade.periodDays}
            days.
          </p>
        {/if}
        {#if hasCarry && trade.hyperliquidDays < trade.periodDays}
          <p class="hint">
            Cash and carry: funding covers {trade.hyperliquidDays} of
            {trade.periodDays} days.
          </p>
        {/if}
        {#if prices.days.length < trade.periodDays}
          <p class="hint">
            Prices cover {prices.days.length} of {trade.periodDays} days, from
            {formatDate(prices.days[0].date)}.
          </p>
        {/if}
      {/if}
    </div>

    <p class="muted note">
      Simple estimate from past data. Exchanges close positions earlier than
      this. No money is moved between the two sides.
      {#if strategy === 'carry'}
        Both sides on Hyperliquid, standard fees.
      {/if}
    </p>
  </div>
</dialog>

<style>
  dialog {
    width: 28rem;
    max-width: calc(100vw - 2rem);
    box-sizing: border-box;
    padding: 0;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: var(--panel);
    color: var(--text);
  }

  dialog::backdrop {
    background: rgb(0 0 0 / 60%);
  }

  .content {
    padding: 1.25rem;
    overflow-wrap: anywhere;
  }

  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }

  h2 {
    margin: 0;
    font-size: 1.25rem;
  }

  button,
  input {
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--background);
  }

  button {
    padding: 0.35rem 0.75rem;
    cursor: pointer;
  }

  .switch {
    display: flex;
    margin-top: 1rem;
    padding: 0.2rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--background);
  }

  .switch button {
    flex: 1;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--muted);
  }

  .switch button:hover {
    color: var(--text);
  }

  .switch button[aria-pressed='true'] {
    background: var(--line);
    color: var(--text);
  }

  .inputs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
  }

  input {
    width: 100%;
    box-sizing: border-box;
    margin-top: 0.3rem;
    padding: 0.55rem 0.8rem;
  }

  input[aria-invalid='true'] {
    border-color: var(--warning);
  }

  dl {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.4rem 1rem;
    margin: 1rem 0;
    font-variant-numeric: tabular-nums;
  }

  dt,
  .muted {
    color: var(--muted);
  }

  dd {
    margin: 0;
    text-align: right;
  }

  .compare {
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }

  .compare div {
    padding: 0.75rem;
    border: 1px solid var(--line);
    border-radius: 8px;
  }

  .compare .selected {
    border-color: var(--muted);
  }

  .compare dd {
    margin-top: 0.3rem;
    font-size: 1.15rem;
    font-weight: 600;
    text-align: left;
  }

  .compare span {
    display: block;
    font-size: 0.85rem;
    font-weight: 400;
  }

  .higher {
    color: var(--higher);
  }

  .lower,
  .closed {
    color: var(--lower);
  }

  .closed {
    padding: 0.75rem;
    border: 1px solid var(--lower);
    border-radius: 8px;
  }

  .hint {
    color: var(--warning);
  }

  .note {
    margin-bottom: 0;
    font-size: 0.85rem;
  }
</style>
