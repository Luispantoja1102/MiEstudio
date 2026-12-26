<script>
  // Opciones excluyentes en píldora (vista Día/Semana/Mes, periodos, categorías). options: [{ value, label, disabled? }]
  let { value = $bindable(''), options, label = 'Opciones', onchange } = $props();
  const pick = (o) => {
    if (o.disabled || o.value === value) return;
    value = o.value;
    onchange?.(o.value);
  };
</script>

<div class="seg" role="group" aria-label={label}>
  {#each options as o (o.value)}
    <button type="button" class:on={o.value === value} aria-pressed={o.value === value} disabled={o.disabled} onclick={() => pick(o)}>{o.label}</button>
  {/each}
</div>

<style>
  .seg { display: inline-flex; gap: 2px; padding: 3px; max-width: 100%; overflow-x: auto; scrollbar-width: none; background: var(--surface-2); border-radius: 12px; }
  button { min-height: 38px; padding: 0 14px; border: 0; border-radius: 9px; background: transparent; color: var(--muted); font: inherit; font-size: 0.9rem; font-weight: 500; text-decoration: none; white-space: nowrap; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), color var(--dur-ui) var(--ease), box-shadow var(--dur-ui) var(--ease); }
  button:hover { color: var(--text); }
  button.on, button.on:hover { background: var(--mark); color: var(--mark-ink); font-weight: 700; }
  @media (pointer: coarse) { button { min-height: 44px; } }
  button:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
