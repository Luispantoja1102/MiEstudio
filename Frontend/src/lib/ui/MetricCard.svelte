<script>
  import Icon from '$lib/Icon.svelte';
  // Cifra grande + etiqueta chica. Con href es un enlace completo.
  let { label, value, hint = '', icon = '', href = '' } = $props();
</script>

<svelte:element this={href ? 'a' : 'div'} class="metric" class:link={!!href} {href}>
  <span class="top"><span class="label">{label}</span>{#if icon}<Icon name={icon} size={18} />{/if}</span>
  <strong class="value">{value}</strong>
  {#if hint}<span class="hint">{hint}</span>{/if}
</svelte:element>

<style>
  .metric { display: grid; gap: 4px; align-content: space-between; min-width: 0; min-height: 124px; padding: 18px 20px; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); box-shadow: var(--card-shadow); color: var(--text); text-decoration: none; }
  .link { transition: background-color var(--dur-ui) var(--ease); }
  .link:hover { background: var(--surface-2); }
  .top { display: flex; align-items: center; justify-content: space-between; gap: 8px; color: var(--muted); }
  .label { font-size: 0.875rem; font-weight: 500; }
  .value { font-size: 1.875rem; font-weight: 700; line-height: 1.1; letter-spacing: -0.035em; font-variant-numeric: tabular-nums lining-nums; overflow-wrap: anywhere; }
  .hint { font-size: 0.8125rem; color: var(--muted); }
  @media (max-width: 480px) { .metric { min-height: 104px; padding: 14px 16px; } .value { font-size: 1.5rem; } }
</style>
