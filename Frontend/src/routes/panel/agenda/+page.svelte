<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import Icon from '$lib/Icon.svelte';
  import Modal from '$lib/Modal.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import SegmentedControl from '$lib/ui/SegmentedControl.svelte';
  import StatusBadge from '$lib/ui/StatusBadge.svelte';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import NewAppointment from '$lib/NewAppointment.svelte';
  import AppointmentDetail from '$lib/AppointmentDetail.svelte';
  import BlockForm from '$lib/BlockForm.svelte';
  import { api } from '$lib/api.js';
  import { addDays, clockToMin, fmtTime, minToClock, minutesOfDay, todayIn } from '$lib/time.js';
  import { dayHead, gaps, rangeFor, rangeLabel, shift, weekday, withLanes } from '$lib/agenda.js';
  import { hasPos, session } from '$lib/session.svelte.js';
  import { avisar, confirmar } from '$lib/avisos.svelte.js';

  const PX = 1.6; // píxeles por minuto
  const tz = session.me.business.timezone || 'America/Tijuana';
  const role = session.me.role;
  const canBook = ['admin', 'reception', 'staff'].includes(role);
  const sells = ['admin', 'cashier', 'reception'].includes(role) && hasPos();
  const VIEWS = [['day', 'Día'], ['week', 'Semana'], ['month', 'Mes'], ['list', 'Lista']];
  const VIEW_OPTIONS = VIEWS.map(([value, label]) => ({ value, label }));
  const KEY = 'miestudio-agenda-view';

  let branches = $state([]);
  let branchId = $state(null);
  let date = $state(todayIn(tz));
  let view = $state('day');
  let who = $state(role === 'staff' ? session.me.id : 0); // 0 = todos
  let data = $state(null);
  let error = $state('');
  let showCancelled = $state(false);
  let newOpen = $state(false);
  let blockOpen = $state(false);
  let detail = $state(null);
  let detailOpen = $state(false);
  let seq = 0;

  async function load() {
    if (!branchId) return;
    const mine = ++seq;
    const { from, days } = rangeFor(view, date);
    try {
      const r = await api('/api/agenda?' + new URLSearchParams({ branch_id: branchId, date: from, days }));
      if (mine === seq) {
        data = r;
        error = '';
      }
    } catch (e) {
      if (mine === seq) error = e.message;
    }
  }

  onMount(async () => {
    try {
      const saved = localStorage.getItem(KEY);
      if (VIEWS.some(([v]) => v === saved)) view = saved;
      else if (window.matchMedia('(max-width: 699px)').matches) view = 'list';
    } catch {}
    try {
      branches = (await api('/api/branches')).filter((b) => b.active);
      branchId = branches[0]?.id ?? null;
      await load();
    } catch (e) {
      error = e.message;
    }
  });

  function setView(v) {
    view = v;
    try { localStorage.setItem(KEY, v); } catch {}
    load();
  }
  const go = (d) => {
    date = d;
    load();
  };
  // desde el mes o la semana, un día se abre en la vista de día
  const openDay = (d) => {
    date = d;
    setView('day');
  };

  const dateOf = (iso) => new Date(iso).toLocaleDateString('en-CA', { timeZone: tz });
  const staffAll = $derived(data?.staff ?? []);
  const shown = $derived(who ? staffAll.filter((s) => s.id === who) : staffAll);
  const color = (id) => `var(--p${(Math.max(0, staffAll.findIndex((s) => s.id === id)) % 6) + 1})`;

  const appts = $derived(
    (data?.appointments ?? []).filter((a) => (showCancelled || a.status !== 'cancelled') && (!who || a.staff_id === who))
  );
  const blocks = $derived((data?.blocks ?? []).filter((b) => !who || b.user_id === who));
  const apptsOn = (d) => appts.filter((a) => dateOf(a.starts_at) === d);
  const blocksOn = (d) => blocks.filter((b) => dateOf(b.starts_at) === d);
  // en el mes solo cuentan los días del mes (la cuadrícula trae también días vecinos)
  const counts = $derived(appts.filter((a) => a.status === 'scheduled' && (view !== 'month' || dateOf(a.starts_at).slice(0, 7) === date.slice(0, 7))).length);
  const cap = (t) => t.charAt(0).toUpperCase() + t.slice(1);

  // horario de trabajo de un día de la semana (0 = domingo) de las personas que se muestran: [[ini, fin], ...] en minutos
  const segsOf = (staff, wd) => (staff.week_hours?.[String(wd)] ?? []).map((h) => [clockToMin(h.start), clockToMin(h.end)]);
  const unionSegs = (wd) => shown.flatMap((s) => segsOf(s, wd));

  // rango de horas visible: 8–20, ampliado a lo que haya de horarios y citas
  const range = $derived.by(() => {
    let lo = 8 * 60, hi = 20 * 60;
    for (const s of shown) for (const wd of Object.keys(s.week_hours ?? {})) for (const [a, b] of segsOf(s, wd)) (lo = Math.min(lo, a), (hi = Math.max(hi, b)));
    for (const a of appts) (lo = Math.min(lo, minutesOfDay(a.starts_at, tz)), (hi = Math.max(hi, minutesOfDay(a.ends_at, tz))));
    return { start: Math.floor(lo / 60) * 60, end: Math.ceil(hi / 60) * 60 };
  });
  const height = $derived((range.end - range.start) * PX);
  const hours = $derived(Array.from({ length: (range.end - range.start) / 60 + 1 }, (_, i) => range.start + i * 60));
  const top = (iso) => (minutesOfDay(iso, tz) - range.start) * PX;
  const span = (a, b) => Math.max((minutesOfDay(b, tz) - minutesOfDay(a, tz)) * PX, 22);

  const weekDays = $derived(view === 'week' ? Array.from({ length: 7 }, (_, i) => addDays(rangeFor('week', date).from, i)) : []);
  const monthDays = $derived(view === 'month' ? Array.from({ length: 42 }, (_, i) => addDays(rangeFor('month', date).from, i)) : []);
  const today = todayIn(tz);
  const inMonth = (d) => d.slice(0, 7) === date.slice(0, 7);

  // citas de un día de la semana acomodadas en carriles cuando se empalman (varias personas a la vez)
  const laneAppts = (d) => withLanes(apptsOn(d), (a) => minutesOfDay(a.starts_at, tz), (a) => Math.max(minutesOfDay(a.ends_at, tz), minutesOfDay(a.starts_at, tz) + 20));
  const lane = (a) => `left: calc(${(a.lane / a.lanes) * 100}% + 2px); width: calc(${100 / a.lanes}% - 4px)`;

  const listItems = $derived([...appts].sort((a, b) => a.starts_at.localeCompare(b.starts_at)));
  // la siguiente cita agendada de hoy (solo presentación: se destaca con un filete)
  const nextId = $derived(view === 'month' ? null : (listItems.find((a) => a.status === 'scheduled' && dateOf(a.starts_at) === today && new Date(a.starts_at).getTime() > Date.now())?.id ?? null));
  const STATE = { completed: ['Cobrada', 'muted'], no_show: ['No asistió', 'muted'], cancelled: ['Cancelada', 'muted'] };
  // lo que dice una cita además de su estado: llegó, confirmada o qué falta de su anticipo por transferencia
  const mark = (a) => {
    if (a.status === 'pending_payment') {
      if (a.deposit_method === 'transfer') return a.proof_at ? 'Revisar comprobante' : 'Falta comprobante';
      return 'Espera anticipo';
    }
    if (a.status !== 'scheduled') return null;
    return a.refund_due ? 'Devolver anticipo' : a.arrived_at ? 'Llegó' : a.confirmed_at ? 'Confirmada' : null;
  };
  const tone = (a) => (STATE[a.status] ? 'neutral' : needsAction(a) || a.status === 'pending_payment' ? 'warning' : 'success');
  const needsAction = (a) => (a.status === 'pending_payment' && a.deposit_method === 'transfer' && !!a.proof_at) || a.refund_due;

  function openDetail(a) {
    detail = a;
    detailOpen = true;
  }

  async function removeBlock(b) {
    if (!canBook || !(await confirmar({ title: '¿Quitar este bloqueo?', text: `Se libera de ${fmtTime(b.starts_at, tz)} a ${fmtTime(b.ends_at, tz)}.`, action: 'Quitar bloqueo' }))) return;
    try {
      await api(`/api/blocks/${b.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      error = e.message;
    }
  }

  // un aviso de la campana abre la cita: ?cita=ID&date=AAAA-MM-DD
  $effect(() => {
    const id = Number(page.url.searchParams.get('cita'));
    const d = page.url.searchParams.get('date');
    if (id && branchId) openFromLink(id, d);
    // «Nueva cita» desde cualquier pantalla: ?nueva=1
    if (page.url.searchParams.has('nueva') && branchId) {
      const cid = page.url.searchParams.get('cliente');
      goto('/panel/agenda', { replaceState: true, noScroll: true, keepFocus: true });
      if (canBook) (cid ? api('/api/clients/' + Number(cid)).catch(() => null) : Promise.resolve(null)).then((client) => openNew({ client }));
    }
  });
  async function openFromLink(id, d) {
    await goto('/panel/agenda', { replaceState: true, noScroll: true, keepFocus: true });
    if (d) date = d;
    view = 'day';
    who = 0;
    await load();
    const a = (data?.appointments ?? []).find((x) => x.id === id);
    if (a) openDetail(a);
  }

  const done = async (text) => {
    newOpen = blockOpen = detailOpen = false;
    if (typeof text === 'string') avisar(text);
    await load();
  };

  // hora actual sobre la rejilla (se actualiza cada minuto) y desplazamiento inicial hasta ella
  let nowMin = $state(minutesOfDay(new Date().toISOString(), tz));
  let wrapEl = $state();
  onMount(() => {
    const t = setInterval(() => (nowMin = minutesOfDay(new Date().toISOString(), tz)), 60000);
    return () => clearInterval(t);
  });
  const nowTop = $derived(nowMin >= range.start && nowMin <= range.end ? (nowMin - range.start) * PX : null);
  let scrolled = '';
  $effect(() => {
    const key = `${view}|${date}`;
    if (!wrapEl || !data || scrolled === key || nowTop === null || !(view === 'week' ? weekDays.includes(today) : date === today)) return;
    scrolled = key;
    wrapEl.scrollTop = Math.max(0, nowTop - 160);
  });

  // un clic en un hueco libre de la rejilla abre «Nueva cita» con ese día, hora y persona
  let preset = $state(null);
  function openNew(p = null) {
    preset = p;
    newOpen = true;
  }
  function slotClick(e, d, staffId = null) {
    if (!canBook || e.target !== e.currentTarget) return;
    const min = range.start + Math.floor(e.offsetY / PX / 15) * 15;
    openNew({ date: d, staffId, time: minToClock(min) });
  }
  let hover = $state(null); // { key, top, label }: hueco bajo el cursor
  function slotHover(e, key) {
    if (!canBook || e.pointerType !== 'mouse') return;
    if (e.target !== e.currentTarget) return void (hover = null);
    const min = range.start + Math.floor(e.offsetY / PX / 15) * 15;
    hover = { key, top: (min - range.start) * PX, label: minToClock(min) };
  }
</script>

{#snippet body(a, showStaff)}
  <span class="t">{fmtTime(a.starts_at, tz)}</span>
  <span class="n">{a.client_name}</span>
  <span class="m">{#if showStaff}{a.staff_name} · {/if}{a.service_name}</span>
  {#if mark(a)}<em>{mark(a)}</em>{/if}
{/snippet}

<PageHeader title="Agenda" description="{counts} {counts === 1 ? 'cita por atender' : 'citas por atender'}{view === 'week' ? ' esta semana' : view === 'month' ? ' este mes' : date === today ? ' hoy' : ' este día'}{who && staffAll.length ? ' · ' + staffAll.find((s) => s.id === who)?.name : ''}">
  {#snippet actions()}
    {#if canBook && branchId}
      <button class="btn ghost" onclick={() => (blockOpen = true)}><Icon name="lock" size={18} />Bloquear horario</button>
      <button class="btn" onclick={() => openNew()}><Icon name="plus" size={18} />Nueva cita</button>
    {/if}
  {/snippet}
</PageHeader>

{#if error}<InlineNotice tone="danger" message={error} />{/if}

<div class="canvas">
  <div class="bar">
    <div class="nav">
      <button class="icon-btn" onclick={() => go(shift(view, date, -1))} aria-label="Anterior"><Icon name="chevron-left" size={20} /></button>
      <button class="icon-btn" onclick={() => go(shift(view, date, 1))} aria-label="Siguiente"><Icon name="chevron-right" size={20} /></button>
      <button class="btn ghost sm" onclick={() => go(todayIn(tz))} disabled={date === today}>Hoy</button>
      <label class="when-lbl"><span>{cap(rangeLabel(view, date)).replace(/ de \d{4}$/, '')}</span><Icon name="chevron-down" size={16} />
        <input type="date" bind:value={date} onchange={load} aria-label="Elegir fecha" onclick={(e) => e.currentTarget.showPicker?.()} />
      </label>
    </div>
    <div class="opts">
      {#if branches.length > 1}
        <select class="branchsel" bind:value={branchId} onchange={load} aria-label="Sucursal">
          {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
        </select>
      {/if}
      <button class="btn quiet sm canc" aria-pressed={showCancelled} onclick={() => (showCancelled = !showCancelled)}><Icon name={showCancelled ? 'eye-off' : 'eye'} size={16} />Canceladas</button>
      <SegmentedControl label="Vista" options={VIEW_OPTIONS} value={view} onchange={setView} />
    </div>
  </div>

  {#if staffAll.length > 1}
  <div class="people" role="group" aria-label="Persona">
      <button aria-pressed={who === 0} onclick={() => (who = 0)}>Todos</button>
      {#each staffAll as s (s.id)}
        <button aria-pressed={who === s.id} onclick={() => (who = who === s.id ? 0 : s.id)} style="--c: {color(s.id)}"><i class="dot"></i>{s.name}</button>
      {/each}
  </div>
  {/if}

  {#if !data}
    {#if !error}<LoadingState label="Cargando la agenda…" />{/if}
  {:else if staffAll.length === 0}
    <EmptyState icon="users" title="Aún no hay personas en la agenda">
      {#snippet actions()}
        {#if role === 'admin'}<span>Ve a <a href="/panel/equipo">Equipo</a>, marca «En agenda» y define su horario.</span>{/if}
      {/snippet}
    </EmptyState>

  {:else if view === 'list'}
    {#if listItems.length === 0}
      <EmptyState title="No hay citas {who ? 'para esta persona ' : ''}este día" description="Elige otra fecha o agenda la primera.">
        {#snippet actions()}{#if canBook}<button class="btn" onclick={() => openNew()}>Nueva cita</button>{/if}{/snippet}
      </EmptyState>
    {:else}
      <ol class="daylist">
        {#each listItems as a (a.id)}
          <li class:cancelled={a.status === 'cancelled'} class:next={a.id === nextId}>
            <button class="row" onclick={() => openDetail(a)}>
              <time class="when" datetime={a.starts_at}>{fmtTime(a.starts_at, tz)}</time>
              <span class="what">
                <b>{a.client_name}</b>
                <span class="meta">{a.service_name}{#if !who}<span class="sep" aria-hidden="true">·</span><span class="stf"><i class="dot" style="background: {color(a.staff_id)}"></i>{a.staff_name}</span>{/if}</span>
                {#if a.id === nextId || STATE[a.status] || a.deposit_status === 'paid' || mark(a)}
                  <span class="tags">
                    {#if a.id === nextId}<StatusBadge label="Siguiente" tone="accent" />{/if}
                    {#if STATE[a.status] || a.deposit_status === 'paid' || mark(a)}<StatusBadge label={STATE[a.status]?.[0] ?? mark(a) ?? 'Anticipo pagado'} tone={tone(a)} />{/if}
                  </span>
                {/if}
              </span>
            </button>
            {#if sells && a.status === 'scheduled' && (a.id === nextId || a.arrived_at || new Date(a.ends_at) < new Date())}<a class="btn sm ghost" href={`/panel/ventas?cita=${a.id}`}>Cobrar</a>{/if}
          </li>
        {/each}
      </ol>
    {/if}

  {:else if view === 'day'}
    <div class="wrap cal" bind:this={wrapEl}>
      <div class="grid" style="grid-template-columns: 60px repeat({shown.length}, minmax(168px, 1fr))">
        <div class="corner"></div>
        {#each shown as s (s.id)}<div class="colhead" style="--c: {color(s.id)}"><span class="ini" aria-hidden="true">{s.name.split(' ').filter((w) => /[A-ZÁÉÍÓÚÑ]/i.test(w[0])).slice(0, 2).map((w) => w[0]).join('')}</span><span class="cn"><b>{s.name}</b><small>{apptsOn(date).filter((a) => a.staff_id === s.id && a.status !== 'cancelled').length || 'Sin'} {apptsOn(date).filter((a) => a.staff_id === s.id && a.status !== 'cancelled').length === 1 ? 'cita' : 'citas'}</small></span></div>{/each}
        <div class="axis" style="height: {height}px">
          {#each hours as h (h)}<span style="top: {(h - range.start) * PX}px">{minToClock(h)}</span>{/each}
          {#if nowTop !== null && (view === 'week' ? weekDays.includes(today) : date === today)}<em style="top: {nowTop}px">{minToClock(nowMin)}</em>{/if}
        </div>
        {#each shown as s (s.id)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
          <div class="col" class:book={canBook} style="height: {height}px; --hour: {60 * PX}px" onclick={(e) => slotClick(e, date, s.id)} onpointermove={(e) => slotHover(e, s.id)} onpointerleave={() => (hover = null)}>
            {#if hover?.key === s.id}<div class="ghost-slot" style="top: {hover.top}px; height: {30 * PX}px">+ Cita {hover.label}</div>{/if}
            {#if nowTop !== null && date === today}<div class="nowline" style="top: {nowTop}px"></div>{/if}
            {#each gaps(segsOf(s, weekday(date)), range.start, range.end) as [a, b]}
              <div class="closed" style="top: {(a - range.start) * PX}px; height: {(b - a) * PX}px"></div>
            {/each}
            {#if segsOf(s, weekday(date)).length === 0}<span class="off">No trabaja este día</span>{/if}
            {#each blocksOn(date).filter((b) => b.user_id === s.id) as b (b.id)}
              <button class="block" style="top: {top(b.starts_at)}px; height: {span(b.starts_at, b.ends_at)}px" onclick={() => removeBlock(b)}
                aria-label="Bloqueo {fmtTime(b.starts_at, tz)} a {fmtTime(b.ends_at, tz)}">
                <b>{fmtTime(b.starts_at, tz)}–{fmtTime(b.ends_at, tz)}</b> {b.reason || 'Bloqueado'}
              </button>
            {/each}
            {#each apptsOn(date).filter((a) => a.staff_id === s.id) as a (a.id)}
              <button class="appt {a.status}" class:online={a.source === 'online'} class:arrived={a.status === 'scheduled' && a.arrived_at} class:action={needsAction(a)} class:next={a.id === nextId} class:short={new Date(a.ends_at) - new Date(a.starts_at) < 40 * 60000}
                title="{fmtTime(a.starts_at, tz)}–{fmtTime(a.ends_at, tz)} · {a.client_name} · {a.service_name} · {a.staff_name}"
                style="top: {top(a.starts_at)}px; height: {span(a.starts_at, a.ends_at)}px; --who: {color(a.staff_id)}" onclick={() => openDetail(a)}>
                {@render body(a, false)}
              </button>
            {/each}
          </div>
        {/each}
      </div>
    </div>

  {:else if view === 'week'}
    <div class="wrap cal" bind:this={wrapEl}>
      <div class="grid" style="grid-template-columns: 60px repeat(7, minmax(128px, 1fr))">
        <div class="corner"></div>
        {#each weekDays as d (d)}
          <button class="colhead dayhead" class:today={d === today} onclick={() => openDay(d)} aria-label="Abrir el día {d}">
            <span>{dayHead(d).name}</span><b>{dayHead(d).num}</b>
          </button>
        {/each}
        <div class="axis" style="height: {height}px">
          {#each hours as h (h)}<span style="top: {(h - range.start) * PX}px">{minToClock(h)}</span>{/each}
          {#if nowTop !== null && (view === 'week' ? weekDays.includes(today) : date === today)}<em style="top: {nowTop}px">{minToClock(nowMin)}</em>{/if}
        </div>
        {#each weekDays as d (d)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
          <div class="col" class:book={canBook} class:todaycol={d === today} style="height: {height}px; --hour: {60 * PX}px" onclick={(e) => slotClick(e, d)} onpointermove={(e) => slotHover(e, d)} onpointerleave={() => (hover = null)}>
            {#if hover?.key === d}<div class="ghost-slot" style="top: {hover.top}px; height: {30 * PX}px">+ {hover.label}</div>{/if}
            {#if nowTop !== null && d === today}<div class="nowline" style="top: {nowTop}px"></div>{/if}
            {#each gaps(unionSegs(weekday(d)), range.start, range.end) as [a, b]}
              <div class="closed" style="top: {(a - range.start) * PX}px; height: {(b - a) * PX}px"></div>
            {/each}
            {#each blocksOn(d) as b (b.id)}
              <button class="block" style="top: {top(b.starts_at)}px; height: {span(b.starts_at, b.ends_at)}px" onclick={() => removeBlock(b)}
                aria-label="Bloqueo {fmtTime(b.starts_at, tz)} a {fmtTime(b.ends_at, tz)}">
                <b>{fmtTime(b.starts_at, tz)}</b> {b.reason || 'Bloqueado'}
              </button>
            {/each}
            {#each laneAppts(d) as a (a.id)}
              <button class="appt tight {a.status}" class:online={a.source === 'online'} class:arrived={a.status === 'scheduled' && a.arrived_at} class:action={needsAction(a)} class:next={a.id === nextId} class:short={new Date(a.ends_at) - new Date(a.starts_at) < 40 * 60000}
                title="{fmtTime(a.starts_at, tz)}–{fmtTime(a.ends_at, tz)} · {a.client_name} · {a.service_name} · {a.staff_name}"
                style="top: {top(a.starts_at)}px; height: {span(a.starts_at, a.ends_at)}px; {lane(a)}; --who: {color(a.staff_id)}" onclick={() => openDetail(a)}>
                {@render body(a, !who)}
              </button>
            {/each}
          </div>
        {/each}
      </div>
    </div>

  {:else}
    <div class="month cal">
      {#each ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'] as n}<div class="mh">{n}</div>{/each}
      {#each monthDays as d (d)}
        {@const list = apptsOn(d)}
        <button class="cell" class:out={!inMonth(d)} class:today={d === today} onclick={() => openDay(d)} aria-label="{d}: {list.length} citas">
          <span class="num">{Number(d.slice(8))}</span>
          {#each list.slice(0, 3) as a (a.id)}
            <span class="mini" class:cancelled={a.status === 'cancelled'} class:action={needsAction(a)} title={a.staff_name}><i class="dot" style="background: {color(a.staff_id)}"></i><b>{fmtTime(a.starts_at, tz)}</b><span>{a.client_name}</span></span>
          {/each}
          {#if list.length > 3}<span class="more">+{list.length - 3} más</span>{/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<Modal bind:open={newOpen} title="Nueva cita" side>
  <NewAppointment {branchId} date={preset?.date ?? date} staff={preset?.staffId ?? null} time={preset?.time ?? ''} who={preset?.client ?? null} {tz} ondone={(d) => ((date = typeof d === 'string' ? d : date), done('Cita agendada'))} />
</Modal>
<Modal bind:open={blockOpen} title="Bloquear horario">
  <BlockForm staff={data?.staff ?? []} {date} {tz} selfId={role === 'staff' ? session.me.id : null} ondone={() => done('Horario bloqueado')} />
</Modal>
<Modal bind:open={detailOpen} title="Cita" side>
  {#if detail}<AppointmentDetail appt={detail} {tz} date={dateOf(detail.starts_at)} {canBook} ondone={done} />{/if}
</Modal>

<style>
  /* cifras de ancho fijo en toda la agenda, para que horas y fechas se lean parejas */
  .canvas, .cal, .nav, .people, .daylist { font-variant-numeric: tabular-nums lining-nums; }

  .canvas { overflow: hidden; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); }
  .bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 16px; padding: 14px 16px 10px; }
  .nav, .opts { display: flex; align-items: center; gap: 4px; min-width: 0; }
  .opts { gap: 8px; }
  .nav .btn { margin: 0 6px 0 4px; }
  /* la fecha es el título de la rejilla y también abre el calendario */
  .when-lbl { position: relative; display: inline-flex; align-items: center; gap: 6px; min-height: 40px; padding: 0 10px; min-width: 0; border-radius: var(--radius-sm); font-size: 1.125rem; font-weight: 600; letter-spacing: -0.025em; cursor: pointer; }
  .when-lbl span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .when-lbl :global(svg) { flex: none; color: var(--muted); }
  .when-lbl:hover { background: var(--surface-2); }
  .when-lbl:focus-within { outline: 2px solid var(--accent); }
  .when-lbl input:not([type='checkbox']):not([type='radio']) { position: absolute; inset: 0; width: 100%; height: 100%; min-height: 0; margin: 0; padding: 0; opacity: 0; cursor: pointer; }
  .branchsel { width: auto; margin: 0; }

  /* filtro por persona: el color es un punto junto al nombre y tiñe la elegida */
  .people { display: flex; align-items: center; gap: 6px; padding: 0 16px 14px; border-bottom: 1px solid var(--border); overflow-x: auto; scrollbar-width: none; }
  .people button { flex: none; display: inline-flex; align-items: center; gap: 8px; min-height: 34px; padding: 0 12px; font: inherit; font-size: 0.875rem; font-weight: 500; color: var(--muted); background: transparent; border: 1px solid var(--border); border-radius: 999px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease), color var(--dur-ui) var(--ease); }
  .people button:hover { color: var(--text); border-color: var(--control-border); }
  .people button[aria-pressed='true'] { color: var(--on-who); background: var(--c); border-color: transparent; font-weight: 600; }
  .people button:first-child[aria-pressed='true'] { color: var(--mark-ink); background: var(--mark); }
  .canc { color: var(--muted); }
  .canc[aria-pressed='true'] { background: var(--surface-2); color: var(--text); }
  @media (pointer: coarse) { .people button { min-height: 44px; } }
  .dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; flex: none; background: var(--c); }
  .people [aria-pressed='true'] .dot { background: var(--on-who); }

  /* lista: cada fila es un botón */
  .daylist { list-style: none; margin: 0; padding: 8px; }
  .daylist li { position: relative; display: flex; align-items: center; gap: 8px; padding-right: 12px; border-radius: 12px; transition: background-color var(--dur-ui) var(--ease); }
  .daylist li + li::before { content: ''; position: absolute; top: 0; left: 12px; right: 12px; height: 1px; background: var(--border); }
  .daylist li:hover { background: var(--surface-2); }
  .daylist li.next { background: var(--accent-soft); }
  .daylist li.next::before, .daylist li.next + li::before { opacity: 0; }
  .daylist li.cancelled b { text-decoration: line-through; color: var(--muted); }
  .daylist .row { flex: 1; min-width: 0; display: grid; grid-template-columns: 3.4rem 1fr; gap: 12px; align-items: baseline; min-height: 64px; padding: 12px; font: inherit; text-align: left; color: var(--text); background: transparent; border: 0; border-radius: 12px; cursor: pointer; }
  .daylist .row:focus-visible { outline-offset: -2px; }
  .daylist .when { font-weight: 600; letter-spacing: -0.02em; }
  .daylist .what { display: grid; gap: 2px; justify-items: start; min-width: 0; line-height: 1.35; }
  .daylist .what b { font-weight: 600; font-size: 0.9375rem; }
  .daylist .meta { font-size: 0.875rem; color: var(--muted); }
  .daylist .sep { margin: 0 6px; }
  .daylist .stf { display: inline-flex; align-items: center; gap: 6px; }
  .tags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; }

  /* rejilla de horas: día y semana */
  .wrap { overflow: auto; max-height: max(480px, calc(100dvh - 310px)); overscroll-behavior: contain; }
  .grid { display: grid; min-width: min-content; }
  .corner, .colhead { position: sticky; top: 0; z-index: 5; background: var(--surface); border-bottom: 1px solid var(--border); }
  .corner { left: 0; z-index: 6; }
  .colhead { display: flex; align-items: center; gap: 10px; min-width: 0; min-height: 60px; padding: 8px 12px; border-left: 1px solid var(--border); }
  .ini { flex: none; display: grid; place-items: center; width: 34px; height: 34px; border-radius: 50%; font-size: 0.78rem; font-weight: 600; color: var(--c); background: color-mix(in srgb, var(--c) 13%, var(--surface)); }
  .cn { display: grid; min-width: 0; line-height: 1.3; }
  .cn b { font-size: 0.875rem; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .cn small { font-size: 0.78rem; color: var(--muted); }
  .dayhead { flex-direction: column; justify-content: center; gap: 2px; font: inherit; color: var(--text); border-top: 0; border-right: 0; cursor: pointer; }
  .dayhead span { font-size: 0.8125rem; font-weight: 500; color: var(--muted); }
  .dayhead span::first-letter { text-transform: uppercase; }
  .dayhead b { display: grid; place-items: center; min-width: 32px; height: 32px; font-size: 1.0625rem; font-weight: 600; border-radius: 999px; }
  .dayhead.today b { color: var(--mark-ink); background: var(--mark); }
  .dayhead.today span { color: var(--accent); font-weight: 600; }
  .dayhead:hover { background: var(--surface-2); }

  .axis { position: sticky; left: 0; z-index: 4; background: var(--surface); }
  .axis span { position: absolute; right: 10px; transform: translateY(-50%); font-size: 0.78rem; color: var(--muted); }
  .axis span:first-child { transform: translateY(4px); }
  .axis em { position: absolute; right: 4px; transform: translateY(-50%); padding: 2px 7px; border-radius: 999px; background: var(--btn); color: var(--btn-ink); font-size: 0.75rem; font-style: normal; font-weight: 600; }

  .col { position: relative; border-left: 1px solid var(--border); background-image: repeating-linear-gradient(to bottom, var(--border) 0, var(--border) 1px, transparent 1px, transparent var(--hour)); }
  .col.book { cursor: cell; }
  .todaycol { background-color: color-mix(in srgb, var(--accent-soft) 45%, transparent); }
  .closed { position: absolute; left: 0; right: 0; pointer-events: none; background: repeating-linear-gradient(135deg, transparent 0 6px, color-mix(in srgb, var(--text) 5%, transparent) 6px 7px), color-mix(in srgb, var(--bg) 75%, transparent); }
  .off { position: absolute; top: 14px; left: 0; right: 0; text-align: center; font-size: 0.8125rem; color: var(--muted); pointer-events: none; }
  .nowline { position: absolute; left: 0; right: 0; z-index: 3; height: 2px; background: var(--btn); pointer-events: none; }
  .ghost-slot { position: absolute; left: 4px; right: 4px; display: flex; padding: 5px 9px; border-radius: 10px; font-size: 0.8rem; font-weight: 600; color: var(--accent); background: var(--accent-soft); box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--accent) 40%, transparent); pointer-events: none; }

  /* la cita se tiñe con el color de quien atiende; el estado cambia la intensidad, no el color */
  .appt, .block { position: absolute; left: 4px; right: 4px; z-index: 1; overflow: hidden; display: flex; flex-direction: column; gap: 1px; padding: 6px 10px; font: inherit; line-height: 1.3; text-align: left; color: var(--text); border: 0; border-radius: 10px; cursor: pointer; }
  .appt { --who: var(--accent); --fondo: color-mix(in srgb, var(--who) 22%, var(--surface)); background: var(--fondo); box-shadow: 0 0 0 1.5px var(--surface); transition: box-shadow var(--dur-ui) var(--ease), filter var(--dur-ui) var(--ease); }
  .appt:hover { z-index: 4; box-shadow: 0 0 0 1.5px var(--surface), 0 8px 20px -6px rgb(0 32 29 / 0.4); }
  .appt .t { font-size: 0.75rem; font-weight: 600; color: color-mix(in srgb, var(--who) 82%, var(--text)); }
  .appt .n { font-size: 0.875rem; font-weight: 600; letter-spacing: -0.01em; }
  .appt .n, .appt .m { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .appt .m { font-size: 0.8rem; color: color-mix(in srgb, var(--text) 72%, var(--fondo)); }
  .appt em { position: absolute; top: 5px; right: 5px; padding: 1px 7px; border-radius: 999px; background: var(--surface); font-size: 0.72rem; font-style: normal; font-weight: 600; white-space: nowrap; }
  /* citas de media hora: hora y nombre en una línea, servicio en la otra */
  .appt.short, .appt.tight { display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: 6px; align-content: start; align-items: baseline; padding: 4px 9px; }
  .appt.short .m, .appt.tight .m { grid-column: 1 / -1; }
  .appt.short:has(em) .n { padding-right: 76px; }
  .appt.tight { padding: 4px 7px; }
  .appt.tight .n { font-size: 0.8rem; }
  .appt.tight em { display: none; }
  .appt.completed, .appt.no_show { --fondo: var(--surface-2); box-shadow: 0 0 0 1.5px var(--surface); }
  .appt.completed .n, .appt.no_show .n, .appt.completed .t, .appt.no_show .t { color: var(--muted); font-weight: 500; }
  .appt.no_show .n { text-decoration: line-through; }
  .appt.pending_payment { background: repeating-linear-gradient(135deg, var(--fondo) 0 8px, var(--surface) 8px 12px); }
  .appt.action em { background: var(--warn-soft); color: var(--warn); }
  .appt.arrived em { background: var(--success-soft); color: var(--success); }
  .appt.cancelled { --fondo: var(--surface); box-shadow: inset 0 0 0 1px var(--border); }
  .appt.cancelled .n { text-decoration: line-through; color: var(--muted); font-weight: 500; }
  /* la siguiente cita va en sólido: se encuentra de un vistazo */
  .appt.next { --fondo: var(--who); color: var(--on-who); }
  .appt.next .t, .appt.next .m { color: var(--on-who); }
  .appt.next em { color: var(--text); background: var(--surface); }
  .appt:focus-visible, .block:focus-visible { outline: 2px solid var(--text); outline-offset: 1px; z-index: 4; }
  .block { flex-direction: row; flex-wrap: wrap; gap: 6px; color: var(--muted); font-size: 0.8125rem; background: repeating-linear-gradient(135deg, var(--surface-2) 0 6px, var(--border) 6px 7px); }
  .block b { font-weight: 600; color: var(--text); }

  /* mes */
  .month { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); }
  .mh { padding: 10px 8px; text-align: center; font-size: 0.8125rem; font-weight: 500; color: var(--muted); border-bottom: 1px solid var(--border); }
  .cell { display: flex; flex-direction: column; align-items: stretch; gap: 3px; min-height: 118px; padding: 8px; font: inherit; text-align: left; color: var(--text); background: transparent; border: 0; border-right: 1px solid var(--border); border-bottom: 1px solid var(--border); cursor: pointer; overflow: hidden; transition: background-color var(--dur-ui) var(--ease); }
  .cell:nth-child(7n + 7) { border-right: 0; }
  .cell:nth-last-child(-n + 7) { border-bottom: 0; }
  .cell:hover { background: var(--surface-2); }
  .cell:focus-visible { outline-offset: -3px; }
  .cell.out { color: var(--muted); background: color-mix(in srgb, var(--bg) 60%, var(--surface)); }
  .num { align-self: flex-start; display: grid; place-items: center; min-width: 28px; height: 28px; padding: 0 6px; font-size: 0.9rem; font-weight: 600; border-radius: 999px; }
  .cell.today .num { background: var(--mark); color: var(--mark-ink); }
  .mini { display: flex; align-items: center; gap: 6px; min-width: 0; font-size: 0.78rem; line-height: 1.4; }
  .mini b { flex: none; font-weight: 600; }
  .mini span { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .mini.cancelled { opacity: 0.6; text-decoration: line-through; }
  .mini.action span { font-weight: 600; color: var(--warn); }
  .more { font-size: 0.78rem; font-weight: 600; color: var(--muted); }

  @media (max-width: 699px) {
    .bar { padding: 10px 10px 8px; }
    .nav, .opts { width: 100%; }
    .opts { flex-wrap: wrap; }
    .canc { display: none; }
    .when-lbl { flex: 1; justify-content: flex-end; font-size: 1rem; }
    .opts :global(.seg) { flex: 1; }
    .opts :global(.seg button) { flex: 1; padding: 0 8px; }
    .people { padding: 0 10px 10px; }
    .daylist { padding: 4px; }
    .wrap { max-height: calc(100dvh - 320px); }
    .cell { min-height: 72px; padding: 5px; align-items: center; }
    .num { align-self: center; }
    .mini b, .mini span { display: none; }
    .mini { display: inline-flex; }
    .more { font-size: 0.7rem; }
  }
</style>
