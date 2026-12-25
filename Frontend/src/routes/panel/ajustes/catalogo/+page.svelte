<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import Surface from '$lib/ui/Surface.svelte';

  // Página pública con catálogo: el negocio la enciende, decide si muestra productos y escribe una presentación corta.
  let form = $state({ enabled: false, show_products: true, show_team: false, intro: '' });
  let info = $state({ path: '', visible_products: 0, team_visible: 0, booking_enabled: false });
  let loading = $state(true);
  let busy = $state(false);
  let error = $state('');
  let saved = $state(false);
  let copied = $state(false);

  onMount(async () => {
    try {
      const r = await api('/api/catalog');
      form = { enabled: r.enabled, show_products: r.show_products, show_team: r.show_team, intro: r.intro };
      info = { path: r.path, visible_products: r.visible_products, team_visible: r.team_visible, booking_enabled: r.booking_enabled };
    } catch (e) {
      error = e.message;
    }
    loading = false;
  });

  async function save(e) {
    e.preventDefault();
    error = '';
    saved = false;
    busy = true;
    try {
      await api('/api/catalog', { method: 'PUT', body: form });
      saved = true;
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  const link = $derived(info.path ? location.origin + info.path : '');
  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      error = 'No se pudo copiar; selecciona el enlace y cópialo.';
    }
  }
</script>

<PageHeader title="Página pública" description="Una página con tus productos y precios, y un botón para agendar." />

{#if loading}
  <LoadingState />
{:else}
  <div class="stack">
    <Surface>
      <form onsubmit={save}>
        <label class="switch">
          <input type="checkbox" bind:checked={form.enabled} />
          <span><b>{form.enabled ? 'Encendida' : 'Apagada'}</b><small>{form.enabled ? 'Cualquiera con el enlace puede verla.' : 'Mientras esté apagada, el enlace responde «no disponible».'}</small></span>
        </label>

        <label class="switch">
          <input type="checkbox" bind:checked={form.show_products} />
          <span><b>Mostrar productos</b><small>Solo salen los que marques «Mostrar en el catálogo público» en Inventario. Se ve el precio, la foto y si hay o está agotado; nunca el costo ni las existencias.</small></span>
        </label>
        <p class="meta">Ahora hay <b>{info.visible_products}</b> {info.visible_products === 1 ? 'producto visible' : 'productos visibles'}. <a href="/panel/inventario">Elegir en Inventario</a></p>

        <label class="switch">
          <input type="checkbox" bind:checked={form.show_team} />
          <span><b>Mostrar al equipo y sus trabajos</b><small>Cada persona sube hasta 5 fotos de su trabajo en Ajustes → Mis trabajos (o el administrador, desde Equipo). Solo salen quienes ya tienen fotos, con un botón para agendar con ellos.</small></span>
        </label>
        <p class="meta">Ahora hay <b>{info.team_visible}</b> {info.team_visible === 1 ? 'persona con fotos' : 'personas con fotos'}. <a href="/panel/equipo">Ir a Equipo</a></p>

        <label class="field">Presentación (opcional)
          <textarea rows="3" maxlength="300" bind:value={form.intro} placeholder="Ej. Barbería en el centro. Cortes, barba y productos para el cuidado diario."></textarea>
          <span class="hint">{form.intro.length}/300</span>
        </label>

        {#if !info.booking_enabled}
          <InlineNotice tone="info">Tu reserva en línea está apagada, así que la página saldrá sin el botón «Agendar cita». <a href="/panel/ajustes?s=reserva">Encenderla</a></InlineNotice>
        {/if}
        {#if error}<InlineNotice tone="danger" message={error} />{/if}
        {#if saved}<InlineNotice tone="success" message="Guardado." />{/if}
        <div class="form-actions"><button class="btn" disabled={busy}>{busy ? 'Guardando…' : 'Guardar'}</button></div>
      </form>
    </Surface>

    <Surface title="Tu enlace" description="Compártelo por WhatsApp, Instagram o donde te escriban tus clientes.">
      <div class="linkrow">
        <code>{link}</code>
        <button type="button" class="btn ghost sm" onclick={copy}>{copied ? 'Copiado' : 'Copiar enlace'}</button>
        <a class="btn ghost sm" href={info.path} target="_blank" rel="noopener">Abrir</a>
      </div>
      {#if !form.enabled}<p class="meta">Guarda con la página encendida para que el enlace funcione.</p>{/if}
    </Surface>
  </div>
{/if}

<style>
  .stack { display: grid; gap: 16px; max-width: 680px; }
  form { display: grid; gap: 1rem; }
  .switch { display: flex; align-items: flex-start; gap: 12px; cursor: pointer; min-height: 44px; }
  .switch input { margin-top: 4px; width: 20px; height: 20px; accent-color: var(--accent); flex: none; }
  .switch span { display: grid; gap: 2px; }
  .switch small, .meta, .hint { color: var(--muted); }
  .meta { margin: 0; font-size: 0.9rem; }
  .hint { font-size: 0.85rem; text-align: right; }
  textarea { width: 100%; resize: vertical; }
  .linkrow { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 10px; }
  .linkrow code { flex: 1 1 220px; padding: 10px 12px; background: var(--surface-2); border-radius: 6px; font-size: 0.85em; overflow-wrap: anywhere; }
  .linkrow :global(.btn) { min-height: 44px; display: inline-flex; align-items: center; }
</style>
