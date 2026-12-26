<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { addDays, fmtTime, longDate, todayIn } from '$lib/time.js';
  import { dayHead } from '$lib/agenda.js';
  import Avatar from '$lib/Avatar.svelte';
  import Icon from '$lib/Icon.svelte';
  import SearchField from '$lib/ui/SearchField.svelte';
  import SlotPicker from '$lib/SlotPicker.svelte';
  import TransferPanel from '$lib/TransferPanel.svelte';
  import { money, toCents, toPesos } from '$lib/format.js';
  import { session } from '$lib/session.svelte.js';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import Switch from '$lib/ui/Switch.svelte';

  // date, staff y time llegan de la agenda cuando se tocó un hueco: quedan propuestos y se pueden cambiar
  let { branchId, date: initialDate, staff = null, time = '', who = null, tz, ondone } = $props();

  let services = $state([]);
  let query = $state('');
  let results = $state([]);
  let client = $state(who);
  let quick = $state(false);
  let quickForm = $state({ name: '', phone: '' });
  let serviceId = $state('');
  let date = $state(initialDate);
  let staffId = $state(staff ? String(staff) : '');
  let staffOptions = $state([]);
  let picked = $state(null);
  let notes = $state('');
  let error = $state('');
  let busy = $state(false);
  let timer;
  // anticipo por transferencia: se aparta el horario hasta que llegue el comprobante
  let transfer = $state(null);
  let wantDeposit = $state(false);
  let depositPesos = $state('');
  let created = $state(null); // cita apartada: se muestran los datos para pagar
  const isAdmin = session.me?.role === 'admin';

  onMount(async () => {
    services = (await api('/api/services')).filter((s) => s.active);
    staffOptions = (await api('/api/agenda?' + new URLSearchParams({ branch_id: branchId, date }))).staff;
    try {
      const t = await api('/api/transfer-info');
      transfer = t.enabled ? t : null;
    } catch {}
  });

  // al elegir servicio se propone el porcentaje de anticipo del negocio (o la mitad si no hay)
  $effect(() => {
    if (service && wantDeposit && !depositPesos) depositPesos = toPesos(Math.max(100, Math.round((service.price_cents * (transfer?.deposit_percent || 50)) / 100)));
  });

  const service = $derived(services.find((s) => String(s.id) === String(serviceId)));
  // si el servicio tiene personas asignadas, solo ellas
  const eligible = $derived(service?.staff_ids?.length ? staffOptions.filter((s) => service.staff_ids.includes(s.id)) : staffOptions);

  function search() {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const term = query.trim();
      const list = term ? (await api('/api/clients?q=' + encodeURIComponent(term))).slice(0, 5) : [];
      if (term === query.trim()) (results = list), (searched = term);
    }, 200);
  }

  async function createQuick(e) {
    e.preventDefault();
    error = '';
    try {
      const { id } = await api('/api/clients', { method: 'POST', body: quickForm });
      client = { id, name: quickForm.name, phone: quickForm.phone };
      quick = false;
    } catch (err) {
      error = err.message;
    }
  }

  async function submit() {
    error = '';
    busy = true;
    try {
      const cents = wantDeposit ? toCents(depositPesos) : 0;
      if (wantDeposit && (Number.isNaN(cents) || cents <= 0)) throw new Error('Escribe el monto del anticipo, por ejemplo 100');
      const r = await api('/api/appointments', {
        method: 'POST',
        body: { client_id: client.id, service_id: Number(serviceId), staff_id: picked.staffId, branch_id: branchId, starts_at: picked.startsAt, notes, ...(wantDeposit ? { deposit_cents: cents } : {}) }
      });
      if (wantDeposit) {
        // la cita quedó apartada: se muestran los datos de pago para que el cliente transfiera
        created = { id: r.id, deposit_cents: cents, client_name: client.name, manage_path: r.manage_path, proof_at: null };
        return;
      }
      ondone(date);
    } catch (err) {
      error = err.message;
      picked = null;
    } finally {
      busy = false;
    }
  }

  let searched = $state('');
  let svcQuery = $state('');
  const svcList = $derived(services.filter((x) => x.name.toLowerCase().includes(svcQuery.trim().toLowerCase())));
  // si el servicio elegido no lo hace la persona propuesta, se deja «Cualquiera»
  $effect(() => {
    if (service && staffId && !eligible.some((x) => String(x.id) === staffId)) staffId = '';
  });
  const today = todayIn(tz);
  // dos semanas a la vista desde hoy (o desde la fecha elegida si queda más lejos)
  const days = $derived.by(() => {
    const from = date < today || date > addDays(today, 13) ? date : today;
    return Array.from({ length: 14 }, (_, k) => addDays(from, k));
  });
  const setDate = (d) => ((date = d), (picked = null), (time = ''));
  function newClient() {
    const digits = /^[\d\s+()-]{6,}$/.test(query.trim());
    quickForm = { name: digits ? '' : query.trim(), phone: digits ? query.trim() : '' };
    quick = true;
  }
</script>

{#if created}
  <div class="stack">
    <InlineNotice tone="success" message="Cita apartada. Pasa los datos de pago al cliente y, cuando mande el comprobante, adjúntalo aquí o desde la agenda." />
    <TransferPanel appt={created} canReview={isAdmin} canView={true} onchange={ondone} />
    <div class="form-actions"><button class="btn ghost" onclick={ondone}>Listo, cerrar</button></div>
  </div>
{:else}
<div class="stack">
  <section>
    <h3>Cliente</h3>
    {#if client}
      <div class="chosen"><Avatar name={client.name} /><span class="grow"><b>{client.name}</b>{#if client.phone}<small>{client.phone}</small>{/if}</span><button class="btn quiet sm" onclick={() => (client = null)}>Cambiar</button></div>
    {:else if quick}
      <form class="quick" onsubmit={createQuick}>
        <!-- svelte-ignore a11y_autofocus -->
        <label class="field">Nombre<input bind:value={quickForm.name} required autofocus={!quickForm.name} /></label>
        <label class="field">Teléfono<input type="tel" bind:value={quickForm.phone} placeholder="10 dígitos" /></label>
        <div class="form-actions"><button class="btn sm">Guardar cliente</button><button type="button" class="btn quiet sm" onclick={() => (quick = false)}>Cancelar</button></div>
      </form>
    {:else}
      <SearchField label="Buscar cliente" placeholder="Nombre, teléfono o correo" bind:value={query} oninput={search} />
      <div class="results">
        {#each results as c (c.id)}
          <button type="button" class="pick" onclick={() => ((client = c), (results = []), (query = ''))}><Avatar name={c.name} size="2rem" /><span class="grow"><b>{c.name}</b><small>{c.phone}</small></span></button>
        {/each}
        {#if query.trim() && searched === query.trim() && !results.length}<p class="none">No hay nadie con «{query.trim()}».</p>{/if}
        <button type="button" class="pick new" onclick={newClient}><i><Icon name="plus" size={18} /></i><span class="grow"><b>{query.trim() && !results.length ? `Registrar a «${query.trim()}»` : 'Cliente nuevo'}</b></span></button>
      </div>
    {/if}
  </section>

  <section>
    <h3>Servicio</h3>
    {#if service}
      <div class="chosen"><span class="grow"><b>{service.name}</b><small>{service.duration_min} min · {money(service.price_cents)}</small></span><button class="btn quiet sm" onclick={() => ((serviceId = ''), (picked = null))}>Cambiar</button></div>
    {:else}
      {#if services.length > 8}<SearchField label="Buscar servicio" placeholder="Buscar servicio" bind:value={svcQuery} />{/if}
      <div class="results tall">
        {#each svcList as x (x.id)}
          <button type="button" class="pick" onclick={() => ((serviceId = x.id), (picked = null))}><span class="grow"><b>{x.name}</b><small>{x.duration_min} min</small></span><span class="price">{money(x.price_cents)}</span></button>
        {/each}
      </div>
    {/if}
  </section>

  {#if service}
    <section>
      <h3>Con quién</h3>
      <div class="ppl" role="group" aria-label="Profesional">
        <button type="button" aria-pressed={staffId === ''} onclick={() => ((staffId = ''), (picked = null))}>Quien esté libre</button>
        {#each eligible as x (x.id)}<button type="button" aria-pressed={staffId === String(x.id)} onclick={() => ((staffId = String(x.id)), (picked = null))}>{x.name}</button>{/each}
      </div>
    </section>

    <section>
      <h3>Día y hora</h3>
      <div class="days" role="group" aria-label="Día">
        {#each days as d (d)}
          <button type="button" aria-pressed={d === date} aria-label={longDate(d)} onclick={() => setDate(d)}><small>{d === today ? 'Hoy' : dayHead(d).name}</small><b>{dayHead(d).num}</b></button>
        {/each}
        <label class="other" title="Otra fecha"><Icon name="calendar" size={18} /><small>Otra</small><input type="date" value={date} min={today} aria-label="Otra fecha" onclick={(e) => e.currentTarget.showPicker?.()} onchange={(e) => e.currentTarget.value && setDate(e.currentTarget.value)} /></label>
      </div>
      <SlotPicker {branchId} serviceId={service.id} {date} {staffId} {tz} prefer={time} preferStaff={staff} selected={picked} onpick={(p) => (picked = p)} />
    </section>

    <label class="field" style="margin: 0">
      Notas (opcional)
      <input bind:value={notes} maxlength="1000" placeholder="Ej. trae foto de referencia" />
    </label>

    {#if transfer && service?.price_cents}
      <div class="dep">
        <Switch label="Pedir anticipo por transferencia" description={`El horario queda apartado ${transfer.hold_hours} h mientras llega el comprobante.`} bind:checked={wantDeposit} />
        {#if wantDeposit}
          <label class="field" style="margin: 0.5rem 0 0.25rem">Monto del anticipo (pesos)
            <input inputmode="decimal" bind:value={depositPesos} />
          </label>
        {/if}
      </div>
    {/if}
  {/if}

  {#if error}<InlineNotice tone="danger" message={error} />{/if}
  <div class="end">
    <p>{#if picked}<b>{longDate(date).replace(/^./, (c) => c.toUpperCase()).replace(/ de \d{4}$/, '')}, {fmtTime(picked.startsAt, tz)}</b><small>{service?.name} con {picked.staffName}</small>{:else}<small>{!client ? 'Elige al cliente' : !service ? 'Elige el servicio' : 'Elige la hora'}</small>{/if}</p>
    <button class="btn" disabled={!client || !picked || busy} onclick={submit}>{busy ? 'Agendando…' : wantDeposit ? 'Apartar' : 'Agendar cita'}</button>
  </div>
</div>
{/if}

<style>
  .stack { display: grid; grid-template-columns: minmax(0, 1fr); gap: 24px; }
  h3 { margin: 0 0 10px; font-size: 0.9375rem; letter-spacing: -0.015em; }
  .grow { flex: 1; min-width: 0; display: grid; line-height: 1.35; overflow-wrap: anywhere; }
  b { font-weight: 600; font-size: 0.9375rem; }
  small { color: var(--muted); font-size: 0.8375rem; font-variant-numeric: tabular-nums; }
  .chosen { display: flex; align-items: center; gap: 12px; min-height: 60px; padding: 8px 8px 8px 14px; border-radius: 14px; background: var(--accent-soft); }
  .chosen .btn { color: var(--accent); }
  .quick { padding: 16px; border-radius: 14px; background: var(--surface-2); }
  .quick .field { margin-bottom: 12px; }
  .results { margin-top: 6px; }
  .results.tall { margin: 0 -8px; max-height: 320px; overflow-y: auto; }
  .pick { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 52px; padding: 6px 10px; font: inherit; text-align: left; color: var(--text); background: transparent; border: 0; border-radius: 12px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease); }
  .pick:hover { background: var(--surface-2); }
  .price { font-weight: 600; font-size: 0.9375rem; font-variant-numeric: tabular-nums; }
  .new { color: var(--accent); }
  .new i { display: grid; place-items: center; width: 32px; height: 32px; border-radius: 50%; background: var(--accent-soft); }
  .none { margin: 8px 10px 0; color: var(--muted); font-size: 0.9rem; }

  .ppl { display: flex; flex-wrap: wrap; gap: 6px; }
  .ppl button { min-height: 38px; padding: 0 14px; font: inherit; font-size: 0.875rem; font-weight: 500; color: var(--text); background: var(--surface); border: 1px solid var(--border); border-radius: 999px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease); }
  .ppl button:hover { border-color: var(--control-border); }
  .ppl button[aria-pressed='true'], .days button[aria-pressed='true'] { background: var(--mark); border-color: var(--accent); color: var(--mark-ink); font-weight: 600; }

  .days { display: flex; gap: 6px; margin: 0 -24px 16px; padding: 2px 24px; overflow-x: auto; scrollbar-width: none; }
  .days button, .other { flex: none; display: grid; justify-items: center; align-content: center; gap: 1px; width: 52px; height: 60px; padding: 0; font: inherit; color: var(--text); background: var(--surface); border: 1px solid var(--border); border-radius: 14px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease); }
  .days button:hover, .other:hover { border-color: var(--control-border); }
  .days small { font-size: 0.75rem; }
  .days small::first-letter { text-transform: uppercase; }
  .days b { font-size: 1.125rem; font-variant-numeric: tabular-nums; }
  .days button[aria-pressed='true'] small { color: inherit; }
  .other { position: relative; color: var(--muted); }
  .other input:not([type='checkbox']):not([type='radio']) { position: absolute; inset: 0; width: 100%; height: 100%; min-height: 0; margin: 0; padding: 0; opacity: 0; cursor: pointer; }
  .dep { padding: 8px 16px; border: 1px solid var(--border); border-radius: 14px; }

  /* el resumen y la acción quedan siempre a la vista al pie del panel */
  .end { position: sticky; bottom: -24px; z-index: 2; display: flex; align-items: center; gap: 12px; margin: 0 -24px -24px; padding: 14px 24px; background: color-mix(in srgb, var(--surface) 92%, transparent); -webkit-backdrop-filter: blur(12px); backdrop-filter: blur(12px); border-top: 1px solid var(--border); }
  .end p { flex: 1; min-width: 0; margin: 0; display: grid; line-height: 1.35; }
  @media (max-width: 640px) { .days { margin-inline: -20px; padding-inline: 20px; } .end { bottom: calc(-24px - env(safe-area-inset-bottom)); margin: 0 -20px calc(-24px - env(safe-area-inset-bottom)); padding: 12px 20px calc(12px + env(safe-area-inset-bottom)); } }
</style>
