<script>
  import Icon from '$lib/Icon.svelte';
  // Aviso en línea. tone: info | success | warning | danger. Los de advertencia y error se anuncian de inmediato (role="alert").
  let { tone = 'info', message = '', live, actions, children } = $props();
  const urgent = $derived(tone === 'danger' || tone === 'warning');
</script>

<div class="notice {tone}" role={urgent ? 'alert' : 'status'} aria-live={live ?? (urgent ? 'assertive' : 'polite')}>
  <span class="ico" aria-hidden="true"><Icon name={tone === 'success' ? 'check' : 'alert'} size={14} /></span>
  <div class="msg">{#if children}{@render children()}{:else}{message}{/if}</div>
  {#if actions}<div class="acts">{@render actions()}</div>{/if}
</div>

<style>
  .notice { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; padding: 12px 14px; margin: 0 0 16px; border-radius: 12px; font-size: 0.9rem; font-weight: 500; line-height: 1.45; background: var(--info-soft); color: var(--info); }
  .success { background: var(--success-soft); color: var(--success); }
  .warning { background: var(--warn-soft); color: var(--warn); }
  .danger { background: var(--danger-soft); color: var(--danger); }
  .ico { flex: none; display: grid; place-items: center; width: 22px; height: 22px; border-radius: 50%; background: currentColor; }
  .ico :global(svg) { stroke: var(--surface); stroke-width: 3; }
  .msg { flex: 1; min-width: min(220px, 60%); overflow-wrap: anywhere; }
  .msg :global(a) { color: inherit; font-weight: 600; }
  .acts { display: flex; gap: 8px; }
</style>
