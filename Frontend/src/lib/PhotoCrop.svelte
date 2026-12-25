<script>
  import Modal from '$lib/Modal.svelte';
  import { cropSquare } from '$lib/photoCrop.js';

  // Encuadra una foto en un cuadrado: arrastra para mover y usa el zoom. Lo que se ve dentro del marco es lo que se guarda,
  // ya reducido (640 px, JPG) para que pese poco.
  let { file = null, ondone, oncancel } = $props();

  const OUT = 640;
  let open = $state(false);
  let bitmap = $state(null);
  let error = $state('');
  let zoom = $state(1);
  let cx = $state(0);
  let cy = $state(0);
  let frame = $state(0); // ancho del marco en pantalla
  let canvas = $state(); // reactivo: el dibujo espera a que el lienzo exista
  let drag = null;

  $effect(() => {
    open = !!file;
    bitmap = null;
    error = '';
    zoom = 1;
    if (!file) return;
    load(file);
  });
  // si cierran el diálogo con Esc o la ×, se cancela
  $effect(() => {
    if (!open && file) oncancel?.();
  });

  async function load(f) {
    try {
      const b = await createImageBitmap(f, { imageOrientation: 'from-image' }).catch(() => createImageBitmap(f));
      if (f !== file) return;
      bitmap = b;
      cx = b.width / 2;
      cy = b.height / 2;
    } catch {
      error = 'No se pudo abrir esa imagen. Prueba con una foto JPG, PNG o WebP.';
    }
  }

  const rect = $derived(bitmap ? cropSquare({ w: bitmap.width, h: bitmap.height, zoom, cx, cy }) : null);

  $effect(() => {
    if (!canvas || !bitmap || !rect || !frame) return;
    const px = Math.round(frame * 2);
    canvas.width = canvas.height = px;
    canvas.getContext('2d').drawImage(bitmap, rect.sx, rect.sy, rect.size, rect.size, 0, 0, px, px);
  });

  function down(e) {
    drag = { x: e.clientX, y: e.clientY };
    e.currentTarget.setPointerCapture(e.pointerId);
  }
  function move(e) {
    if (!drag || !rect || !frame) return;
    const k = rect.size / frame; // píxeles de la imagen por píxel de pantalla
    // el centro se deja donde de verdad quedó el recorte: arrastrar más allá del borde no «acumula»
    const r = cropSquare({ w: bitmap.width, h: bitmap.height, zoom, cx: cx - (e.clientX - drag.x) * k, cy: cy - (e.clientY - drag.y) * k });
    cx = r.sx + r.size / 2;
    cy = r.sy + r.size / 2;
    drag = { x: e.clientX, y: e.clientY };
  }
  const up = () => (drag = null);

  function confirm() {
    if (!bitmap || !rect) return;
    const out = document.createElement('canvas');
    out.width = out.height = OUT;
    out.getContext('2d').drawImage(bitmap, rect.sx, rect.sy, rect.size, rect.size, 0, 0, OUT, OUT);
    out.toBlob(
      (blob) => {
        if (!blob) return (error = 'No se pudo preparar la foto.');
        open = false;
        ondone?.(blob);
      },
      'image/jpeg',
      0.85
    );
  }
</script>

<Modal bind:open title="Encuadra la foto">
  {#if error}
    <p class="error" role="alert">{error}</p>
  {:else if !bitmap}
    <p class="meta">Cargando la imagen…</p>
  {:else}
    <p class="meta">Arrastra para encuadrar y usa el zoom. Lo que ves dentro del marco es lo que se guarda.</p>
    <div class="frame" bind:clientWidth={frame} onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} role="img" aria-label="Vista previa del recorte">
      <canvas bind:this={canvas}></canvas>
    </div>
    <label class="zoom">Zoom <input type="range" min="1" max="4" step="0.01" bind:value={zoom} aria-label="Zoom" /></label>
  {/if}
  <div class="actions">
    <button type="button" class="btn ghost" onclick={() => (open = false)}>Cancelar</button>
    <button type="button" class="btn" disabled={!bitmap} onclick={confirm}>Usar esta foto</button>
  </div>
</Modal>

<style>
  .meta { color: var(--muted); margin: 0 0 12px; font-size: 0.9rem; }
  .frame { width: min(100%, 320px); aspect-ratio: 1; margin: 0 auto 12px; border-radius: var(--radius-sm); overflow: hidden; background: var(--surface-2); touch-action: none; cursor: grab; border: 1px solid var(--border); }
  .frame:active { cursor: grabbing; }
  canvas { width: 100%; height: 100%; display: block; }
  .zoom { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; font-weight: 600; }
  .zoom input { flex: 1; min-height: 44px; accent-color: var(--accent); }
  .actions { display: flex; justify-content: flex-end; gap: 10px; flex-wrap: wrap; }
  .error { color: var(--danger); margin: 0 0 12px; }
</style>
