<script>
  import { dialogo, responder } from '$lib/avisos.svelte.js';
  // Diálogo de confirmación único de la app (ver confirmar() en avisos.svelte.js). Va montado una vez en el layout raíz.
  let dlg;
  $effect(() => {
    if (!dlg) return;
    if (dialogo.open && !dlg.open) dlg.showModal();
    if (!dialogo.open && dlg.open) dlg.close();
  });
</script>

<dialog bind:this={dlg} onclose={() => dialogo.open && responder(false)} onclick={(e) => e.target === dlg && responder(false)} aria-labelledby="conf-t">
  <form method="dialog" onsubmit={(e) => (e.preventDefault(), responder(true))}>
    <h2 id="conf-t">{dialogo.title}</h2>
    {#if dialogo.text}<p>{dialogo.text}</p>{/if}
    {#if dialogo.input}<label class="field">{dialogo.input}<input bind:value={dialogo.value} required maxlength="300" /></label>{/if}
    <div class="acts">
      <button type="button" class="btn ghost" onclick={() => responder(false)}>{dialogo.cancel}</button>
      <button class="btn" class:solid-danger={dialogo.danger}>{dialogo.action}</button>
    </div>
  </form>
</dialog>

<style>
  dialog { width: min(420px, calc(100vw - 32px)); padding: 24px; border: 0; border-radius: 20px; background: var(--surface); color: var(--text); box-shadow: var(--shadow); }
  dialog[open] { animation: aparece 260ms var(--ease); }
  dialog::backdrop { background: rgb(17 17 20 / 0.42); }
  @keyframes aparece { from { opacity: 0; transform: translateY(12px) scale(0.97); } }
  h2 { margin: 0; font-size: 1.1875rem; line-height: 1.3; }
  p { margin: 8px 0 0; color: var(--muted); font-size: 0.9375rem; }
  .field { margin: 16px 0 0; }
  .acts { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 24px; }
  .acts .btn { white-space: normal; }
</style>
