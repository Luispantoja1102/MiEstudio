<script>
  import '@fontsource-variable/figtree/wght.css';
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import Logo from '$lib/Logo.svelte';

  // Acceso: a un lado el marino de la landing con sus fotos enmarcadas, al otro el formulario.
  // title + accent forman el titular. lado: contenido bajo las fotos; sin él, dos columnas de fotos llenan el panel.
  let { title, accent = '', subtitle = '', wide = false, lado, children } = $props();
  const fotos = [['navaja', 'masaje', 'maquillaje'], ['unas', 'corte', 'facial']];
</script>

<div class="auth" class:wide>
  <aside class="brand">
    <Logo />
    {#if lado}
      <div class="fila">{#each ['navaja', 'unas', 'facial'] as f}<img src="/img/galeria/{f}.jpg" alt="" />{/each}</div>
      <div class="lado">{@render lado()}</div>
    {:else}
      <div class="muro">{#each fotos as columna}<div>{#each columna as f}<img src="/img/galeria/{f}.jpg" alt="" width="640" height="854" />{/each}</div>{/each}</div>
    {/if}
  </aside>

  <main>
    <div class="box">
      <header>
        <h1>{title}{#if accent}{" "}{accent}{/if}</h1>
        {#if subtitle}<p class="sub">{subtitle}</p>{/if}
      </header>
      {@render children()}
    </div>
    <p class="legal"><a href="/terminos" onclick={(e) => legalLink(e, 'terminos')}>Términos</a><a href="/privacidad" onclick={(e) => legalLink(e, 'privacidad')}>Aviso de privacidad</a></p>
  </main>
</div>

<style>
  /* Los colores de la landing viven aquí: el panel conserva los suyos (app.css). */
  .auth {
    --campo: #13234b; --tinta: #13234b;
    --bg: #fff; --surface: #fff; --surface-2: #eef2f8; --text: #0f1a36; --muted: #555f78; --border: #d5dce9;
    --accent: #23509c; --accent-hover: #183a75; --accent-soft: #e0f0ff; --control-border: #8490a8;
    color-scheme: light; --danger: #a52f2a; --danger-soft: #fbe9e7; --warn: #785400; --warn-soft: #fbf2da; --success: #276047; --success-soft: #eaf3ed;
    --info: #183a75; --info-soft: #e0f0ff;
    --font-body: 'Figtree Variable', system-ui, sans-serif; --font-heading: var(--font-body);
    --radius-sm: 12px;
    min-height: 100vh; min-height: 100dvh; display: grid; grid-template-rows: auto 1fr;
    background: var(--surface); color: var(--text); font-family: var(--font-body); accent-color: var(--accent); caret-color: var(--accent);
  }
  .auth :global(.btn) { min-height: 48px; font-weight: 700; }
  .auth :global(.btn.lg) { min-height: 54px; }
  .auth :global(.btn:not(.ghost)) { background: var(--tinta); border-color: var(--tinta); color: #fff; }
  .auth :global(.btn:not(.ghost):hover) { background: #24376b; border-color: #24376b; }
  .auth :global(.btn.ghost) { border: 2px solid var(--tinta); }
  .auth :global(input:not([type='checkbox']):not([type='radio'])), .auth :global(select) { min-height: 52px; font-size: 1rem; }
  .auth :global(.field) { font-size: 1rem; font-weight: 600; }
  .auth :global(.field .hint) { font-size: 0.875rem; }

  .auth :global(.error)::first-letter { text-transform: uppercase; }

  /* en celular la marca queda como la barra de la landing */
  .brand { --tinta: #fff; --logo: #fff; background: var(--campo); color: var(--tinta); display: flex; align-items: center; min-height: 64px; padding: 0 16px; border-bottom: 3px solid var(--tinta); }
  .brand :global(.logo) { min-height: 44px; }
  .brand :global(.word) { font-family: var(--font-body); font-weight: 800; font-size: 1.375rem; letter-spacing: -0.03em; color: var(--tinta); }
  .fila, .lado, .muro { display: none; }
  .fila img, .muro img { width: 100%; object-fit: cover; border: 6px solid #fff; border-radius: 22px; }

  main { display: flex; flex-direction: column; align-items: center; justify-content: space-between; gap: 32px; padding: 36px 16px 16px; min-width: 0; }
  .box { width: 100%; max-width: 420px; }
  .wide .box { max-width: 560px; }
  h1 { margin: 0 0 8px; font-size: clamp(2.125rem, 3.6vw, 2.75rem); font-weight: 800; line-height: 1.04; letter-spacing: -0.035em; }
  .sub { margin: 0 0 28px; font-size: 1.0625rem; line-height: 1.5; color: var(--muted); }
  .legal { display: flex; flex-wrap: wrap; justify-content: center; gap: 0 24px; margin: 0; font-size: 0.875rem; }
  .legal a { display: inline-flex; align-items: center; min-height: 44px; color: var(--muted); text-decoration: none; }
  .legal a:hover { color: var(--text); text-decoration: underline; }

  @media (min-width: 900px) {
    .auth { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); grid-template-rows: 1fr; }
    .brand { position: sticky; top: 0; height: 100vh; height: 100dvh; flex-direction: column; align-items: stretch; padding: 32px clamp(32px, 3.4vw, 56px) 0; border: 0; overflow: clip; }
    .brand :global(.logo) { position: relative; z-index: 1; align-self: flex-start; }
    .brand :global(.mark svg) { width: 40px; height: 40px; }
    .brand :global(.word) { font-size: 1.625rem; }
    /* la columna izquierda empieza bajo el logo y la derecha viene desde arriba: las fotos salen por los bordes, como en la galería */
    .muro { position: absolute; inset: 0; display: grid; grid-template-columns: 1fr 1fr; gap: 20px; padding: 0 clamp(32px, 3.4vw, 56px); }
    .muro div { display: grid; gap: 20px; align-content: start; padding-top: 108px; }
    .muro div + div { padding-top: 0; margin-top: -14svh; }
    .muro img { height: auto; }
    .fila { flex: 1; min-height: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin: 32px 0 36px; }
    .fila img { height: 100%; min-height: 0; }
    .lado { display: block; }
    main { padding: 48px 32px 16px; }
    .box { margin: auto 0; }
  }
</style>
