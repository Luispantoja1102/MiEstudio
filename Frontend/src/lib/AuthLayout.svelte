<script>
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import Logo from '$lib/Logo.svelte';

  // title + accent forman el titular: accent va en la misma línea, con color de acento
  let { title, accent = '', subtitle = '', wide = false, children } = $props();
</script>

<div class="auth" class:wide>
  <aside class="brand">
    <Logo />
    <p class="letra" aria-hidden="true"><span>Todo</span> <span>en orden</span></p>
    <p class="kinds">Agenda, reservas y caja para barberías, estéticas, uñas, pestañas y spas.</p>
  </aside>

  <main>
    <div class="box">
      <header>
        <h1>{title}{#if accent}{" "}<em>{accent}</em>{/if}</h1>
        {#if subtitle}<p class="sub">{subtitle}</p>{/if}
      </header>
      {@render children()}
    </div>
    <p class="legal"><a href="/terminos" onclick={(e) => legalLink(e, 'terminos')}>Términos</a><span aria-hidden="true">·</span><a href="/privacidad" onclick={(e) => legalLink(e, 'privacidad')}>Aviso de privacidad</a></p>
  </main>
</div>

<style>
  .auth { min-height: 100vh; min-height: 100dvh; display: grid; grid-template-columns: 1fr; grid-template-rows: auto 1fr; background: var(--surface); }
  /* la marca es el color a plena fuerza; en celular queda como franja con el logo */
  .brand { --logo: var(--ink-text); display: flex; flex-direction: column; align-items: flex-start; padding: 16px 20px; background: var(--ink); color: var(--ink-text); }
  .brand :global(.logo) { color: var(--ink-text); }
  .letra, .kinds { display: none; }

  main { display: flex; flex-direction: column; align-items: center; gap: 24px; padding: 32px 20px; min-width: 0; }
  .box { width: 100%; max-width: 400px; }
  .wide .box { max-width: 600px; }
  h1 { font-size: 1.875rem; font-weight: 800; line-height: 1.1; letter-spacing: -0.03em; margin: 0 0 0.4rem; }
  h1 em { font-style: normal; }
  .sub { color: var(--muted); margin: 0 0 1.75rem; }
  .legal { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 4px 8px; font-size: 0.875rem; color: var(--muted); margin: 0; }
  .legal a { color: inherit; display: inline-flex; align-items: center; min-height: 44px; }
  .legal a:hover { color: var(--text); }

  @media (min-width: 900px) {
    .auth { grid-template-columns: minmax(24rem, 1.1fr) minmax(0, 1fr); grid-template-rows: 1fr; }
    .wide.auth { grid-template-columns: minmax(22rem, 0.8fr) minmax(0, 1.2fr); }
    .brand { position: sticky; top: 0; height: 100vh; height: 100dvh; justify-content: space-between; padding: 40px 48px; overflow: clip; }
    .letra { display: block; align-self: center; margin: 0; font: italic 400 clamp(5.5rem, 10.4vw, 10rem) / 0.82 var(--font-letra); text-align: center; color: var(--ink-rev); text-shadow: 0 0.03em 0 var(--ink-text); rotate: -5deg; }
    :global(:root[data-theme='dark']) .letra { text-shadow: none; }
    .wide .letra { font-size: clamp(4.5rem, 7.6vw, 7.5rem); }
    .letra span { display: block; white-space: nowrap; }
    .kinds { display: block; margin: 0; max-width: 36ch; font-size: 1.125rem; font-weight: 600; line-height: 1.4; }
    main { justify-content: center; padding: 48px 32px; }
  }
</style>
