<script>
  import { page } from '$app/state';
  import { session } from '$lib/session.svelte.js';

  // Pestañas de una sección del menú (por ejemplo Cobros: Cobrar · Caja · Historial · Servicios · Inventario).
  // tabs: [{ label, href, roles?, also?, exact? }]; se ocultan las que el rol no puede ver; con una sola no se muestra la barra.
  let { tabs, label = 'Secciones' } = $props();
  const shown = $derived(tabs.filter((t) => !t.roles || t.roles.includes(session.me?.role)));
  const current = (t) => [t.href, ...(t.also ?? [])].some((h) => page.url.pathname === h || (!t.exact && page.url.pathname.startsWith(h + '/')));
</script>

{#if shown.length > 1}
  <nav class="tabs" aria-label={label}>
    {#each shown as t (t.href)}
      <a href={t.href} class:on={current(t)} aria-current={current(t) ? 'page' : undefined}>{t.label}</a>
    {/each}
  </nav>
{/if}

<style>
  .tabs { display: flex; gap: 2px; padding: 3px; max-width: 100%; overflow-x: auto; scrollbar-width: none; background: color-mix(in srgb, var(--text) 6%, var(--bg)); border-radius: 12px; width: fit-content; margin-bottom: 18px; }
  a { display: inline-flex; align-items: center; min-height: 38px; padding: 0 14px; border: 0; border-radius: 9px; background: transparent; color: var(--muted); font: inherit; font-size: 0.9rem; font-weight: 500; text-decoration: none; white-space: nowrap; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), color var(--dur-ui) var(--ease), box-shadow var(--dur-ui) var(--ease); }
  a:hover { color: var(--text); }
  a.on { background: var(--surface); color: var(--text); font-weight: 600; box-shadow: 0 1px 2px rgb(17 17 20 / 0.1), 0 2px 8px -2px rgb(17 17 20 / 0.1); }
  @media (pointer: coarse) { a { min-height: 44px; } }
</style>
