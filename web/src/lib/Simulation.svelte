<script lang="ts">
  import { onMount } from 'svelte'
  import {
    cashAndCarryCosts,
    DEFAULT_BROKER_COST,
    FEE_OPTIONS,
    formatCosts,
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
    parseBrokerCost,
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
  const usesBroker = $derived(isXyz(trade.coin))

  let dialog: HTMLDialogElement
  let strategy = $state<Strategy>('perps')
  let prices = $state.raw<Prices | null>(null)
  let failed = $state(false)

  // Text and not numbers, so we never change what someone is typing.
  let moneyText = $state('1000')
  let leverageText = $state('1')
  let brokerText = $state(DEFAULT_BROKER_COST.toFixed(2))

  const money = $derived(parseMoney(moneyText))
  const leverage = $derived(parseLeverage(leverageText))
  const brokerCost = $derived(parseBrokerCost(brokerText))

  // In dollars. Null when the broker cost is not a number we can use.
  const fixedCosts = $derived(usesBroker ? brokerCost : 0)

  // Both are always calculated, so their profits can be compared.
  const closed = $derived<Record<Strategy, Closed | null>>({
    perps: prices && leverage !== null ? findClosed(prices, leverage) : null,
    carry:
      prices && leverage !== null ? findClosedShort(prices, leverage) : null,
  })
  const results = $derived<Record<Strategy, Result | null> | null>(
    money !== null && leverage !== null
      ? {
          perps: simulate({
            total: money,
            leverage,
            funding: trade.funding,
            costs: tradeCosts(trade.coin, trade.exchange, feeType) / 100,
          }),
          carry:
            fixedCosts === null
              ? null
              : simulateCashAndCarry({
                  total: money,
                  leverage,
                  funding: trade.hyperliquidFunding,
                  costs: cashAndCarryCosts(trade.coin, feeType) / 100,
                  fixedCosts,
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

    <div class="switch" role="group" aria-label="Strategy">
      {#each STRATEGIES as option (option.value)}
        <button
          type="button"
          aria-pressed={strategy === option.value}
          onclick={() => (strategy = option.value)}
        >
          {option.label}
        </button>
      {/each}
    </div>

    <p class="muted">
      {#if strategy === 'carry' && usesBroker}
        Buy the real asset and short the same amount on Hyperliquid. Leverage is
        only for the short.
      {:else if strategy === 'carry'}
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
      {#if strategy === 'carry' && usesBroker}
        <label class="wide">
          Broker cost to buy and sell, in $
          <input
            type="text"
            inputmode="decimal"
            autocomplete="off"
            aria-invalid={brokerCost === null}
            bind:value={brokerText}
          />
        </label>
      {/if}
    </div>

    <div aria-live="polite">
      {#if money === null}
        <p class="hint">Money must be a number above 0, like 1000 or 1000.50.</p>
      {/if}
      {#if leverage === null}
        <p class="hint">Leverage must be a number from 1 to 10, like 2 or 2.5.</p>
      {/if}
      {#if brokerCost === null}
        <p class="hint">
          Broker cost must be a number from 0 to 1000, like 0.70 or 5.
        </p>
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
              <dt>Position, {usesBroker ? 'asset' : 'spot'} and short each</dt>
              <dd>{formatDollars(selectedResult.position)}</dd>
            {/if}
            <dt>Funding earned</dt>
            <dd>{formatDollars(selectedResult.funding)}</dd>
            <dt>
              Fees, {feeLabel}{#if strategy === 'carry'}, plus {usesBroker
                  ? 'broker'
                  : 'spot'}{/if}
            </dt>
            <dd>{formatDollars(selectedResult.fees)}</dd>
          </dl>
        {/if}

        {#if results}
          <dl class="compare">
            {#each STRATEGIES as { label, value } (value)}
              {const result = $derived(results[value])}
              {const closing = $derived(closed[value])}
              <div class={{ selected: strategy === value }}>
                <dt>{label}, profit</dt>
                {#if closing}
                  <dd class="loss">Closed {formatDate(closing.date)}</dd>
                {:else if !result}
                  <dd>–</dd>
                {:else}
                  <dd class={result.profit < 0 ? 'loss' : 'profit'}>
                    {formatDollars(result.profit)}
                    <span>{formatGap(result.profitRate, 2)}</span>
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
        {#if trade.hyperliquidDays < trade.periodDays}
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

    <dl class="details">
      {#if strategy === 'perps'}
        <div>
          <dt>This direction earned on</dt>
          <dd>{trade.profitDays ?? 0}/{trade.fundingDays} days</dd>
        </div>
        <div>
          <dt>Costs</dt>
          <dd>{formatCosts(trade.coin, trade, feeType)}</dd>
        </div>
      {/if}
      <div>
        <dt>Max rise, last 30 days</dt>
        <dd>{trade.maxRise === undefined ? '-' : formatGap(trade.maxRise, 0)}</dd>
      </div>
      <div>
        <dt>Max drop, last 30 days</dt>
        <dd>{trade.maxDrop === undefined ? '-' : formatGap(trade.maxDrop, 0)}</dd>
      </div>
    </dl>

    <p class="muted note">
      Simple estimate from past data. Exchanges close positions earlier than
      this. No money is moved between the two sides.
      {#if strategy === 'carry' && !usesBroker}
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
    border-radius: 6px;
    background: var(--background);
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
    border-radius: 4px;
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
    border-radius: 4px;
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
    font-family: var(--numbers);
  }

  .wide {
    grid-column: 1 / -1;
  }

  input[aria-invalid='true'] {
    border-color: var(--warning);
  }

  dl {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.4rem 1rem;
    margin: 1rem 0;
  }

  dt,
  .muted {
    color: var(--muted);
  }

  dd {
    margin: 0;
    font-family: var(--numbers);
    text-align: right;
  }

  /* Each line has its own widths, because the costs are long. */
  .details {
    grid-template-columns: 1fr;
  }

  .details div {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
  }

  .compare {
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }

  .compare div {
    padding: 0.75rem;
    border: 1px solid var(--line);
    border-radius: 4px;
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

  .profit {
    color: var(--profit);
  }

  .loss,
  .closed {
    color: var(--loss);
  }

  .closed {
    padding: 0.75rem;
    border: 1px solid var(--loss);
    border-radius: 4px;
  }

  .hint {
    color: var(--warning);
  }

  .note {
    margin-bottom: 0;
    font-size: 0.85rem;
  }
</style>
