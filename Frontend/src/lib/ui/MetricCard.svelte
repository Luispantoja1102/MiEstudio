<script>
  import Icon from '$lib/Icon.svelte';
  // Cifra grande + etiqueta chica. Con href es un enlace completo.
  // tint: '' (blanca) | rose | lila | mint | sand | sky | ink (negra) | wine. En una fila, a lo más una ink o wine: la cifra que manda.
  let { label, value, hint = '', icon = '', href = '', tint = '' } = $props();
</script>

<svelte:element this={href ? 'a' : 'div'} class="metric {tint}" class:link={!!href} {href}>
  <span class="top"><span class="label">{label}</span>{#if icon}<Icon name={icon} size={18} />{/if}</span>
  <strong class="value">{value}</strong>
  {#if hint}<span class="hint">{hint}</span>{/if}
</svelte:element>

<style>
  .metric { display: grid; gap: 4px; align-content: space-between; min-width: 0; min-height: 124px; padding: 18px 20px; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); box-shadow: var(--card-shadow); color: var(--text); text-decoration: none; }
  .rose, .lila, .mint, .sand, .sky { border-color: transparent; box-shadow: none; background: var(--fondo); --muted: color-mix(in srgb, var(--text) 68%, var(--fondo)); }
  .rose { --fondo: var(--tint-rose); } .lila { --fondo: var(--tint-lila); } .mint { --fondo: var(--tint-mint); } .sand { --fondo: var(--tint-sand); } .sky { --fondo: var(--tint-sky); }
  .ink { background: var(--ink, #17171a); border-color: transparent; color: #f4f4f5; --muted: #a8a8b3; }
  .wine { background: var(--accent); border-color: transparent; color: #fff; --muted: rgb(255 255 255 / 0.8); }
  .link { transition: transform var(--dur-ui) var(--ease), box-shadow var(--dur-ui) var(--ease); }
  .link:hover { transform: translateY(-2px); box-shadow: 0 8px 24px -10px rgb(17 17 20 / 0.24); }
  .top { display: flex; align-items: center; justify-content: space-between; gap: 8px; color: var(--muted); }
  .label { font-size: 0.875rem; font-weight: 500; }
  .value { font-size: 1.875rem; font-weight: 600; line-height: 1.1; letter-spacing: -0.04em; font-variant-numeric: tabular-nums lining-nums; overflow-wrap: anywhere; }
  .hint { font-size: 0.8125rem; color: var(--muted); }
  @media (max-width: 480px) { .metric { min-height: 104px; padding: 14px 16px; } .value { font-size: 1.5rem; } }
</style>
