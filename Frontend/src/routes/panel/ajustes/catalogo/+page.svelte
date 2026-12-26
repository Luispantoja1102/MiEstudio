<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { plural } from '$lib/format.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  // Página pública con catálogo: el negocio la enciende, decide si muestra productos y escribe una presentación corta.
  let form = $state({ enabled: false, show_products: true, show_team: false, intro: '' });
  let info = $state({ path: '', visible_products: 0, team_visible: 0, booking_enabled: false });
  let loading = $state(true);
  let base = $state.raw(null);
  let error = $state('');
  let copied = $state(false);

  onMount(async () => {
    try {
      const r = await api('/api/catalog');
      form = { enabled: r.enabled, show_products: r.show_products, show_team: r.show_team, intro: r.intro };
      base = { ...form };
      info = { path: r.path, visible_products: r.visible_products, team_visible: r.team_visible, booking_enabled: r.booking_enabled };
    } catch (e) {
      error = e.message;
    }
    loading = false;
  });

  async function save() {
    await api('/api/catalog', { method: 'PUT', body: form });
    base = { ...form };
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

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if !loading}
  <Ajuste id="catalogo" title="Página de productos" value={form.enabled ? `Encendida${form.show_products ? `, con ${plural(info.visible_products, 'producto', 'productos')}` : ''}` : 'Apagada'} onsave={save} onreset={() => base && (form = { ...base })}>
    <label class="interruptor"><span><b>Encender la página</b><small>Cualquiera con el enlace puede verla.</small></span><input type="checkbox" role="switch" bind:checked={form.enabled} /></label>
    <label class="interruptor"><span><b>Mostrar productos</b><small>Los que marcaste en <a href="/panel/inventario">Inventario</a>. Hoy: {info.visible_products}.</small></span><input type="checkbox" role="switch" bind:checked={form.show_products} /></label>
    <label class="interruptor"><span><b>Mostrar al equipo</b><small>Quienes subieron fotos de sus trabajos. Hoy: {info.team_visible}.</small></span><input type="checkbox" role="switch" bind:checked={form.show_team} /></label>
    <label class="field">Presentación (opcional)
      <textarea rows="3" maxlength="300" bind:value={form.intro} placeholder="Ej. Barbería en el centro. Cortes, barba y productos para el cuidado diario."></textarea>
    </label>
    {#if base?.enabled}
      <p class="ayuda enlace">{link.replace(/^https?:\/\//, '')}
        <span><button type="button" class="btn ghost sm" onclick={copy}>{copied ? 'Copiado' : 'Copiar'}</button> <a class="btn ghost sm" href={info.path} target="_blank" rel="noopener">Abrir</a></span></p>
    {/if}
  </Ajuste>
{/if}

<style>
  .enlace { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; overflow-wrap: anywhere; }
</style>
