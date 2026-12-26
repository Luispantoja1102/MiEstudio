<script>
  import Icon from '$lib/Icon.svelte';
  // Pantalla o tarjeta sin datos: qué va aquí, por qué está vacío y la acción que lo llena. icon: nombre de Icon.svelte.
  let { title, description = '', icon = 'calendar', actions } = $props();
</script>

<div class="empty-state">
  <span class="ico" aria-hidden="true"><Icon name={icon} size={22} /></span>
  <p class="t">{title}</p>
  {#if description}<p class="d">{description}</p>{/if}
  {#if actions}<div class="acts">{@render actions()}</div>{/if}
</div>

<style>
  .empty-state { display: grid; justify-items: center; gap: 4px; padding: 48px 16px; text-align: center; }
  .ico { display: grid; place-items: center; width: 52px; height: 52px; margin-bottom: 12px; border-radius: 16px; background: var(--accent-soft); color: var(--accent); }
  .t { margin: 0; font-size: 1.0625rem; font-weight: 600; letter-spacing: -0.02em; }
  .d { margin: 0; max-width: 44ch; color: var(--muted); font-size: 0.9rem; }
  .acts { margin-top: 16px; display: flex; flex-wrap: wrap; justify-content: center; gap: 8px; }
</style>
