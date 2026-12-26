<script>
  import Icon from '$lib/Icon.svelte';
  // Diálogo nativo: gestiona foco, Escape y fondo. Cierra con el botón o al hacer clic fuera.
  // locked: mientras algo está en curso (p. ej. cobro en terminal) no se cierra con Esc, clic fuera ni la ×.
  // side: en vez de centrado, entra como panel desde la derecha (fichas y formularios que se consultan junto a la lista).
  // En celular siempre es una hoja que sube desde abajo.
  let { open = $bindable(false), title = '', description = '', locked = false, side = false, wide = false, children } = $props();
  let dlg;

  $effect(() => {
    if (!dlg) return;
    if (open && !dlg.open) dlg.showModal();
    if (!open && dlg.open) dlg.close();
  });
</script>

<dialog
  bind:this={dlg}
  class:side
  class:wide
  oncancel={(e) => locked && e.preventDefault()}
  onclose={() => (open = false)}
  onclick={(e) => e.target === dlg && !locked && (open = false)}
  aria-label={title}
>
  <div class="box">
    <header>
      <div><h2>{title}</h2>{#if description}<p>{description}</p>{/if}</div>
      <button class="icon-btn" onclick={() => (open = false)} disabled={locked} aria-label="Cerrar"><Icon name="x" size={20} /></button>
    </header>
    <div class="cont">{#if open}{@render children()}{/if}</div>
  </div>
</dialog>

<style>
  dialog { width: min(600px, calc(100vw - 32px)); max-height: calc(100dvh - 48px); padding: 0; overflow: hidden; border: 0; border-radius: 20px; background: var(--surface); color: var(--text); box-shadow: var(--shadow); }
  dialog.wide { width: min(880px, calc(100vw - 32px)); }
  dialog::backdrop { background: rgb(17 17 20 / 0.42); }
  dialog[open] { animation: aparece 300ms var(--ease); }
  dialog[open]::backdrop { animation: fondo 300ms var(--ease); }
  @keyframes aparece { from { opacity: 0; transform: translateY(16px) scale(0.98); } }
  @keyframes fondo { from { opacity: 0; } }
  .box { display: flex; flex-direction: column; max-height: inherit; }
  header { flex: none; display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; padding: 20px 16px 12px 24px; }
  h2 { margin: 0; padding-top: 6px; font-size: 1.25rem; letter-spacing: -0.03em; }
  p { margin: 2px 0 0; color: var(--muted); font-size: 0.9rem; }
  .cont { overflow-y: auto; overscroll-behavior: contain; padding: 4px 24px 24px; }

  .side { width: min(480px, 100vw); height: calc(100dvh - 24px); max-height: none; margin: 12px 12px 12px auto; }
  .side .box { height: 100%; }
  .side .cont { flex: 1; }
  .side[open] { animation-name: desliza; }
  @keyframes desliza { from { opacity: 0.4; transform: translateX(48px); } }

  @media (max-width: 640px) {
    dialog, dialog.wide, .side { width: 100%; max-width: 100%; height: auto; max-height: calc(100dvh - 40px); margin: auto 0 0; border-radius: 24px 24px 0 0; }
    dialog[open], .side[open] { animation-name: hoja; }
    @keyframes hoja { from { transform: translateY(60%); } }
    header { padding: 16px 12px 8px 20px; }
    .cont { padding: 4px 20px calc(24px + env(safe-area-inset-bottom)); }
  }
</style>
