<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { toCents, toPesos } from '$lib/format.js';

  // Tipo de cambio del día al abrir la caja. Solo aparece si el negocio cobra en dólares (Ajustes → Formas de pago);
  // sale con el de referencia y se puede corregir. `cents` es null si no aplica.
  let { cents = $bindable(null) } = $props();
  let enabled = $state(false);
  let text = $state('');

  onMount(async () => {
    try {
      const u = await api('/api/usd');
      enabled = u.enabled;
      text = u.rate_cents ? toPesos(u.rate_cents) : '';
    } catch {
      enabled = false;
    }
  });

  $effect(() => {
    cents = enabled ? toCents(text || '0') : null;
  });
</script>

{#if enabled}
  <label class="field">Tipo de cambio de hoy (pesos por dólar)
    <input inputmode="decimal" bind:value={text} placeholder="Ej. 18.50" />
  </label>
{/if}
