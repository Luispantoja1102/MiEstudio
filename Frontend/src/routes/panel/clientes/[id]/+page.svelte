<script>
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import Icon from '$lib/Icon.svelte';
  import ClientLoyalty from '$lib/loyalty/ClientLoyalty.svelte';
  import { api } from '$lib/api.js';
  import Avatar from '$lib/Avatar.svelte';
  import { formatDate, money, waLink } from '$lib/format.js';
  import { fmtTime } from '$lib/time.js';
  import { avisar, confirmar } from '$lib/avisos.svelte.js';
  import Surface from '$lib/ui/Surface.svelte';
  import FormSection from '$lib/ui/FormSection.svelte';
  import PackageBalance from '$lib/ui/PackageBalance.svelte';
  import StatusBadge from '$lib/ui/StatusBadge.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import { canSeeNotes, hasPos, session } from '$lib/session.svelte.js';

  const id = page.params.id;

  let form = $state(null);
  let title = $state('');
  let notes = $state([]);
  let newNote = $state('');
  let error = $state('');
  let busy = $state(false);
  let packages = $state([]);
  let visits = $state(null);
  let editing = $state(false);
  const tz = session.me.business.timezone || 'America/Tijuana';
  const canBook = ['admin', 'reception', 'staff'].includes(session.me.role);
  const V = { scheduled: ['Agendada', 'info'], pending_payment: ['Espera anticipo', 'warning'], completed: ['Atendida', 'success'], no_show: ['No asistió', 'warning'], cancelled: ['Cancelada', 'neutral'] };
  const day = (iso, o) => new Date(iso).toLocaleDateString('es-MX', { timeZone: tz, ...o });
  const isNext = (v) => ['scheduled', 'pending_payment'].includes(v.status) && new Date(v.starts_at) > new Date();
  const next = $derived(visits?.filter(isNext).at(-1));
  const past = $derived(visits?.filter((v) => !isNext(v)) ?? []);
  const done = $derived(past.filter((v) => v.status === 'completed'));
  // lo que más pide y con quién, según sus visitas atendidas
  const most = (k) => {
    const n = {};
    for (const v of done) n[v[k]] = (n[v[k]] ?? 0) + 1;
    return Object.entries(n).sort((a, b) => b[1] - a[1])[0]?.[0] ?? '';
  };
  // cada cuántos días viene, en promedio
  const every = $derived(done.length > 1 ? Math.round((new Date(done[0].starts_at) - new Date(done.at(-1).starts_at)) / 86400000 / (done.length - 1)) : 0);
  const STATUS = { active: 'Vigente', exhausted: 'Agotado', expired: 'Vencido', void: 'Cancelado' };
  const sells = ['admin', 'cashier', 'reception'].includes(session.me.role) && hasPos();

  const MONTHS = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre'];
  const birthdayLabel = (iso) => {
    const [, m, d] = String(iso).split('-').map(Number);
    return m && d ? `${d} de ${MONTHS[m - 1]}` : '';
  };
  const activePackages = $derived(packages.filter((k) => k.status === 'active'));
  const pastPackages = $derived(packages.filter((k) => k.status !== 'active'));
  const expiry = (k) => (k.expires_at ? `vence ${formatDate(k.expires_at)}` : '');

  async function loadNotes() {
    if (canSeeNotes()) notes = await api(`/api/clients/${id}/notes`);
  }

  onMount(async () => {
    try {
      const c = await api(`/api/clients/${id}`);
      form = { name: c.name, phone: c.phone, email: c.email, birthday: c.birthday ?? '', reminders_consent: !!c.reminders_consent, marketing_consent: !!c.marketing_consent, whatsapp_consent: !!c.whatsapp_consent };
      title = c.name;
      visits = await api(`/api/clients/${id}/visits`);
      await loadNotes();
      if (sells) packages = await api(`/api/clients/${id}/packages`);
    } catch (e) {
      error = e.status === 404 ? 'No encontramos a este cliente.' : e.message;
    }
  });

  async function save(e) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      await api(`/api/clients/${id}`, { method: 'PATCH', body: form });
      title = form.name;
      editing = false;
      avisar('Datos guardados');
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function addNote(e) {
    e.preventDefault();
    error = '';
    try {
      await api(`/api/clients/${id}/notes`, { method: 'POST', body: { body: newNote } });
      newNote = '';
      avisar('Nota agregada');
      await loadNotes();
    } catch (err) {
      error = err.message;
    }
  }

  async function erase() {
    if (!(await confirmar({ title: '¿Borrar los datos personales?', text: 'Se quitan nombre, teléfono, correo y notas. No se puede deshacer; las ventas se conservan sin sus datos.', action: 'Borrar datos', danger: true }))) return;
    error = '';
    busy = true;
    try {
      await api(`/api/clients/${id}/erase`, { method: 'POST' });
      goto('/panel/clientes');
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }
</script>

<a class="back" href="/panel/clientes"><Icon name="chevron-right" size={16} />Clientes</a>

{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if !form && !error}<LoadingState label="Cargando ficha…" />{/if}

{#if form}
  <header class="ident sobre-tinta">
    <Avatar name={title} size="4.5rem" />
    <div class="quien">
      <h1>{title}</h1>
      <p>
        {#if form.phone}<span>{form.phone}</span>{/if}
        {#if form.email}<span>{form.email}</span>{/if}
        {#if form.birthday && birthdayLabel(form.birthday)}<span>Cumple el {birthdayLabel(form.birthday)}</span>{/if}
        {#if !form.phone && !form.email && !form.birthday}<span>Sin datos de contacto</span>{/if}
      </p>
    </div>
    <div class="do">
      {#if waLink(form.phone)}<a class="btn dim" href={waLink(form.phone)} target="_blank" rel="noopener"><Icon name="message" size={18} />WhatsApp</a>{/if}
      {#if canBook}<a class="btn" href="/panel/agenda?nueva=1&cliente={id}"><Icon name="calendar" size={18} />Agendar cita</a>{/if}
    </div>
    {#if visits}
      <dl>
        <div><dt>Visitas</dt><dd>{done.length}</dd></div>
        <div><dt>Última visita</dt><dd>{done[0] ? day(done[0].starts_at, { day: 'numeric', month: 'short' }) : 'Ninguna'}</dd></div>
        <div><dt>Viene cada</dt><dd>{every ? `${every} días` : 'Sin dato'}</dd></div>
        <div><dt>Suele pedir</dt><dd>{most('service_name') || 'Sin dato'}</dd></div>
      </dl>
    {/if}
  </header>

  <div class="cols">
  <div class="stack">
    {#if next}
      <a class="prox" href={`/panel/agenda?cita=${next.id}&date=${new Date(next.starts_at).toLocaleDateString('en-CA', { timeZone: tz })}`}>
        <b>{fmtTime(next.starts_at, tz)}</b><span><strong>Próxima cita: {day(next.starts_at, { weekday: 'long', day: 'numeric', month: 'long' })}</strong>{next.service_name} con {next.staff_name}</span><Icon name="chevron-right" size={18} />
      </a>
    {/if}

    {#if canSeeNotes()}
      <Surface title="Notas de seguimiento" description="Fórmulas, preferencias y alergias que el equipo debe recordar.">
        <form class="note-form" onsubmit={addNote}>
          <label class="field">
            <span class="sr-only">Nueva nota</span>
            <textarea bind:value={newNote} maxlength="4000" placeholder="Fórmula de color, tipo de corte, alergias, preferencias…" required></textarea>
          </label>
          <button class="btn sm">Agregar nota</button>
        </form>
        <div class="notes">
          {#each notes as n (n.id)}
            <article class="note">
              <p>{n.body}</p>
              <span class="meta">{n.author || 'Sin autor'} · {formatDate(n.created_at)}</span>
            </article>
          {:else}
            <p class="none">Aún no hay notas para este cliente.</p>
          {/each}
        </div>
      </Surface>
    {/if}


    <Surface title="Historial de visitas">
      {#if visits === null}<LoadingState compact />
      {:else if past.length}
        <ol class="hist">
          {#each past as v (v.id)}
            <li><time datetime={v.starts_at}><b>{day(v.starts_at, { day: 'numeric', month: 'short' })}</b>{day(v.starts_at, { year: 'numeric' })}</time><span><b>{v.service_name}</b><small>con {v.staff_name}</small></span><span class="fin"><StatusBadge label={V[v.status]?.[0] ?? v.status} tone={V[v.status]?.[1]} /><b>{money(v.price_cents)}</b></span></li>
          {/each}
        </ol>
      {:else}<p class="none">Todavía no tiene visitas registradas.</p>{/if}
    </Surface>
  </div>
  <div class="stack">
    {#if sells}<ClientLoyalty clientId={id} name={form.name} phone={form.phone} />{/if}

    {#if packages.length}
      <Surface title="Paquetes" description="Sesiones prepagadas de este cliente.">
        {#if activePackages.length}
          <div class="pkgs">
            {#each activePackages as k (k.id)}
              <PackageBalance name={k.name} remaining={k.remaining} total={k.sessions_total} expiresLabel={expiry(k)} statusLabel={STATUS[k.status]} />
            {/each}
          </div>
        {/if}
        {#if pastPackages.length}
          <ul class="past">
            {#each pastPackages as k (k.id)}
              <li>
                <span><b>{k.name}</b><small>{k.sessions_used} de {k.sessions_total} usadas{k.expires_at ? ` · vence ${formatDate(k.expires_at)}` : ''}</small></span>
                <StatusBadge label={STATUS[k.status]} />
              </li>
            {/each}
          </ul>
        {/if}
      </Surface>
    {/if}

    <Surface title="Datos y permisos">
      {#snippet actions()}<button class="btn ghost sm" onclick={() => (editing = !editing)}>{editing ? 'Cerrar' : 'Editar'}</button>{/snippet}
      {#if editing}
      <form onsubmit={save}>
        <FormSection title="Datos de contacto" description="Con estos datos le llegan sus recordatorios y puedes encontrarlo en el cobro.">
          <div class="form-grid">
            <label class="field">Nombre <input bind:value={form.name} required /></label>
            <label class="field">Teléfono <input type="tel" bind:value={form.phone} /></label>
            <label class="field">Correo <input type="email" bind:value={form.email} /></label>
            <label class="field">Cumpleaños <input type="date" bind:value={form.birthday} /></label>
          </div>
        </FormSection>
        <FormSection title="Consentimientos" description="Solo marca lo que el cliente aceptó. Se activan al registrar su correo o teléfono.">
          <label class="check"><input type="checkbox" bind:checked={form.reminders_consent} disabled={!form.email} /> Aceptó recibir recordatorios de sus citas por correo</label>
          <label class="check"><input type="checkbox" bind:checked={form.whatsapp_consent} disabled={form.phone.replace(/\D/g, '').length < 10} /> Aceptó recibir recordatorios por WhatsApp</label>
          <label class="check"><input type="checkbox" bind:checked={form.marketing_consent} disabled={!form.email} /> Aceptó recibir promociones y felicitación de cumpleaños por correo</label>
          {#snippet actions()}
            <button class="btn" disabled={busy}>{busy ? 'Guardando…' : 'Guardar cambios'}</button>
          {/snippet}
        </FormSection>
      </form>
      {:else}
        <ul class="perm">
          {#each [['Recordatorios por correo', form.reminders_consent], ['Recordatorios por WhatsApp', form.whatsapp_consent], ['Promociones y cumpleaños', form.marketing_consent]] as [t, on]}
            <li class:on><Icon name={on ? 'check' : 'x'} size={16} />{t}<span>{on ? 'Aceptó' : 'No aceptó'}</span></li>
          {/each}
        </ul>
      {/if}
    </Surface>

    {#if session.me.role === 'admin'}
      <section class="privacy">
        <div>
          <h2>Privacidad de este cliente</h2>
          <p>Entrega una copia de sus datos si te la pide, o bórralos cuando lo solicite. Las ventas se conservan sin sus datos personales.</p>
        </div>
        <div class="form-actions">
          <a class="btn ghost sm" href={`/api/clients/${id}/export`} download>Descargar sus datos</a>
          <button class="btn danger sm" disabled={busy} onclick={erase}>Borrar sus datos personales</button>
        </div>
      </section>
    {/if}
  </div>
  </div>
{/if}

<style>
  /* quién es y cómo contactarlo, en el bloque de color; debajo sus hábitos, siempre en el mismo orden */
  .ident { display: flex; flex-wrap: wrap; align-items: center; gap: 16px 20px; margin-bottom: 16px; padding: 24px; border-radius: var(--radius); background: var(--ink); color: var(--ink-text); }
  .ident :global(.avatar) { background: var(--ink-rev); color: var(--ink-rev-text); box-shadow: none; }
  .quien { flex: 1 1 260px; min-width: 0; }
  h1 { margin: 0; font-size: 1.875rem; font-weight: 800; letter-spacing: -0.03em; line-height: 1.15; overflow-wrap: anywhere; }
  .quien p { display: flex; flex-wrap: wrap; gap: 2px 18px; margin: 4px 0 0; color: var(--ink-muted); font-weight: 500; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
  .do { display: flex; flex-wrap: wrap; gap: 8px; }
  .btn.dim { background: transparent; border-color: var(--ink-text); color: var(--ink-text); }
  dl { flex-basis: 100%; display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: 12px 24px; margin: 4px 0 0; padding-top: 18px; border-top: 1px solid color-mix(in srgb, var(--ink-text) 35%, transparent); }
  dt { font-size: 0.875rem; color: var(--ink-muted); }
  dd { margin: 0; font-size: 1.25rem; font-weight: 700; letter-spacing: -0.02em; line-height: 1.25; }
  .cols { display: grid; gap: 16px; align-items: start; grid-template-columns: minmax(0, 1fr); }
  @media (min-width: 1100px) { .cols { grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr); } }
  .stack { display: grid; gap: 16px; min-width: 0; }
  .prox { display: flex; align-items: center; gap: 16px; padding: 14px 20px; border: 1px solid var(--border); border-radius: var(--radius); background: var(--surface); color: var(--text); text-decoration: none; }
  .prox:hover { background: var(--surface-2); }
  .prox > b { font-size: 1.75rem; font-weight: 800; letter-spacing: -0.04em; font-variant-numeric: tabular-nums; }
  .prox span { flex: 1; display: grid; line-height: 1.4; color: var(--muted); }
  .prox strong { color: var(--text); }
  .hist { list-style: none; margin: 0; padding: 0; }
  .hist li { display: flex; align-items: center; gap: 16px; padding: 12px 0; border-top: 1px solid var(--border); }
  .hist li:first-child { border-top: 0; padding-top: 0; }
  .hist time { flex: none; width: 64px; display: grid; line-height: 1.3; font-size: 0.8125rem; color: var(--muted); }
  .hist time b { font-size: 0.9375rem; color: var(--text); }
  .hist span:not(.fin) { flex: 1; min-width: 0; display: grid; line-height: 1.35; }
  .hist span b { font-weight: 600; font-size: 0.9375rem; }
  .hist small { color: var(--muted); font-size: 0.875rem; }
  .fin { display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 4px 12px; font-variant-numeric: tabular-nums; }
  .perm { list-style: none; margin: 0; padding: 0; }
  .perm li { display: flex; align-items: center; gap: 10px; min-height: 40px; color: var(--muted); }
  .perm li.on { color: var(--text); }
  .perm li.on :global(svg) { color: var(--success); }
  .perm span { margin-left: auto; font-size: 0.875rem; }
  .pkgs { display: grid; gap: 12px; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); }
  .past { list-style: none; margin: 16px 0 0; padding: 0; }
  .past li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 0; border-top: 1px solid var(--border); }
  .past small { display: block; color: var(--muted); font-size: 0.85rem; }
  .note-form { display: grid; gap: 8px; justify-items: start; }
  .note-form .field { width: 100%; margin: 0; }
  .notes { margin-top: 20px; }
  .note { padding: 14px 0; border-top: 1px solid var(--border); }
  .note p { margin: 0 0 4px; white-space: pre-wrap; overflow-wrap: anywhere; }
  .none { margin: 0; color: var(--muted); padding-top: 14px; border-top: 1px solid var(--border); }
  .privacy { padding-inline: 4px !important; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; margin-top: 12px; padding: 20px 0 0; border-top: 1px solid var(--border); }
  .privacy h2 { margin: 0; font-size: 0.95rem; }
  .privacy p { margin: 4px 0 0; max-width: 56ch; color: var(--muted); font-size: 0.88rem; }
  .privacy .form-actions { margin: 0; }
  .privacy .danger { color: var(--danger); }
  .privacy a, .privacy button { min-height: 44px; display: inline-flex; align-items: center; }
</style>
