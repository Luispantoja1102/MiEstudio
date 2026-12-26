<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import PhotoCrop from '$lib/PhotoCrop.svelte';

  // Fotos de trabajos de una persona (hasta 5). Sin userId son las de quien inicia sesión; el administrador pasa el de otra persona.
  let { userId = 0 } = $props();

  let works = $state([]);
  let max = $state(5);
  let loading = $state(true);
  let busy = $state(false);
  let error = $state('');
  let file = $state(null); // archivo que se está encuadrando

  const query = () => (userId ? `?user_id=${userId}` : '');
  async function load() {
    try {
      const r = await api('/api/works' + query());
      works = r.works;
      max = r.max;
    } catch (e) {
      error = e.message;
    }
    loading = false;
  }
  onMount(load);

  function pick(e) {
    file = e.currentTarget.files?.[0] ?? null;
    e.currentTarget.value = '';
  }
  async function upload(blob) {
    file = null;
    error = '';
    busy = true;
    try {
      const fd = new FormData();
      fd.append('file', blob, 'trabajo.jpg');
      if (userId) fd.append('user_id', String(userId));
      await api('/api/works', { method: 'POST', body: fd });
      await load();
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
  async function remove(w) {
    if (!(await confirmar({ title: '¿Quitar esta foto?', action: 'Quitar', danger: true }))) return;
    error = '';
    busy = true;
    try {
      await api(`/api/works/${w.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
  const full = $derived(works.length >= max);
</script>

<div class="works">
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if loading}
    <p class="meta">Cargando…</p>
  {:else}
    <ul class="grid">
      {#each works as w (w.id)}
        <li>
          <img src="/api/media/{w.id}" alt="Foto de trabajo" loading="lazy" decoding="async" />
          <button type="button" class="x" disabled={busy} aria-label="Quitar esta foto" onclick={() => remove(w)}>×</button>
        </li>
      {/each}
      {#if !full}
        <li class="add">
          <label class:disabled={busy}>
            <span aria-hidden="true">+</span>
            <small>Agregar foto</small>
            <input type="file" accept="image/jpeg,image/png,image/webp" disabled={busy} onchange={pick} />
          </label>
        </li>
      {/if}
    </ul>
    <p class="meta">{works.length} de {max} fotos{full ? '. Quita una para subir otra.' : '.'}</p>
  {/if}
</div>

<PhotoCrop {file} ondone={upload} oncancel={() => (file = null)} />

<style>
  .grid { list-style: none; margin: 0 0 8px; padding: 0; display: grid; gap: 10px; grid-template-columns: repeat(auto-fill, minmax(7rem, 1fr)); }
  li { position: relative; aspect-ratio: 1; border-radius: var(--radius-sm); overflow: hidden; background: var(--surface-2); border: 1px solid var(--border); }
  img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .x { position: absolute; top: 4px; right: 4px; width: 36px; height: 36px; border-radius: 50%; border: 0; background: rgba(0, 0, 0, 0.6); color: #fff; font-size: 1.25rem; line-height: 1; cursor: pointer; }
  .x:disabled { opacity: 0.5; cursor: not-allowed; }
  .add { border-style: dashed; background: none; }
  .add label { position: absolute; inset: 0; display: grid; place-content: center; justify-items: center; gap: 2px; cursor: pointer; color: var(--muted); }
  .add label.disabled { opacity: 0.5; cursor: not-allowed; }
  .add label:focus-within { outline: 2px solid var(--accent); outline-offset: -2px; }
  .add span { font-size: 1.8rem; line-height: 1; }
  .add input { position: absolute; inset: 0; opacity: 0; cursor: pointer; width: 100%; }
  .meta { margin: 0; color: var(--muted); font-size: 0.88rem; }
  .error { color: var(--danger); margin: 0 0 8px; }
</style>
