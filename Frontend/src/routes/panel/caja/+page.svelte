<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import BranchPicker from '$lib/BranchPicker.svelte';
  import DataTable from '$lib/ui/DataTable.svelte';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import MetricCard from '$lib/ui/MetricCard.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import StatusBadge from '$lib/ui/StatusBadge.svelte';
  import Surface from '$lib/ui/Surface.svelte';
  import UsdRate from '$lib/pos/UsdRate.svelte';
  import { api } from '$lib/api.js';
  import { METHODS, formatDate, money, toCents, plural, usd } from '$lib/format.js';
  import { branches, loadBranches } from '$lib/branch.svelte.js';
  import { directPrinting } from '$lib/pos/printer.svelte.js';
  import { printCashClose, printing } from '$lib/pos/printing.svelte.js';
  import { session } from '$lib/session.svelte.js';

  let cash = $state(null);
  let history = $state([]);
  let ready = $state(false);
  let error = $state('');
  let notice = $state('');
  let opening = $state('');
  let openRate = $state(null); // tipo de cambio de hoy (null si no se cobra en dólares)
  let countedUsd = $state('');
  let move = $state({ kind: 'out', amount: '', concept: '' });
  let counted = $state('');
  let closeNote = $state('');
  let closing = $state(false);
  let lastClosed = $state(null); // id del turno recién cerrado, para imprimir su corte
  let orphans = $state([]); // cobros de la terminal que no quedaron en ninguna venta
  let refunding = $state('');

  // va aparte: consulta a Mercado Pago, así que no debe frenar ni tumbar la caja
  async function loadOrphans() {
    const branch = branches.id;
    try {
      const list = await api(`/api/payments/point/unconsumed?branch_id=${branch}`);
      if (branch === branches.id) orphans = list;
    } catch {
      orphans = [];
    }
  }

  async function load() {
    if (!branches.id) return (ready = true);
    orphans = [];
    loadOrphans();
    const [c, h] = await Promise.all([
      api(`/api/cash/current?branch_id=${branches.id}`),
      api(`/api/cash/sessions?branch_id=${branches.id}`)
    ]);
    cash = c.session;
    history = h.filter((s) => s.closed_at);
    ready = true;
  }

  onMount(async () => {
    try {
      await loadBranches();
      await load();
    } catch (e) {
      error = e.message;
      ready = true;
    }
  });

  async function act(fn, ok) {
    error = '';
    notice = '';
    try {
      await fn();
      if (ok) notice = ok; // si no hay mensaje fijo, se conserva el que puso la acción (p. ej. el resultado del corte)
      await load();
    } catch (e) {
      error = e.message;
    }
  }

  const refund = async (c) => {
    if (!(await confirmar({ title: `¿Devolver ${money(c.amount_cents)} al cliente?`, text: 'Es un reembolso total en Mercado Pago y no se puede deshacer.', action: 'Devolver', danger: true }))) return;
    refunding = c.id;
    return act(() => api(`/api/payments/point/charges/${c.id}/refund`, { method: 'POST' }), 'Se devolvió el cobro en Mercado Pago.').finally(() => (refunding = ''));
  };

  const open = (e) => {
    e.preventDefault();
    lastClosed = null;
    const c = toCents(opening || '0');
    if (Number.isNaN(c)) return (error = 'Escribe un monto válido');
    if (Number.isNaN(openRate)) return (error = 'Escribe el tipo de cambio de hoy');
    return act(() => api('/api/cash/open', { method: 'POST', body: { branch_id: branches.id, opening_cents: c, ...(openRate ? { usd_rate_cents: openRate } : {}) } }), 'Caja abierta.').then(() => (opening = ''));
  };
  const addMove = (e) => {
    e.preventDefault();
    const c = toCents(move.amount);
    if (!c) return (error = 'Escribe un monto válido');
    return act(() => api('/api/cash/movements', { method: 'POST', body: { branch_id: branches.id, kind: move.kind, amount_cents: c, concept: move.concept } }), 'Movimiento registrado.').then(
      () => (move = { kind: move.kind, amount: '', concept: '' })
    );
  };
  const close = (e) => {
    e.preventDefault();
    const c = toCents(counted);
    if (Number.isNaN(c)) return (error = 'Escribe el efectivo contado');
    const u = countedUsd === '' ? null : toCents(countedUsd);
    if (Number.isNaN(u)) return (error = 'Escribe los dólares contados');
    if (cash.expected_usd_cents > 0 && u === null) return (error = 'Se recibieron dólares: cuenta los dólares del cajón');
    return act(async () => {
      const r = await api('/api/cash/close', { method: 'POST', body: { branch_id: branches.id, counted_cents: c, note: closeNote, ...(u === null ? {} : { counted_usd_cents: u }) } });
      lastClosed = r.id;
      if (directPrinting()) printCashClose(r.id); // con térmica el corte sale solo
      const side = (d, fmt) => (d === 0 ? 'cuadra exacto' : `${d > 0 ? 'sobrante' : 'faltante'} de ${fmt(Math.abs(d))}`);
      notice = `Caja cerrada: pesos ${side(r.diff_cents, money)}${r.diff_usd_cents != null ? `, dólares ${side(r.diff_usd_cents, usd)}` : ''}.`;
    }, '').then(() => ((counted = ''), (countedUsd = ''), (closeNote = ''), (closing = false)));
  };
  const METHOD_COLS = [
    { key: 'method', label: 'Método' },
    { key: 'count', label: 'Pagos', numeric: true },
    { key: 'amount_cents', label: 'Importe', numeric: true }
  ];
  const MOVE_COLS = [
    { key: 'concept', label: 'Concepto' },
    { key: 'created_at', label: 'Fecha' },
    { key: 'amount_cents', label: 'Monto', numeric: true }
  ];
  const ORPHAN_COLS = [
    { key: 'created_at', label: 'Fecha' },
    { key: 'detail', label: 'Qué pasó' },
    { key: 'amount_cents', label: 'Monto', numeric: true },
    { key: 'act', label: '' }
  ];
  const HIST_COLS = [
    { key: 'opened_at', label: 'Apertura' },
    { key: 'opened_by', label: 'Abrió' },
    { key: 'sales', label: 'Ventas', numeric: true },
    { key: 'expected_cents', label: 'Esperado', numeric: true },
    { key: 'counted_cents', label: 'Contado', numeric: true },
    { key: 'diff_cents', label: 'Diferencia', numeric: true },
    { key: 'print', label: 'Corte' }
  ];
  const diffLabel = (d) => (d === 0 ? 'Cuadra' : d > 0 ? `+${money(d)}` : `−${money(-d)}`);
</script>

<PageHeader title="Caja" description="Apertura, entradas y salidas de efectivo, y corte del día.">
  {#snippet actions()}<BranchPicker onchange={load} />{/snippet}
</PageHeader>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if notice}
  <InlineNotice tone="success" message={notice}>
    {#snippet actions()}
      {#if lastClosed}<button class="btn ghost sm" disabled={printing.busy} onclick={() => printCashClose(lastClosed)}>{printing.busy ? 'Imprimiendo…' : 'Imprimir corte'}</button>{/if}
    {/snippet}
  </InlineNotice>
{/if}
{#if printing.issue}<InlineNotice tone="danger" message="No se imprimió el corte. {printing.issue}" />{/if}

{#if orphans.length}
  <div class="orphans">
    <Surface
      title="Cobros con tarjeta sin venta"
      description="Se cobraron en la terminal en los últimos 7 días, pero no quedaron en ninguna venta ni cuentan en el corte. Antes de reembolsar, confirma que no correspondan a algo que sí se entregó."
      padding="flush"
    >
      <DataTable caption="Cobros con tarjeta sin venta" columns={ORPHAN_COLS} rows={orphans}>
        {#snippet cell({ row, column })}
          {#if column.key === 'created_at'}<span class="nw">{formatDate(row.created_at)}</span><small class="sub">{row.created_by}</small>
          {:else if column.key === 'detail'}{row.status === 'error' ? row.detail + ' El monto es el que se pidió; revisa en Mercado Pago lo cobrado.' : row.status === 'review' ? row.detail : 'Aprobado, sin venta registrada.'}
          {:else if column.key === 'amount_cents'}<b>{money(row.amount_cents)}</b>
          {:else if session.me?.role === 'admin'}<button class="btn ghost sm" disabled={!!refunding} onclick={() => refund(row)}>{refunding === row.id ? 'Devolviendo…' : 'Reembolsar'}</button>
          {:else}<small class="sub">Solo el administrador puede reembolsar</small>{/if}
        {/snippet}
      </DataTable>
    </Surface>
  </div>
{/if}

{#if !ready}
  <LoadingState />
{:else if !cash}
  <div class="narrow">
    <Surface title="Caja cerrada" description="Escribe el efectivo con el que arrancas el día para abrir la caja.">
      <form onsubmit={open}>
        <label class="field">Efectivo inicial (MXN) <input inputmode="decimal" bind:value={opening} placeholder="0.00" /></label>
        <UsdRate bind:cents={openRate} />
        <button class="btn">Abrir caja</button>
      </form>
    </Surface>
  </div>
{:else}
  <div class="since">
    <p>Caja abierta desde {formatDate(cash.opened_at)} · abrió {cash.opened_by}</p>
    <button class="btn ghost sm" disabled={printing.busy} onclick={() => printCashClose(cash.id)}>Imprimir corte parcial</button>
  </div>
  <div class="metrics">
    <MetricCard label="Efectivo esperado en caja" value={money(cash.expected_cents)} hint="Inicial + ventas en efectivo + entradas − salidas" />
    <MetricCard label="Efectivo inicial" value={money(cash.opening_cents)} />
    <MetricCard label="Ventas en efectivo" value={money(cash.cash_in_cents)} />
    <MetricCard label="Entradas y salidas" value={`+${money(cash.moves_in_cents)}`} hint={`Salidas −${money(cash.moves_out_cents)}`} />
    {#if cash.usd_rate_cents}
      <MetricCard label="Dólares en caja" value={usd(cash.expected_usd_cents)} hint={`Tipo de cambio de hoy ${money(cash.usd_rate_cents)}`} />
    {/if}
  </div>

  <div class="two">
    <Surface
      title="Ventas de esta caja"
      description={`${plural(cash.sales, 'venta', 'ventas')} · ${money(cash.sales_cents)}${cash.tip_cents ? ` + ${money(cash.tip_cents)} de propinas` : ''}`}
      padding="flush"
    >
      {#if cash.by_method.length}
        <DataTable caption="Ventas de esta caja por método de pago" columns={METHOD_COLS} rows={cash.by_method} rowKey="method">
          {#snippet cell({ row, column })}
            {#if column.key === 'method'}{METHODS[row.method]}
            {:else if column.key === 'amount_cents'}<b>{money(row.amount_cents)}</b>
            {:else}{row[column.key]}{/if}
          {/snippet}
        </DataTable>
      {:else}
        <EmptyState title="Todavía no hay ventas" />
      {/if}
    </Surface>

    <Surface title="Movimientos de efectivo" description="Entradas y salidas registradas en esta caja." padding="flush">
      {#if cash.movements.length}
        <DataTable caption="Movimientos de efectivo" columns={MOVE_COLS} rows={cash.movements}>
          {#snippet cell({ row, column })}
            {#if column.key === 'concept'}{row.concept}<small class="sub">{row.by}</small>
            {:else if column.key === 'created_at'}<span class="nw">{formatDate(row.created_at)}</span>
            {:else}<b>{row.kind === 'in' ? '+' : '−'}{money(row.amount_cents)}</b>{/if}
          {/snippet}
        </DataTable>
      {:else}
        <EmptyState title="Sin movimientos" description="Registra aquí gastos, retiros o fondo de cambio." />
      {/if}
    </Surface>
  </div>

  <div class="two forms">
    <Surface title="Entrada o salida de efectivo" description="Gastos, propinas pagadas, retiros, fondo o cambio.">
      <form onsubmit={addMove}>
        <label class="field">Tipo
          <select bind:value={move.kind}><option value="out">Salida (gasto, propinas pagadas, retiro)</option><option value="in">Entrada (fondo, cambio)</option></select>
        </label>
        <label class="field">Monto (MXN) <input inputmode="decimal" bind:value={move.amount} required /></label>
        <label class="field">Concepto <input bind:value={move.concept} minlength="2" maxlength="200" placeholder="Ej. Compra de toallas" required /></label>
        <button class="btn ghost">Registrar</button>
      </form>
    </Surface>

    <Surface title={closing ? 'Corte de caja' : 'Cerrar caja'} description={closing ? '' : `Cuenta el efectivo y compáralo con lo esperado (${money(cash.expected_cents)}).`}>
      {#if !closing}
        <button class="btn" onclick={() => (closing = true)}>Hacer corte</button>
      {:else}
        <form onsubmit={close}>
          <label class="field">Efectivo contado (MXN) <input inputmode="decimal" bind:value={counted} required /></label>
          {#if cash.usd_rate_cents}
            <label class="field">Dólares contados (USD) <input inputmode="decimal" bind:value={countedUsd} placeholder={usd(cash.expected_usd_cents)} required={cash.expected_usd_cents > 0} /></label>
          {/if}
          {#if counted && !Number.isNaN(toCents(counted))}
            {@const d = toCents(counted) - cash.expected_cents}
            <p class="balance" class:bad={d !== 0} role="status">Esperado {money(cash.expected_cents)} · {diffLabel(d)}</p>
          {/if}
          {#if cash.usd_rate_cents && countedUsd && !Number.isNaN(toCents(countedUsd))}
            {@const du = toCents(countedUsd) - cash.expected_usd_cents}
            <p class="balance" class:bad={du !== 0} role="status">Dólares esperados {usd(cash.expected_usd_cents)} · {du === 0 ? 'Cuadra' : du > 0 ? `+${usd(du)}` : `−${usd(-du)}`}</p>
          {/if}
          <label class="field">Nota (opcional) <input bind:value={closeNote} maxlength="500" /></label>
          <div class="form-actions">
            <button class="btn">Cerrar caja</button>
            <button type="button" class="btn ghost" onclick={() => (closing = false)}>Cancelar</button>
          </div>
        </form>
      {/if}
    </Surface>
  </div>
{/if}

{#if history.length}
  <div class="hist">
    <Surface title="Cortes anteriores" padding="flush">
      <DataTable caption="Cortes anteriores" columns={HIST_COLS} rows={history}>
        {#snippet cell({ row, column })}
          {#if column.key === 'opened_at'}<span class="nw">{formatDate(row.opened_at)}</span>
          {:else if column.key === 'sales'}{row.sales}<small class="sub">{money(row.sales_cents)}</small>
          {:else if column.key === 'diff_cents'}<StatusBadge label={diffLabel(row.diff_cents)} tone={row.diff_cents === 0 ? 'success' : 'warning'} />
          {:else if column.key === 'print'}<button class="btn ghost sm" aria-label="Imprimir el corte del {formatDate(row.opened_at)}" disabled={printing.busy} onclick={() => printCashClose(row.id)}>Imprimir</button>
          {:else if column.key === 'opened_by'}<span class="nw">{row.opened_by}</span>
          {:else}{money(row[column.key])}{/if}
        {/snippet}
      </DataTable>
    </Surface>
  </div>
{/if}

<style>
  .narrow { max-width: 440px; }
  .since { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; margin: 0 0 16px; }
  .since p { margin: 0; color: var(--muted); font-size: 0.9rem; }
  .metrics { display: grid; gap: 16px; grid-template-columns: 1fr; margin-bottom: 16px; }
  @media (min-width: 560px) { .metrics { grid-template-columns: repeat(2, 1fr); } }
  @media (min-width: 1000px) { .metrics { grid-template-columns: repeat(4, 1fr); } }
  .two { display: grid; gap: 16px; grid-template-columns: repeat(auto-fit, minmax(min(100%, 480px), 1fr)); margin-bottom: 16px; align-items: start; }
  .hist { margin-top: 24px; }
  .orphans { margin-bottom: 16px; }
  .nw { white-space: nowrap; }
  .sub { display: block; color: var(--muted); font-size: 0.8rem; }
  .balance { margin: 0 0 1.1rem; font-weight: 600; color: var(--success); font-variant-numeric: tabular-nums; }
  .balance.bad { color: var(--danger); }
</style>
