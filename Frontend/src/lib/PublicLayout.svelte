<script>
  import Header from '$lib/Header.svelte';
  import { forceTheme } from '$lib/theme.svelte.js';

  // Marco de las páginas públicas (sin sesión): encabezado y un contenedor angosto. Sin selector de tema; solo el tema que fijó el negocio.
  // brand: muestra la inicial del negocio como monograma (páginas de reserva)
  // businessTheme: tema que fijó el negocio ('auto' deja elegir a quien visita)
  let { title = '', subtitle = '', brand = false, businessTheme = 'auto', wide = false, children } = $props();
  $effect(() => {
    if (businessTheme && businessTheme !== 'auto') return forceTheme(businessTheme);
  });
</script>

<svelte:head><title>{title ? `${title} · Barbella` : 'Barbella'}</title></svelte:head>
<div class="cab sobre-tinta">
  <Header />
  {#if title}
    <div class="id" class:wide>
      {#if brand}<span class="mark" aria-hidden="true">{title.trim().charAt(0).toUpperCase()}</span>{/if}
      <div>
        <h1>{title}</h1>
        {#if subtitle}<p>{subtitle}</p>{/if}
      </div>
    </div>
  {/if}
</div>
<main class="wrap" class:wide>{@render children()}</main>

<style>
  .cab :global(.container) { max-width: 680px; padding: 0 16px; }
  .cab:has(.wide) :global(.container) { max-width: 1000px; }
  .cab { background: var(--ink); color: var(--ink-text); }
  .id, .wrap { width: 100%; max-width: 680px; margin: 0 auto; }
  .id.wide, .wrap.wide { max-width: 1000px; }
  .id { display: flex; align-items: center; gap: 16px; padding: 20px 16px 28px; }
  .id > div { min-width: 0; }
  h1 { margin: 0; font-size: clamp(1.75rem, 5vw, 2.5rem); font-weight: 800; line-height: 1.1; letter-spacing: -0.035em; overflow-wrap: anywhere; }
  .id p { margin: 6px 0 0; max-width: 56ch; line-height: 1.45; color: var(--ink-muted); font-weight: 500; }
  .mark { flex: none; display: grid; place-items: center; width: 64px; height: 64px; border-radius: 16px; background: var(--ink-rev); color: var(--ink-rev-text); font-size: 1.875rem; font-weight: 800; }
  .wrap { padding: 24px 16px 72px; }
</style>
