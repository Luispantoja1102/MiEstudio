<script>
  // Barra para guardar un formulario largo: se queda visible abajo mientras haya cambios. Va dentro del <form>, al final.
  // dirty: hay cambios sin guardar; busy: se está guardando.
  let { dirty = true, busy = false, label = 'Guardar cambios', onreset } = $props();
</script>

<div class="save" class:dirty>
  <span role="status">{busy ? 'Guardando…' : dirty ? 'Tienes cambios sin guardar' : 'Todo está guardado'}</span>
  {#if dirty && onreset}<button type="button" class="btn quiet" onclick={onreset}>Descartar</button>{/if}
  <button class="btn" disabled={!dirty || busy}>{label}</button>
</div>

<style>
  .save { display: flex; align-items: center; gap: 8px; margin-top: 16px; padding: 10px 10px 10px 20px; border-radius: 16px; border: 1px solid var(--border); background: var(--surface); font-size: 0.9rem; color: var(--muted); transition: box-shadow 300ms var(--ease); }
  .save span { flex: 1; min-width: 0; }
  .dirty { position: sticky; bottom: 16px; z-index: 5; color: var(--text); font-weight: 500; box-shadow: var(--shadow); }
  @media (max-width: 899px) { .dirty { bottom: calc(84px + env(safe-area-inset-bottom)); } .save { padding-left: 16px; } }
</style>
