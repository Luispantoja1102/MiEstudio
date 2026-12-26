<script>
  import { avisar, confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import HoursEditor from '$lib/HoursEditor.svelte';
  import WorkPhotos from '$lib/WorkPhotos.svelte';
  import Avatar from '$lib/Avatar.svelte';
  import Modal from '$lib/Modal.svelte';
  import Icon from '$lib/Icon.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import Surface from '$lib/ui/Surface.svelte';
  import StatusBadge from '$lib/ui/StatusBadge.svelte';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import { api } from '$lib/api.js';
  import { ROLES, cleanUsername } from '$lib/format.js';
  import { hasPos, planLimit, session } from '$lib/session.svelte.js';

  let team = $state([]);
  let branches = $state([]);
  let hoursFor = $state(null); // id de la persona cuyo horario se edita
  let worksFor = $state(null); // id de la persona cuyas fotos de trabajos se editan
  let loading = $state(true);
  let error = $state('');
  let showForm = $state(false);
  let busy = $state(false);
  let form = $state(blank());
  // el plan fija cuántas personas caben en la agenda (null = sin tope): al llegar al tope no se suman más
  const maxStaff = $derived(planLimit('max_staff'));
  const staffFull = $derived(typeof maxStaff === 'number' && team.filter((m) => m.active && m.bookable).length >= maxStaff);
  const pos = $derived(hasPos());

  function blank() {
    return { name: '', email: '', username: '', password: '', role: 'staff', bookable: true, commission_pct: 0 };
  }

  async function load() {
    team = await api('/api/team');
    branches = (await api('/api/branches')).filter((b) => b.active);
    loading = false;
  }

  onMount(() => {
    if (session.me.role !== 'admin') return goto('/panel');
    load().catch((e) => ((error = e.message), (loading = false)));
  });

  async function add(e) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      await api('/api/team', { method: 'POST', body: { ...form, username: form.username || undefined, bookable: form.bookable && !staffFull, commission_pct: Number(form.commission_pct) } });
      form = blank();
      showForm = false;
      await load();
      avisar('Persona agregada');
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function patch(member, changes) {
    error = '';
    try {
      await api(`/api/team/${member.id}`, { method: 'PATCH', body: changes });
      await load();
      avisar('Cambios guardados');
    } catch (err) {
      error = err.message;
      await load();
    }
  }

  async function resetTwoFactor(m) {
    if (!(await confirmar({ title: `¿Quitar la verificación en dos pasos a ${m.name}?`, text: 'Úsalo si perdió su teléfono. Tendrá que volver a iniciar sesión.', action: 'Quitar' }))) return;
    error = '';
    try {
      await api(`/api/team/${m.id}/2fa/reset`, { method: 'POST' });
      await load();
    } catch (err) {
      error = err.message;
    }
  }
</script>

<PageHeader title="Equipo" description="Personas con acceso a tu negocio y lo que pueden hacer.">
  {#snippet actions()}
    <button class="btn" onclick={() => ((error = ''), (showForm = true))}>Agregar persona</button>
  {/snippet}
</PageHeader>

{#if error && !showForm}
  <div class="notice"><InlineNotice tone="danger" message={error} /></div>
{/if}

<Surface padding="flush">
  {#if loading}
    <LoadingState />
  {:else if team.length === 0}
    <EmptyState title="Todavía no hay personas" description="Agrega a quien atiende o administra tu negocio." />
  {:else}
    <ul class="team">
      {#each team as m (m.id)}
        {@const me = m.id === session.me.id}
        <li class:off={!m.active}>
          <div class="row" class:nopos={!pos}>
            <div class="who">
              <Avatar name={m.name} size="3rem" />
              <div>
                <span class="name">{m.name}{#if me}<StatusBadge label="Tú" tone="accent" />{/if}{#if !m.active}<StatusBadge label="Inactivo" tone="neutral" />{/if}{#if m.two_factor}<StatusBadge label="2 pasos" tone="info" />{/if}</span>
                <span class="mail">{m.email}</span>
              </div>
            </div>

            <div class="field-sm">
              <label for="role-{m.id}">Rol</label>
              <select id="role-{m.id}" value={m.role} disabled={me} onchange={(e) => patch(m, { role: e.currentTarget.value })}>
                {#each Object.entries(ROLES) as [value, label]}<option {value}>{label}</option>{/each}
              </select>
            </div>

            {#if pos}
              <div class="field-sm com">
                <label for="com-{m.id}">Comisión %</label>
                <input id="com-{m.id}" type="number" inputmode="decimal" min="0" max="100" step="0.5" value={m.commission_pct}
                  onchange={(e) => patch(m, { commission_pct: Number(e.currentTarget.value) })} />
              </div>
            {/if}

            <label class="check agenda"><input type="checkbox" role="switch" checked={m.bookable} disabled={!m.bookable && staffFull} onchange={(e) => patch(m, { bookable: e.currentTarget.checked })} />Atiende citas</label>

          </div>
          <div class="acts">
            {#if m.bookable && m.active}
              <button class="btn ghost sm" aria-expanded={hoursFor === m.id} onclick={() => ((worksFor = null), (hoursFor = hoursFor === m.id ? null : m.id))}><Icon name="clock" size={16} />Horario</button>
            {/if}
            {#if m.bookable && m.active && planLimit('catalog') !== false}
              <button class="btn ghost sm" aria-expanded={worksFor === m.id} onclick={() => ((hoursFor = null), (worksFor = worksFor === m.id ? null : m.id))}><Icon name="camera" size={16} />Trabajos</button>
            {/if}
            {#if m.two_factor && !me}<button class="btn quiet sm" onclick={() => resetTwoFactor(m)}>Quitar 2 pasos</button>{/if}
            {#if !me && (m.active || !m.bookable || !staffFull)}<button class="btn quiet sm" onclick={() => patch(m, { active: !m.active })}>{m.active ? 'Desactivar' : 'Reactivar'}</button>{/if}
          </div>
          {#if hoursFor === m.id}<HoursEditor member={m} {branches} />{/if}
          {#if worksFor === m.id}<div class="worksbox"><p class="hint">Fotos de trabajos de {m.name}. Salen en la página pública si la encendiste con «Mostrar al equipo y sus trabajos».</p><WorkPhotos userId={m.id} /></div>{/if}
        </li>
      {/each}
    </ul>
  {/if}
</Surface>

<Modal bind:open={showForm} title="Agregar persona">
  <form onsubmit={add}>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="form-grid">
      <label class="field">Nombre <input bind:value={form.name} required /></label>
      <label class="field">Correo <input type="email" bind:value={form.email} required autocapitalize="none" spellcheck="false" /></label>
      <label class="field">Usuario
        <input value={form.username} oninput={(e) => (form.username = cleanUsername(e.currentTarget.value))} maxlength="30" placeholder="Se genera desde el correo" autocomplete="off" autocapitalize="none" autocorrect="off" spellcheck="false" />
        <span class="hint">Opcional. Con él o con su correo podrá entrar.</span>
      </label>
      <label class="field">
        Contraseña inicial
        <input type="password" bind:value={form.password} minlength="8" maxlength="72" autocomplete="new-password" required />
        <span class="hint">Mínimo 8 caracteres. La persona podrá cambiarla.</span>
      </label>
      <label class="field">
        Rol
        <select bind:value={form.role}>
          {#each Object.entries(ROLES) as [value, label]}<option {value}>{label}</option>{/each}
        </select>
      </label>
      {#if pos}
        <label class="field">
          Comisión (%)
          <input type="number" min="0" max="100" step="0.5" bind:value={form.commission_pct} />
        </label>
      {/if}
    </div>
    <label class="check"><input type="checkbox" checked={form.bookable && !staffFull} disabled={staffFull} onchange={(e) => (form.bookable = e.currentTarget.checked)} />Aparece en la agenda (atiende clientes)</label>
    {#if staffFull}<p class="plan">Tu plan {planLimit('name')} permite {maxStaff} {maxStaff === 1 ? 'persona' : 'personas'} en la agenda. Para sumar más, <a href="/panel/ajustes?s=suscripcion">cambia de plan</a>.</p>{/if}
    <div class="actions">
      <button type="button" class="btn ghost" onclick={() => (showForm = false)}>Cancelar</button>
      <button class="btn" disabled={busy}>{busy ? 'Guardando…' : 'Agregar'}</button>
    </div>
  </form>
</Modal>

<style>
  .worksbox { margin-top: 12px; padding: 12px 0 4px; border-top: 1px solid var(--border); }
  .worksbox .hint { margin: 0 0 10px; color: var(--muted); font-size: 0.88rem; }
  .notice { margin-bottom: 16px; }
  .team { list-style: none; margin: 0; padding: 0; }
  li { container-type: inline-size; padding: 20px 24px; border-bottom: 1px solid var(--border); }
  li:last-child { border-bottom: 0; }
  li.off .who { opacity: 0.6; }
  .row { display: grid; grid-template-columns: minmax(0, 1fr) 180px 110px auto; gap: 12px 20px; align-items: end; }
  .row.nopos { grid-template-columns: minmax(0, 1fr) 180px auto; }
  .who { display: flex; align-items: center; gap: 14px; min-width: 0; align-self: center; }
  .who > div { display: grid; min-width: 0; }
  .name { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; font-size: 1.0625rem; font-weight: 700; letter-spacing: -0.015em; }
  .mail { color: var(--muted); font-size: 0.875rem; overflow-wrap: anywhere; }
  .field-sm { display: grid; gap: 4px; }
  .field-sm label { font-size: 0.8125rem; font-weight: 500; color: var(--muted); }
  .field-sm select, .field-sm input { margin: 0; width: 100%; }
  .agenda { white-space: nowrap; }
  .acts { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0 0 62px; }
  .plan { margin: 8px 0 0; color: var(--muted); font-size: 0.9rem; }
  @container (max-width: 760px) {
    .row, .row.nopos { grid-template-columns: 1fr 1fr; }
    .who, .agenda { grid-column: 1 / -1; }
    .acts { margin-left: 0; }
  }
  @media (max-width: 640px) { li { padding: 20px 16px; } }
  .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; margin-top: 20px; }
</style>
