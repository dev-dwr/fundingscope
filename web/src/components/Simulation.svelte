<script lang="ts">
  import {
    cashAndCarryCosts,
    FEE_OPTIONS,
    saveFeeType,
    tradeCosts,
    type FeeType,
  } from '../lib/fees'
  import { formatGap, loadPrices, type SimulatedTrade } from '../lib/funding'
  import { isXyz } from '../lib/markets'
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
    type SimulationForm,
    type Strategy,
  } from '../lib/simulation'

  type Props = {
    trade: SimulatedTrade
    feeType: FeeType
    form: SimulationForm
  }

  let {
    trade,
    feeType = $bindable(),
    form = $bindable(),
  }: Props = $props()

  const STRATEGIES: { label: string; value: Strategy }[] = [
    { label: 'Two perps', value: 'perps' },
    { label: 'Cash and carry', value: 'carry' },
  ]

  // The real stock or commodity can't be bought on Hyperliquid.
  const usesBroker = $derived(isXyz(trade.coin))

  let prices = $state.raw<Prices | null>(null)
  let failed = $state(false)

  const strategy = $derived(form.strategy)
  const money = $derived(parseMoney(form.money))
  const leverage = $derived(parseLeverage(form.leverage))
  const brokerCost = $derived(parseBrokerCost(form.brokerCost))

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

  // A new day can start between loading the table and the prices.
  const otherDays = $derived(
    prices !== null && Date.parse(prices.from) !== Date.parse(trade.from),
  )

  // The trade is a new object after every refresh, but these stay the same, so
  // the prices are only loaded again when they have to be.
  const coin = $derived(trade.coin)
  const period = $derived(trade.period)
  const from = $derived(trade.from)

  $effect(() => {
    void from // a new day needs new prices
    prices = null
    failed = false

    const controller = new AbortController()
    const { signal } = controller
    loadPrices(coin, period, signal)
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
</script>

<div>
  <div class="switch" role="group" aria-label="Strategy">
    {#each STRATEGIES as option (option.value)}
      <button
        type="button"
        aria-pressed={strategy === option.value}
        onclick={() => (form.strategy = option.value)}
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
        bind:value={form.money}
      />
    </label>
    <label>
      Leverage, 1 to 10
      <input
        type="text"
        inputmode="decimal"
        autocomplete="off"
        aria-invalid={leverage === null}
        bind:value={form.leverage}
      />
    </label>
    <label class="wide">
      Orders
      <select bind:value={feeType} onchange={() => saveFeeType(feeType)}>
        {#each FEE_OPTIONS as option (option.value)}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
    </label>
    {#if strategy === 'carry' && usesBroker}
      <label class="wide">
        Broker cost to buy and sell, in $
        <input
          type="text"
          inputmode="decimal"
          autocomplete="off"
          aria-invalid={brokerCost === null}
          bind:value={form.brokerCost}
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
    {#if usesBroker && brokerCost === null}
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

  <p class="muted note">
    Simple estimate from past data. Exchanges close positions earlier than
    this. No money is moved between the two sides.
    {#if strategy === 'carry' && !usesBroker}
      Both sides on Hyperliquid, standard fees.
    {/if}
  </p>
</div>

<style>
  button,
  input,
  select {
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
    padding: 0.2rem;
    border: 1px solid var(--line);
    border-radius: 4px;
    background: var(--background);
  }

  .switch button {
    flex: 1;
    border: 0;
    border-radius: 4px;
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
    gap: 0.75rem;
  }

  input,
  select {
    width: 100%;
    box-sizing: border-box;
    margin-top: 0.3rem;
    padding: 0.45rem 0.6rem;
  }

  input {
    font-family: var(--numbers);
  }

  select {
    color: inherit;
    font: inherit;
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
