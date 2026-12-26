<script>
  import { onMount } from 'svelte';
  import BranchPicker from '$lib/BranchPicker.svelte';
  import Icon from '$lib/Icon.svelte';
  import AppointmentSummary from '$lib/ui/AppointmentSummary.svelte';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import MetricCard from '$lib/ui/MetricCard.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import BarChart from '$lib/ui/BarChart.svelte';
  import Surface from '$lib/ui/Surface.svelte';
  import { api } from '$lib/api.js';
  import { branches, loadBranches } from '$lib/branch.svelte.js';
  import { formatDay, money, plural } from '$lib/format.js';
  import { hasPos, session } from '$lib/session.svelte.js';
  import { clockToMin, fmtTime, longDate, addDays, minutesOfDay, todayIn } from '$lib/time.js';
  import { weekday } from '$lib/agenda.js';

  const me = session.me;
  const tz = me.business.timezone || 'America/Tijuana';
  const role = me.role;
  const sells = ['admin', 'cashier', 'reception'].includes(role) && hasPos();
  const today = todayIn(tz);

  let loading = $state(true);
  let error = $state('');
  let appts = $state([]);
  let staff = $state([]);
  let cash = $state(undefined); // undefined: aún no se sabe; null: caja cerrada
  let sales = $state(null); // { today, yesterday } solo administrador
  let week = $state(null); // ventas por día, últimos 7 días (solo quien ve «Ventas de hoy»)
  let now = $state(Date.now());

  async function load() {
    loading = true;
    error = '';
    const id = branches.id;
    if (!id) return (loading = false);
    try {
      const [ag, c, st, sy, wk] = await Promise.all([
        api('/api/agenda?' + new URLSearchParams({ branch_id: id, date: today })),
        sells ? api(`/api/cash/current?branch_id=${id}`).catch(() => null) : null,
        role === 'admin' && hasPos() ? api(`/api/reports/sales?from=${today}&to=${today}&branch_id=${id}`).catch(() => null) : null,
        role === 'admin' && hasPos() ? api(`/api/reports/sales?from=${addDays(today, -1)}&to=${addDays(today, -1)}&branch_id=${id}`).catch(() => null) : null,
        role === 'admin' && hasPos() ? api(`/api/reports/sales?from=${addDays(today, -6)}&to=${today}&branch_id=${id}`).catch(() => null) : null
      ]);
      staff = ag.staff;
      appts = ag.appointments.filter((a) => a.status !== 'cancelled' && (role !== 'staff' || a.staff_id === me.id));
      cash = sells ? (c?.session ?? null) : undefined;
      week = wk?.by_day ?? null;
      sales = st && sy ? { today: st, yesterday: sy } : null;
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  onMount(async () => {
    const tick = setInterval(() => (now = Date.now()), 60000);
    try {
      await loadBranches();
      await load();
    } catch (e) {
      error = e.message;
      loading = false;
    }
    return () => clearInterval(tick);
  });

  const sorted = $derived([...appts].sort((a, b) => a.starts_at.localeCompare(b.starts_at)));
  const isOpen = (a) => a.status === 'scheduled' || a.status === 'pending_payment';
  const upcoming = $derived(sorted.filter((a) => isOpen(a) && new Date(a.ends_at).getTime() > now));
  const next = $derived(upcoming[0]);
  const late = (a) => a.status === 'scheduled' && new Date(a.ends_at).getTime() <= now; // ya pasó y no se cobró
  const waiting = $derived(sorted.filter((a) => a.status === 'pending_payment').length);
  const toCharge = $derived(sorted.filter(late).length);
  const colorOf = (id) => `var(--p${(Math.max(0, staff.findIndex((s) => s.id === id)) % 6) + 1})`;
  const chart = $derived.by(() => {
    if (!week || !week.some((d) => d.total_cents > 0)) return [];
    const byDate = Object.fromEntries(week.map((d) => [d.date, d.total_cents]));
    return Array.from({ length: 7 }, (_, i) => {
      const date = addDays(today, i - 6), v = byDate[date] ?? 0;
      return { id: date, label: 'DLMMJVS'[new Date(date + 'T12:00:00').getDay()], value: v, formattedValue: '$' + Math.round(v / 100).toLocaleString('es-MX') };
    });
  });
  const pendingAppts = $derived(sorted.filter((a) => a.status === 'pending_payment'));
  const lateAppts = $derived(sorted.filter(late));
  // estado de la fila: [texto, tono]; sin estado propio, la siguiente cita se rotula «Siguiente»
  const statusOf = (a) =>
    a.status === 'pending_payment' ? ['Espera anticipo', 'warning']
    : a.status === 'completed' ? ['Cobrada', 'neutral']
    : a.status === 'no_show' ? ['No asistió', 'neutral']
    : late(a) ? ['Por cobrar', 'warning']
    : a.deposit_status === 'paid' ? ['Anticipo pagado', 'success']
    : next?.id === a.id ? ['Siguiente', 'accent']
    : ['', 'neutral'];

  const diff = $derived.by(() => {
    if (!sales) return null;
    const t = sales.today.collected_cents, y = sales.yesterday.collected_cents;
    if (!y) return t ? 'Ayer no hubo ventas' : null;
    const pct = Math.round(((t - y) / y) * 100);
    return pct === 0 ? 'Igual que ayer' : `${pct > 0 ? '+' : ''}${pct} % contra ayer`;
  });

  const first = me.name.trim().split(/\s+/)[0];
  const greeting = $derived.by(() => {
    const h = Number(new Date(now).toLocaleTimeString('en-GB', { timeZone: tz, hour: '2-digit' }));
    return h < 12 ? 'Buenos días' : h < 19 ? 'Buenas tardes' : 'Buenas noches';
  });
  const dateLabel = longDate(today).replace(/^./, (c) => c.toUpperCase()).replace(/ de \d{4}$/, '');
  // cuánto falta para la siguiente cita, en palabras
  const wait = $derived.by(() => {
    if (!next) return '';
    const m = Math.round((new Date(next.starts_at).getTime() - now) / 60000);
    if (m <= 0) return 'En curso';
    return m < 60 ? `En ${m} min` : `En ${Math.floor(m / 60)} h${m % 60 ? ` ${m % 60} min` : ''}`;
  });
  // línea del día: las citas de hoy en una franja de apertura a cierre, con la hora actual
  const strip = $derived.by(() => {
    const segs = staff.flatMap((s) => (s.week_hours?.[String(weekday(today))] ?? []).map((h) => [clockToMin(h.start), clockToMin(h.end)]));
    const live = sorted.map((a) => [minutesOfDay(a.starts_at, tz), minutesOfDay(a.ends_at, tz), a]);
    const pts = [...segs, ...live];
    if (!pts.length) return null;
    const lo = Math.floor(Math.min(...pts.map((p) => p[0])) / 60) * 60, hi = Math.ceil(Math.max(...pts.map((p) => p[1])) / 60) * 60, len = Math.max(60, hi - lo);
    const ends = [];
    const items = live.map(([s, e, a]) => {
      let row = ends.findIndex((x) => x <= s);
      if (row < 0) row = ends.length;
      ends[row] = e;
      return { a, row, left: ((s - lo) / len) * 100, width: ((e - s) / len) * 100 };
    });
    const n = minutesOfDay(new Date(now).toISOString(), tz), step = len > 420 ? 120 : 60;
    return { items, rows: Math.max(1, ends.length), now: n >= lo && n <= hi ? ((n - lo) / len) * 100 : null, marks: Array.from({ length: Math.floor(len / step) + 1 }, (_, k) => ({ left: ((k * step) / len) * 100, label: `${Math.floor((lo + k * step) / 60)}:00` })) };
  });
  const attended = $derived(sorted.filter((a) => a.status === 'completed').length);
</script>

<PageHeader title={`${greeting}, ${first}`} description={dateLabel}>
  {#snippet actions()}<BranchPicker onchange={load} />{/snippet}
</PageHeader>

{#if error}<InlineNotice tone="danger" message={error} />{/if}

{#if loading}
  <LoadingState rows={6} />
{:else if !branches.id}
  <EmptyState icon="store" title="No hay sucursales activas" description="Crea una en Ajustes para empezar a agendar." />
{:else}
  {#if me.business.status === 'trial' && me.business.trial_ends_at}
    <p class="banner">Prueba gratuita hasta el {formatDay(me.business.trial_ends_at)}.</p>
  {/if}

  <div class="lead">
    <section class="now sobre-tinta" aria-label="Siguiente cita">
      {#if next}
        <p class="k"><span class="pulse" aria-hidden="true"></span>{role === 'staff' ? 'Tu siguiente cita' : 'Siguiente cita'}<span class="wait">{wait}</span></p>
        <div class="who">
          <span class="hour">{fmtTime(next.starts_at, tz)}</span>
          <div><h2>{next.client_name}</h2><p>{next.service_name}{#if role !== 'staff'}{' con '}{next.staff_name}{/if}</p></div>
          <div class="do">
            <a class="btn dim" href={`/panel/agenda?cita=${next.id}&date=${today}`}>Ver cita</a>
            {#if sells && next.status === 'scheduled'}<a class="btn light" href={`/panel/ventas?cita=${next.id}`}>Cobrar</a>{/if}
          </div>
        </div>
      {:else}
        <p class="k">{sorted.length ? 'Día terminado' : 'Día libre'}</p>
        <div class="who">
          <div><h2>{sorted.length ? 'Ya no quedan citas hoy' : 'Hoy no hay citas todavía'}</h2><p>{sorted.length ? `${plural(attended, 'cita atendida', 'citas atendidas')} de ${sorted.length}` : 'Agenda una o comparte tu enlace de reservas.'}</p></div>
          <div class="do"><a class="btn light" href="/panel/agenda?nueva=1">Nueva cita</a></div>
        </div>
      {/if}
      {#if strip}
        <div class="strip" aria-hidden="true">
          <div class="track" style="--rows: {strip.rows}">
            {#each strip.items as it (it.a.id)}<i class:past={!isOpen(it.a) || late(it.a)} class:next={next?.id === it.a.id} style="left: {it.left}%; width: calc({it.width}% - 2px); top: calc({it.row} * (var(--h) + 3px))"></i>{/each}
            {#if strip.now !== null}<b style="left: {strip.now}%"></b>{/if}
          </div>
          <div class="marks">{#each strip.marks as m (m.left)}<span style="left: {m.left}%">{m.label}</span>{/each}</div>
        </div>
      {/if}
    </section>

    <div class="metrics">
      <MetricCard label="Citas por atender" value={upcoming.length} hint={`de ${plural(sorted.length, 'cita', 'citas')} hoy`} href="/panel/agenda" />
      {#if sales}
        <MetricCard label="Ventas de hoy" value={money(sales.today.collected_cents)} hint={diff ?? plural(sales.today.sales, 'venta', 'ventas')} href="/panel/reportes" />
      {/if}
      {#if sells}
        {#if cash}
          <MetricCard label="En caja" value={money(cash.expected_cents)} hint="Efectivo esperado" href="/panel/caja" />
        {:else}
          <MetricCard label="Caja" value="Cerrada" hint="Toca para abrirla" href="/panel/caja" />
        {/if}
      {/if}
      {#if sells || role === 'admin'}
        <MetricCard label="Sin cobrar" value={toCharge} hint={toCharge ? 'ya terminaron' : 'Todo está cobrado'} />
      {:else}
        <MetricCard label="Atendidas" value={attended} hint="hoy" />
      {/if}
    </div>
  </div>

  <div class="today">
    <Surface title={role === 'staff' ? 'Tu día' : 'Agenda de hoy'} padding="compact">
      {#snippet actions()}<a class="btn quiet sm" href="/panel/agenda">Abrir agenda<Icon name="chevron-right" size={16} /></a>{/snippet}
      {#if sorted.length === 0}
        <EmptyState title="Hoy no hay citas todavía" description="Cuando agendes o te reserven en línea, aparecerán aquí.">
          {#snippet actions()}<a class="btn ghost" href="/panel/agenda?nueva=1">Agendar una cita</a>{/snippet}
        </EmptyState>
      {:else}
        <ol class="slots">
          {#each sorted as a (a.id)}
            {@const st = statusOf(a)}
            <li class:next={next?.id === a.id} class:done={a.status === 'completed' || a.status === 'no_show'}>
              <AppointmentSummary
                client={a.client_name}
                service={a.service_name}
                staff={a.staff_name}
                color={colorOf(a.staff_id)}
                compact
                href={`/panel/agenda?cita=${a.id}&date=${today}`}
                timeLabel={fmtTime(a.starts_at, tz)}
                statusLabel={st[0]}
                tone={st[1]}
              >
                {#snippet actions()}
                  {#if sells && a.status === 'scheduled' && (late(a) || a.arrived_at || next?.id === a.id)}
                    <a class="btn sm" class:ghost={!late(a)} href={`/panel/ventas?cita=${a.id}`}>Cobrar</a>
                  {/if}
                {/snippet}
              </AppointmentSummary>
            </li>
          {/each}
        </ol>
      {/if}
    </Surface>

    <aside aria-label="Resumen del día">
      <Surface title="Por resolver" padding="compact">
        {#if lateAppts.length === 0 && pendingAppts.length === 0}
          <p class="calm"><span><Icon name="check" size={16} /></span>Todo en orden, nada pendiente.</p>
        {/if}
        {#if lateAppts.length}
          <h3>Terminaron y falta cobrar</h3>
          <ul>
            {#each lateAppts as a (a.id)}
              <li><span><b>{a.client_name}</b><small>{fmtTime(a.starts_at, tz)} · {a.service_name}</small></span>{#if sells}<a class="btn sm" href={`/panel/ventas?cita=${a.id}`}>Cobrar</a>{/if}</li>
            {/each}
          </ul>
        {/if}
        {#if pendingAppts.length}
          <h3>Esperan su anticipo</h3>
          <ul>
            {#each pendingAppts as a (a.id)}
              <li><span><b>{a.client_name}</b><small>{fmtTime(a.starts_at, tz)} · {a.service_name}</small></span><a class="btn ghost sm" href={`/panel/agenda?cita=${a.id}&date=${today}`}>Revisar</a></li>
            {/each}
          </ul>
        {/if}
      </Surface>
      {#if chart.length}
        <Surface title="Últimos 7 días" description={money(chart.reduce((n, d) => n + d.value, 0)) + ' vendidos'} padding="compact">
          <BarChart label="Ventas de los últimos 7 días" items={chart} selectedId={today} />
        </Surface>
      {/if}
    </aside>
  </div>
{/if}

<style>
  .lead { display: grid; gap: 16px; margin-bottom: 16px; }

  /* la siguiente cita: el único bloque marino de la pantalla, porque es lo primero que se busca */
  .now { display: grid; align-content: space-between; gap: 24px; min-width: 0; padding: 24px; border-radius: var(--radius); background: var(--ink); color: var(--ink-text); }
  .now p { margin: 0; }
  .k { display: flex; align-items: center; gap: 8px; font-size: 0.875rem; font-weight: 500; color: var(--ink-text); }
  .wait { margin-left: auto; padding: 3px 10px; border-radius: 999px; background: var(--ink-rev); color: var(--ink-rev-text); font-weight: 600; font-size: 0.8125rem; font-variant-numeric: tabular-nums; }
  .pulse { width: 8px; height: 8px; border-radius: 50%; background: var(--ink-text); animation: late 2s ease-in-out infinite; }
  @keyframes late { 50% { opacity: 0.35; } }
  .who { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 20px; }
  .who > div:not(.do) { flex: 1 1 200px; min-width: 0; }
  .hour { font-size: 2.75rem; font-weight: 600; line-height: 1; letter-spacing: -0.05em; font-variant-numeric: tabular-nums; }
  h2 { margin: 0; font-size: 1.25rem; overflow-wrap: anywhere; }
  .who p { color: var(--ink-muted); font-size: 0.9375rem; }
  .do { display: flex; gap: 8px; }
  .btn.dim { background: transparent; border-color: var(--ink-text); color: var(--ink-text); }
  .btn.dim:hover { background: color-mix(in srgb, var(--ink-text) 10%, transparent); }

  .strip { --h: 8px; }
  .track { position: relative; height: calc(var(--rows) * (var(--h) + 3px)); min-height: 24px; }
  .track i { position: absolute; height: var(--h); border-radius: 4px; background: var(--ink-text); }
  .track i.past { opacity: 0.3; }
  .track i:not(.past, .next) { opacity: 0.65; }
  .track b { position: absolute; top: -5px; bottom: -5px; width: 2px; border-radius: 1px; background: var(--ink-text); }
  .track b::before { content: ''; position: absolute; top: -4px; left: -3px; width: 8px; height: 8px; border-radius: 50%; background: var(--ink-text); }
  .marks { position: relative; height: 16px; margin-top: 10px; border-top: 1px solid color-mix(in srgb, var(--ink-text) 30%, transparent); font-size: 0.75rem; color: var(--ink-muted); font-variant-numeric: tabular-nums; }
  .marks span { position: absolute; top: 6px; transform: translateX(-50%); }
  .marks span:first-child { transform: none; }
  .marks span:last-child { transform: translateX(-100%); }

  /* las cuatro cifras viven en una sola pieza reglada, siempre en el mismo lugar */
  .metrics { display: grid; grid-template-columns: 1fr 1fr; gap: 1px; overflow: hidden; background: var(--border); border: 1px solid var(--border); border-radius: var(--radius); }
  .metrics :global(.metric) { border: 0; border-radius: 0; }
  .today { display: grid; gap: 16px; grid-template-columns: minmax(0, 1fr); align-items: start; }
  @media (min-width: 1100px) {
    .lead { grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr); }
    .today { grid-template-columns: minmax(0, 1fr) 340px; }
  }
  @media (min-width: 640px) and (max-width: 1099px) { .metrics { grid-template-columns: repeat(4, 1fr); } }

  .slots { list-style: none; margin: 0 -8px; padding: 0; }
  .slots li { position: relative; padding: 0 8px; border-radius: 12px; transition: background-color var(--dur-ui) var(--ease); }
  .slots li + li::before { content: ''; position: absolute; top: 0; left: 8px; right: 8px; height: 1px; background: var(--border); }
  .slots li:hover { background: var(--surface-2); }
  .slots li :global(.appt) { border-bottom: 0; }
  .slots li.next { background: var(--accent-soft); }
  .slots li.next::before, .slots li.next + li::before { opacity: 0; }
  .slots li.done :global(.who strong), .slots li.done :global(.time) { color: var(--muted); font-weight: 500; }

  aside { display: grid; gap: 16px; min-width: 0; }
  aside h3 { margin: 12px 0 4px; font-size: 0.8125rem; font-weight: 500; letter-spacing: 0; color: var(--muted); }
  aside h3:first-of-type { margin-top: 0; }
  .calm { display: flex; align-items: center; gap: 10px; margin: 0; font-size: 0.9375rem; color: var(--muted); }
  .calm span { display: grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; background: var(--success-soft); color: var(--success); }
  aside ul { list-style: none; margin: 0; padding: 0; }
  aside li { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 56px; border-top: 1px solid var(--border); }
  aside li:first-child { border-top: 0; }
  aside li span { display: grid; min-width: 0; line-height: 1.3; }
  aside li b { font-weight: 600; font-size: 0.9375rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  aside li small { color: var(--muted); font-size: 0.8125rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  aside :global(.chart) { gap: 6px; height: 180px; }
  @media (max-width: 560px) { .now { padding: 20px; gap: 20px; } .do { width: 100%; } .do .btn { flex: 1; } .hour { font-size: 2.25rem; } }
</style>
