<script>
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import { money } from '$lib/format.js';
  import { fmtTime, longDate } from '$lib/time.js';
  import SlotPicker from '$lib/SlotPicker.svelte';
  import StatusBadge from '$lib/ui/StatusBadge.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import TransferPanel from '$lib/TransferPanel.svelte';
  import { hasPos, session } from '$lib/session.svelte.js';
  import { confirmar } from '$lib/avisos.svelte.js';
  import Avatar from '$lib/Avatar.svelte';
  import Icon from '$lib/Icon.svelte';

  let { appt, tz, date, canBook, ondone } = $props();

  const LABEL = { scheduled: 'Agendada', completed: 'Completada', no_show: 'No asistió', cancelled: 'Cancelada', pending_payment: 'Esperando anticipo' };
  const TONE = { scheduled: 'info', completed: 'success', no_show: 'warning', cancelled: 'neutral', pending_payment: 'warning' };
  const DEPOSIT = { pending: 'sin pagar', paid: 'pagado', applied: 'aplicado en la venta', refunded: 'devuelto', kept: 'conservado por inasistencia', expired: 'vencido' };
  const isAdmin = session.me?.role === 'admin';
  // quien cobra (administración, caja, recepción) completa la cita cobrándola; el personal solo la marca atendida
  const sells = ['admin', 'cashier', 'reception'].includes(session.me?.role) && hasPos();
  const dayOf = (d) => new Date(d).toLocaleDateString('en-CA', { timeZone: tz });
  // «ya llegó» solo se marca el día de la cita y desde una hora antes (no días antes)
  const canArrive = $derived(dayOf(appt.starts_at) === dayOf(Date.now()) && Date.now() >= new Date(appt.starts_at).getTime() - 60 * 60000);
  const canView = ['admin', 'reception'].includes(session.me?.role);
  const hasPaidDeposit = $derived(appt.deposit_status === 'paid');

  let error = $state('');
  let busy = $state(false);
  let moving = $state(false);
  let moveDate = $state(date);
  let picked = $state(null);
  let notes = $state(appt.notes);

  async function run(fn, text) {
    error = '';
    busy = true;
    try {
      await fn();
      ondone(text);
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }

  const mark = (what, on) => run(() => api(`/api/appointments/${appt.id}/${what}`, { method: 'POST', body: { on } }), what === 'arrive' ? (on ? 'Cliente en el local' : 'Listo') : 'Cita confirmada');
  // Completar y cobrar: abre la caja si estaba cerrada y lleva la cita al ticket
  async function charge() {
    error = '';
    busy = true;
    try {
      const cur = await api(`/api/cash/current?branch_id=${appt.branch_id}`);
      if (!cur.session) await api('/api/cash/open', { method: 'POST', body: { branch_id: appt.branch_id, opening_cents: 0 } });
      ondone();
      goto(`/panel/ventas?cita=${appt.id}`);
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
  const setStatus = (status) => run(() => api(`/api/appointments/${appt.id}`, { method: 'PATCH', body: { status } }), { completed: 'Cita completada', no_show: 'Marcada como «no asistió»', cancelled: 'Cita cancelada' }[status]);
  async function noShow() {
    if (hasPaidDeposit && !(await confirmar({ title: '¿El cliente no asistió?', text: `El negocio se queda con el anticipo de ${money(appt.deposit_cents)}.`, action: 'Sí, no asistió' }))) return;
    setStatus('no_show');
  }
  async function cancel() {
    if (await confirmar({ title: '¿Cancelar esta cita?', text: hasPaidDeposit ? `Se devolverá el anticipo de ${money(appt.deposit_cents)} al cliente.` : `${appt.client_name}, ${fmtTime(appt.starts_at, tz)}. El horario queda libre.`, action: 'Cancelar cita', cancel: 'Conservarla', danger: true })) setStatus('cancelled');
  }
  const saveNotes = () => run(() => api(`/api/appointments/${appt.id}`, { method: 'PATCH', body: { notes } }), 'Notas guardadas');
  const move = () =>
    run(() => api(`/api/appointments/${appt.id}/move`, { method: 'POST', body: { starts_at: picked.startsAt, staff_id: picked.staffId } }), 'Cita reprogramada');
</script>

<div class="stack">
  <div>
    <div class="hero">
      <Avatar name={appt.client_name} size="3.25rem" />
      <div>
        <h3>{appt.client_name}</h3>
        <a href={`/panel/clientes/${appt.client_id}`}>Ver ficha del cliente<Icon name="chevron-right" size={14} /></a>
      </div>
    </div>
    <div class="tags">
      <StatusBadge label={LABEL[appt.status]} tone={TONE[appt.status]} />
      {#if appt.status === 'scheduled' && appt.confirmed_at}<StatusBadge label="Confirmada" tone="success" />{/if}
      {#if appt.status === 'scheduled' && appt.arrived_at}<StatusBadge label="Ya llegó" tone="success" />{/if}
      {#if appt.source === 'online'}<StatusBadge label="Reserva en línea" />{/if}
    </div>
    <div class="when sobre-tinta"><b>{fmtTime(appt.starts_at, tz)}<span>–{fmtTime(appt.ends_at, tz)}</span></b><small>{longDate(date).replace(/^./, (c) => c.toUpperCase())}</small></div>
    <dl>
      <div><dt>Servicio</dt><dd>{appt.service_name}</dd></div>
      <div><dt>Precio</dt><dd>{money(appt.price_cents)}</dd></div>
      <div><dt>Profesional</dt><dd>{appt.staff_name}</dd></div>
      {#if appt.deposit_cents}<div><dt>Anticipo</dt><dd>{money(appt.deposit_cents)} · {DEPOSIT[appt.deposit_status] ?? appt.deposit_status}</dd></div>{/if}
    </dl>
    {#if appt.status === 'pending_payment' && appt.deposit_method !== 'transfer'}
      <p class="meta">El horario está apartado unos minutos mientras el cliente paga. Si no paga, se libera solo.</p>
    {/if}
    {#if appt.refund_due}
      <InlineNotice tone="warning">
        El cliente canceló y hay que devolverle {money(appt.deposit_cents)} por transferencia.
        {#snippet actions()}
          {#if isAdmin}<button class="btn sm" disabled={busy} onclick={() => run(() => api(`/api/appointments/${appt.id}/transfer/refunded`, { method: 'POST' }))}>Ya lo devolví</button>{/if}
        {/snippet}
      </InlineNotice>
    {/if}
  </div>

  {#if appt.status === 'pending_payment' && appt.deposit_method === 'transfer'}
    <TransferPanel {appt} canReview={isAdmin} {canView} onchange={ondone} />
  {/if}

  {#if canBook}
    <label class="field" style="margin: 0">
      Notas de la cita
      <input bind:value={notes} maxlength="1000" />
    </label>
    {#if notes !== appt.notes}<button class="btn ghost sm" style="justify-self: start" disabled={busy} onclick={saveNotes}>Guardar notas</button>{/if}
  {:else if appt.notes}
    <p>{appt.notes}</p>
  {/if}

  {#if canBook && appt.status === 'scheduled'}
    {#if moving}
      <div>
        <label class="field" style="margin: 0 0 0.75rem">
          Nueva fecha
          <input type="date" bind:value={moveDate} onchange={() => (picked = null)} />
        </label>
        <SlotPicker branchId={appt.branch_id} serviceId={appt.service_id} date={moveDate} {tz} preferStaff={appt.staff_id} selected={picked} onpick={(p) => (picked = p)} />
        <div class="form-actions">
          <button class="btn" disabled={!picked || busy} onclick={move}>Reprogramar</button>
          <button class="btn ghost" onclick={() => ((moving = false), (picked = null))}>Cancelar</button>
        </div>
      </div>
    {:else}
      <div class="acts">
        {#if sells}
          <button class="btn lg block" disabled={busy} onclick={charge}><Icon name="receipt" size={20} />Completar y cobrar</button>
        {:else}
          <button class="btn lg block" disabled={busy} onclick={() => setStatus('completed')}><Icon name="check" size={20} />Marcar completada</button>
        {/if}
        <div class="two">
          {#if !appt.arrived_at}<button class="btn ghost" disabled={busy || !canArrive} title={canArrive ? '' : 'Se puede marcar el día de la cita, desde una hora antes'} onclick={() => mark('arrive', true)}>Ya llegó</button>
          {:else}<button class="btn ghost" disabled={busy} onclick={() => mark('arrive', false)}>Quitar «ya llegó»</button>{/if}
          {#if !appt.confirmed_at}<button class="btn ghost" disabled={busy} onclick={() => mark('confirm', true)}>Confirmar</button>{/if}
          <button class="btn ghost" disabled={busy} onclick={() => (moving = true)}>Reprogramar</button>
          <button class="btn ghost" disabled={busy} onclick={noShow}>No asistió</button>
        </div>
        <button class="btn danger block" disabled={busy} onclick={cancel}>Cancelar cita</button>
      </div>
    {/if}
  {/if}
  {#if error}<InlineNotice tone="danger" message={error} />{/if}
</div>

<style>
  .stack { display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; }
  .hero { display: flex; align-items: center; gap: 14px; margin-bottom: 14px; }
  h3 { margin: 0; font-size: 1.25rem; overflow-wrap: anywhere; }
  .hero a { display: inline-flex; align-items: center; gap: 2px; min-height: 28px; font-size: 0.875rem; font-weight: 500; text-decoration: none; }
  .hero a:hover { text-decoration: underline; }
  .tags { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 14px; }
  .when { display: grid; gap: 2px; padding: 16px 18px; border-radius: 14px; background: var(--ink); color: var(--ink-text); font-variant-numeric: tabular-nums lining-nums; }
  .when b { font-size: 1.75rem; font-weight: 600; line-height: 1.1; letter-spacing: -0.04em; }
  .when b span { color: var(--ink-muted); }
  .when small { color: var(--ink-muted); font-size: 0.875rem; }
  dl { display: grid; margin: 8px 0 0; font-variant-numeric: tabular-nums lining-nums; }
  dl div { display: flex; justify-content: space-between; gap: 20px; padding: 11px 2px; border-bottom: 1px solid var(--border); font-size: 0.9375rem; }
  dt { color: var(--muted); }
  dd { margin: 0; font-weight: 500; text-align: right; overflow-wrap: anywhere; }
  .meta { margin: 0.7rem 0 0; color: var(--muted); font-size: 0.9rem; }
  .acts { display: grid; gap: 8px; }
  .two { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
</style>
