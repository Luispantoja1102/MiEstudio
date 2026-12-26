<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import Modal from '$lib/Modal.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import Surface from '$lib/ui/Surface.svelte';
  import SearchField from '$lib/ui/SearchField.svelte';
  import Avatar from '$lib/Avatar.svelte';
  import Icon from '$lib/Icon.svelte';
  import { waLink } from '$lib/format.js';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  let clients = $state([]);
  let q = $state('');
  let loading = $state(true);
  let error = $state('');
  let showForm = $state(false);
  let busy = $state(false);
  let form = $state({ name: '', phone: '', email: '', birthday: '', reminders_consent: false, marketing_consent: false, whatsapp_consent: false });
  let timer;

  // directorio por letra, como una libreta de contactos
  const plain = (t) => t.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toUpperCase();
  const groups = $derived.by(() => {
    const m = new Map();
    for (const c of [...clients].sort((x, y) => x.name.localeCompare(y.name, 'es'))) {
      const l = /[A-ZÑ]/.test(plain(c.name)[0] ?? '') ? plain(c.name)[0] : '#';
      m.set(l, [...(m.get(l) ?? []), c]);
    }
    return [...m];
  });

  async function load() {
    try {
      clients = await api('/api/clients?q=' + encodeURIComponent(q.trim()));
      error = '';
    } catch (e) {
      error = e.message;
    }
    loading = false;
  }
  onMount(load);

  // busca al dejar de escribir
  function onSearch() {
    clearTimeout(timer);
    timer = setTimeout(load, 250);
  }

  function openForm() {
    error = '';
    showForm = true;
  }

  async function add(e) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      const { id } = await api('/api/clients', { method: 'POST', body: form });
      goto(`/panel/clientes/${id}`);
    } catch (err) {
      error = err.message;
      busy = false;
    }
  }
</script>

<PageHeader title="Clientes" description={loading ? '' : q.trim() ? `${clients.length} con esa búsqueda` : clients.length >= 100 ? 'Más de 100 clientes' : `${clients.length} ${clients.length === 1 ? 'cliente' : 'clientes'}`}>
  {#snippet actions()}
    <button class="btn" onclick={openForm}><Icon name="user-plus" size={18} />Nuevo cliente</button>
  {/snippet}
</PageHeader>

{#if error && !showForm}
  <div class="notice">
    <InlineNotice tone="danger" message={error}>
      {#snippet actions()}<button class="btn ghost sm" onclick={load}>Reintentar</button>{/snippet}
    </InlineNotice>
  </div>
{/if}

<Surface padding="flush">
  <div class="bar"><SearchField bind:value={q} oninput={onSearch} label="Buscar clientes" placeholder="Buscar por nombre, teléfono o correo" /></div>

  {#if loading}
    <LoadingState />
  {:else if clients.length === 0}
    {#if q.trim()}
      <EmptyState icon="search" title="Sin resultados" description="Revisa cómo está escrito o busca por teléfono." />
    {:else}
      <EmptyState icon="users" title="Todavía no hay clientes" description="Agrega el primero para guardar su contacto y sus consentimientos.">
        {#snippet actions()}<button class="btn" onclick={openForm}>Nuevo cliente</button>{/snippet}
      </EmptyState>
    {/if}
  {:else}
    <div class="dir">
      {#each groups as [letra, lista] (letra)}
        <section aria-label="Clientes con {letra}">
          <h2>{letra}</h2>
          <ul>
            {#each lista as c (c.id)}
              <li>
                <a class="row" href="/panel/clientes/{c.id}"><Avatar name={c.name} /><span><b>{c.name}</b><small>{c.phone || c.email || 'Sin datos de contacto'}</small></span></a>
                {#if waLink(c.phone)}<a class="icon-btn" href={waLink(c.phone)} target="_blank" rel="noopener" aria-label="Escribir por WhatsApp a {c.name}" title="WhatsApp"><Icon name="message" size={18} /></a>{/if}
                <a class="icon-btn" href="/panel/agenda?nueva=1&cliente={c.id}" aria-label="Agendar cita a {c.name}" title="Agendar cita"><Icon name="calendar" size={18} /></a>
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    </div>
    {#if clients.length >= 100}<p class="limit">Mostrando los primeros 100. Usa la búsqueda para acotar.</p>{/if}
  {/if}
</Surface>

<Modal bind:open={showForm} title="Nuevo cliente" side>
  <form onsubmit={add}>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="form-grid">
      <label class="field">Nombre <input bind:value={form.name} required /></label>
      <label class="field">Teléfono <input type="tel" bind:value={form.phone} autocomplete="off" /></label>
      <label class="field">Correo <input type="email" bind:value={form.email} /></label>
      <label class="field">Cumpleaños <input type="date" bind:value={form.birthday} /></label>
    </div>
    <fieldset>
      <legend>Consentimientos</legend>
      <label class="check"><input type="checkbox" bind:checked={form.reminders_consent} disabled={!form.email} /> El cliente aceptó recibir recordatorios de sus citas por correo</label>
      <label class="check"><input type="checkbox" bind:checked={form.whatsapp_consent} disabled={form.phone.replace(/\D/g, '').length < 10} /> El cliente aceptó recibir recordatorios por WhatsApp</label>
      <label class="check"><input type="checkbox" bind:checked={form.marketing_consent} disabled={!form.email} /> El cliente aceptó recibir promociones y felicitación de cumpleaños por correo</label>
    </fieldset>
    <div class="actions">
      <button type="button" class="btn ghost" onclick={() => (showForm = false)}>Cancelar</button>
      <button class="btn" disabled={busy}>{busy ? 'Guardando…' : 'Guardar y abrir ficha'}</button>
    </div>
  </form>
</Modal>

<style>
  .notice { margin-bottom: 16px; }
  .bar { padding: 16px 20px; border-bottom: 1px solid var(--border); }
  .bar :global(.search) { max-width: 420px; }
  .dir { padding: 4px 12px 16px; }
  section { display: grid; grid-template-columns: 56px minmax(0, 1fr); align-items: start; padding: 12px 0; border-bottom: 1px solid var(--border); }
  section:last-child { border-bottom: 0; }
  h2 { position: sticky; top: 76px; margin: 0; padding: 10px 0 0 12px; font-size: 1.5rem; font-weight: 800; line-height: 1.2; color: var(--accent); }
  ul { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); column-gap: 16px; }
  li { display: flex; align-items: center; border-radius: 12px; transition: background-color var(--dur-ui) var(--ease); }
  li:hover { background: var(--surface-2); }
  .row { flex: 1; min-width: 0; display: flex; align-items: center; gap: 12px; min-height: 60px; padding: 6px 8px; color: var(--text); text-decoration: none; border-radius: 12px; }
  .row span:last-child { display: grid; min-width: 0; line-height: 1.35; }
  .row b, .row small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row b { font-size: 0.9375rem; font-weight: 600; }
  .row small { color: var(--muted); font-size: 0.875rem; font-variant-numeric: tabular-nums; }
  @media (max-width: 600px) { .dir { padding: 0 4px 12px; } section { grid-template-columns: 36px minmax(0, 1fr); } h2 { font-size: 1.125rem; padding: 18px 0 0 10px; } }
  .limit { margin: 0; padding: 14px 20px; border-top: 1px solid var(--border); color: var(--muted); font-size: 0.88rem; }
  fieldset { border: 0; margin: 4px 0 0; padding: 12px 0 0; border-top: 1px solid var(--border); display: grid; }
  legend { padding: 0 8px 0 0; font-size: 0.8rem; font-weight: 600; color: var(--muted); }
  .check { align-items: flex-start; padding: 8px 0; }
  .check input { margin-top: 2px; flex: none; }
  .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; margin-top: 20px; }
</style>
