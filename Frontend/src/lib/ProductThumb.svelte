<script>
  // Foto de un producto, o su inicial si todavía no tiene. Las fotos se piden por id: cambian de id al reemplazarse.
  let { name = '', photoId = null, src = null, size = 44, fill = false } = $props();
  const url = $derived(src ?? (photoId ? `/api/media/${photoId}` : null));
</script>

<span class="thumb" class:fill style:--s="{size}px" aria-hidden="true">
  {#if url}<img src={url} alt="" loading="lazy" decoding="async" />{:else}<b>{(name.trim()[0] ?? '?').toUpperCase()}</b>{/if}
</span>

<style>
  .thumb { flex: none; display: inline-grid; place-items: center; width: var(--s); height: var(--s); border-radius: var(--radius-sm); overflow: hidden; background: var(--surface-2); border: 1px solid var(--border); vertical-align: middle; }
  .thumb.fill { display: grid; width: 100%; height: auto; aspect-ratio: 1; border-radius: var(--radius-sm) var(--radius-sm) 0 0; border-width: 0 0 1px; }
  .thumb.fill b { font-size: 2rem; }
  img { width: 100%; height: 100%; object-fit: cover; display: block; }
  b { color: var(--muted); font-size: calc(var(--s) * 0.42); font-weight: 600; }
</style>
