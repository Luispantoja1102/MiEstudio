<script>
  // Interruptor para activar o apagar algo (en Ajustes). Para marcar una opción dentro de un formulario se usa .check.
  let { checked = $bindable(false), label, description = '', disabled = false, onchange } = $props();
</script>

<label class="sw" class:disabled>
  <span class="t"><b>{label}</b>{#if description}<small>{description}</small>{/if}</span>
  <input type="checkbox" role="switch" bind:checked {disabled} onchange={(e) => onchange?.(e.currentTarget.checked)} />
  <i aria-hidden="true"></i>
</label>

<style>
  .sw { position: relative; display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 44px; padding: 6px 0; cursor: pointer; }
  .t { display: grid; gap: 1px; min-width: 0; }
  b { font-size: 0.9375rem; font-weight: 500; }
  small { color: var(--muted); font-size: 0.8375rem; line-height: 1.4; }
  input { position: absolute; right: 0; width: 44px; height: 26px; margin: 0; opacity: 0; cursor: inherit; }
  i { flex: none; position: relative; width: 44px; height: 26px; border-radius: 999px; background: color-mix(in srgb, var(--text) 24%, var(--surface)); transition: background-color var(--dur-ui) var(--ease); }
  i::after { content: ''; position: absolute; top: 3px; left: 3px; width: 20px; height: 20px; border-radius: 50%; background: #fff; box-shadow: 0 1px 3px rgb(17 17 20 / 0.3); transition: transform 240ms var(--ease); }
  input:checked + i { background: var(--accent); }
  input:checked + i::after { transform: translateX(18px); }
  input:focus-visible + i { outline: 2px solid var(--accent); outline-offset: 3px; }
  .disabled { opacity: 0.5; cursor: not-allowed; }
</style>
