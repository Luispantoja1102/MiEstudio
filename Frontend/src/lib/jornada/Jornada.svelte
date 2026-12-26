<script>
  // Landing de Barbella: portada «Todo en orden» y, debajo, la página de producto. Cada sección vive en lib/sitio.
  import '@fontsource-variable/figtree/wght.css';
  import '@fontsource/style-script/400.css';
  import Barra from '$lib/sitio/Barra.svelte';
  import Tour from '$lib/sitio/Tour.svelte';
  import Orden from '$lib/sitio/Orden.svelte';
  import Galeria from '$lib/sitio/Galeria.svelte';
  import Giros from '$lib/sitio/Giros.svelte';
  import Pasos from '$lib/sitio/Pasos.svelte';
  import Incluye from '$lib/sitio/Incluye.svelte';
  import Precios from '$lib/sitio/Precios.svelte';
  import Preguntas from '$lib/sitio/Preguntas.svelte';
  import Final from '$lib/sitio/Final.svelte';
  import Pie from '$lib/sitio/Pie.svelte';
</script>

<div class="jornada despues">
  <a class="saltar" href="#contenido">Saltar al contenido</a>
  <Barra />
  <main id="contenido">
    <Orden />
    <Galeria />
    <Tour />
    <Giros />
    <Pasos />
    <Incluye />
    <Precios />
    <Preguntas />
    <Final />
  </main>
  <Pie />
</div>

<style>
  .jornada { --ease: cubic-bezier(0.32, 0.72, 0, 1); font-size: 1rem; line-height: 1.6; letter-spacing: normal; -webkit-font-smoothing: antialiased; }
  .jornada :global(*) { box-sizing: border-box; }

  .saltar { position: absolute; left: 12px; top: -60px; z-index: 50; padding: 10px 16px; border-radius: 8px; background: #fff; color: #13234b; font-weight: 600; }
  .saltar:focus { top: 12px; }

  .jornada :global(.word) { font-family: 'Figtree Variable', system-ui, sans-serif; font-weight: 800; letter-spacing: -0.03em; }

  /* Azul marino («campo») con blanco encima y celeste para lo activo y la acción. Cada sección se para sobre uno de tres fondos:
     el campo (por omisión), .sobre-blanco y .sobre-celeste. El rótulo (Style Script) solo aparece al inicio y al cierre. */
  .despues {
    --campo: #13234b;
    --tinta: #ffffff;            /* texto y líneas */
    --tinta-suave: #cdd7ec;
    --ink-rgb: 255 255 255;
    --letra: #ffffff;
    --activo: #a9d6ff;           /* lo activo, en celeste */
    --activo-tx: #0f1a36;
    --carta: #ffffff;
    --linea: rgb(255 255 255 / 0.28);
    --accion: #a9d6ff;           /* acción principal */
    --accion-osc: #cae6ff;
    --btn-tx: #0f1a36;
    --reves: var(--campo);       /* texto sobre un relleno de --tinta */
    --display: 'Figtree Variable', system-ui, sans-serif;
    --texto: 'Figtree Variable', system-ui, sans-serif;
    --logo: var(--tinta);

    font-family: var(--texto);
    background: var(--campo);
    color: var(--tinta);
    color-scheme: light;
    overflow-x: clip;            /* clip no rompe sticky ni view() */
  }
  .despues :global(.sobre-blanco) { --tinta: #0f1a36; --tinta-suave: #555f78; --ink-rgb: 15 26 54; --activo: #13234b; --activo-tx: #fff; --linea: #d5dce9; --accion: #13234b; --accion-osc: #24376b; --btn-tx: #fff; --reves: #fff; background: var(--carta); color: var(--tinta); }
  .despues :global(.sobre-celeste) { --tinta: #0f1a36; --tinta-suave: #33466b; --ink-rgb: 15 26 54; --linea: rgb(15 26 54 / 0.25); --activo: #0f1a36; --activo-tx: #fff; --accion: #13234b; --accion-osc: #24376b; --btn-tx: #fff; --reves: #a9d6ff; --logo: #13234b; background: #a9d6ff; color: var(--tinta); }
  /* oscuro: el campo se apaga y las secciones blancas pasan a marino casi negro; el celeste se queda */
  :global(:root[data-theme='dark']) .despues { --campo: #0f1c3d; --carta: #0a1122; color-scheme: dark; }
  :global(:root[data-theme='dark']) .despues :global(.sobre-blanco) { --tinta: #e8eef9; --tinta-suave: #a3b1cc; --ink-rgb: 232 238 249; --activo: #a9d6ff; --activo-tx: #0f1a36; --linea: #283859; --accion: #a9d6ff; --accion-osc: #cae6ff; --btn-tx: #0f1a36; --reves: #0a1122; }
  .despues :global(:is(h2, h3):not(.letra)) { font-family: var(--display); }
  .despues :global(.envoltura) { max-width: 1200px; margin: 0 auto; padding: 0 clamp(16px, 4vw, 40px); }
  .despues :global(.sr) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
  .despues :global(.titulo) { margin: 0; font-family: var(--display); font-weight: 800; font-size: clamp(2.125rem, 4.4vw, 3.75rem); line-height: 1.04; letter-spacing: -0.035em; text-wrap: balance; }
  .despues :global(.entrada) { margin: 16px 0 0; max-width: 58ch; font-size: 1.125rem; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  .despues :global(.ejemplo) { margin: 0; font-size: 0.75rem; font-weight: 500; color: var(--tinta-suave); }
  .despues :global(.por-ver) { opacity: 0; transform: translateY(28px); transition: opacity 800ms var(--ease) var(--retraso, 0ms), transform 800ms var(--ease) var(--retraso, 0ms); }
  .despues :global(.por-ver.visto) { opacity: 1; transform: none; }
  .despues :global(.letra) { margin: 0; font: 400 clamp(6.5rem, 16vw, 16rem) / 0.82 'Style Script', cursive; color: var(--letra); }
  .despues :global(.letra span) { display: block; white-space: nowrap; }
  .despues :global(.btn) { border-radius: 12px; }

  /* Botones de toda la landing */
  .jornada :global(.btn) {
    display: inline-flex; align-items: center; justify-content: center; min-height: 52px; padding: 0 26px; border-radius: 10px; border: 0;
    background: var(--accion); color: var(--btn-tx); font-weight: 700; font-size: 1rem; text-decoration: none;
    transition: background-color 200ms var(--ease), transform 200ms var(--ease);
  }
  .jornada :global(.btn:hover) { background: var(--accion-osc); }
  .jornada :global(.btn:active) { transform: translateY(1px); }
  .jornada :global(.btn-linea) { background: transparent; color: var(--tinta); box-shadow: inset 0 0 0 2px var(--tinta); }
  .jornada :global(.btn-linea:hover) { background: var(--tinta); color: var(--reves); }
  .jornada :global(.link) { color: inherit; font-weight: 600; text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 5px; }
  .jornada :global(a:focus-visible), .jornada :global(button:focus-visible) { outline: 3px solid currentColor; outline-offset: 3px; }
</style>
