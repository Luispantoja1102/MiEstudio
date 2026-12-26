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

  .saltar { position: absolute; left: 12px; top: -60px; z-index: 50; padding: 10px 16px; border-radius: 8px; background: #fff; color: #00312c; font-weight: 600; }
  .saltar:focus { top: 12px; }

  .jornada :global(.word) { font-family: 'Figtree Variable', system-ui, sans-serif; font-weight: 800; letter-spacing: -0.03em; }

  /* Un solo color: turquesa a plena fuerza («campo»), tinta para texto y líneas, blanco como reverso. Cada sección se para sobre uno de
     tres fondos: el campo (por omisión), .sobre-blanco y .sobre-noche. El rótulo (Style Script) solo aparece al inicio y al cierre. */
  .despues {
    --campo: #12bfae;
    --tinta: #00312c;
    --tinta-suave: #00453e;      /* sobre turquesa: 4.8:1 */
    --ink-rgb: 0 49 44;
    --ticket: var(--campo);
    --ticket-rgb: 18 191 174;
    --letra: #ffffff;
    --activo: #ffffff;           /* lo activo se voltea */
    --activo-tx: #00312c;
    --carta: #ffffff;
    --linea: rgb(0 49 44 / 0.28);
    --bermellon: #00312c;        /* acción principal */
    --bermellon-osc: #00524a;
    --btn-tx: #ffffff;
    --display: 'Figtree Variable', system-ui, sans-serif;
    --texto: 'Figtree Variable', system-ui, sans-serif;
    --logo: var(--tinta);

    font-family: var(--texto);
    background: var(--campo);
    color: var(--tinta);
    color-scheme: light;
    overflow-x: clip;            /* clip no rompe sticky ni view() */
  }
  .despues :global(.sobre-blanco) { --tinta-suave: #45645f; --activo: #12bfae; --linea: #cde4df; background: var(--carta); color: var(--tinta); }
  .despues :global(.sobre-noche) { --tinta: #e3f6f3; --tinta-suave: #a5cfc9; --ink-rgb: 227 246 243; --linea: rgb(227 246 243 / 0.2); --activo: #12bfae; --bermellon: #12bfae; --bermellon-osc: #3fd6c6; --btn-tx: #00211e; --logo: #12bfae; background: #001f1c; color: var(--tinta); }
  /* oscuro: el campo se apaga y el turquesa queda como luz en el rótulo, lo activo y la acción */
  :global(:root[data-theme='dark']) .despues { --campo: #00312c; --tinta: #e3f6f3; --tinta-suave: #a5cfc9; --ink-rgb: 227 246 243; --ticket-rgb: 0 49 44; --letra: #12bfae; --activo: #12bfae; --activo-tx: #00211e; --carta: #052925; --linea: rgb(227 246 243 / 0.22); --bermellon: #12bfae; --bermellon-osc: #3fd6c6; --btn-tx: #00211e; color-scheme: dark; }
  :global(:root[data-theme='dark']) .despues :global(.sobre-blanco) { --tinta-suave: #94bdb7; --linea: #15473f; }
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
    background: var(--bermellon); color: var(--btn-tx); font-weight: 700; font-size: 1rem; text-decoration: none;
    transition: background-color 200ms var(--ease), transform 200ms var(--ease);
  }
  .jornada :global(.btn:hover) { background: var(--bermellon-osc); }
  .jornada :global(.btn:active) { transform: translateY(1px); }
  .jornada :global(.btn-linea) { background: transparent; color: var(--tinta); box-shadow: inset 0 0 0 2px var(--tinta); }
  .jornada :global(.btn-linea:hover) { background: var(--tinta); color: var(--ticket); }
  .jornada :global(.link) { color: inherit; font-weight: 600; text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 5px; }
  .jornada :global(a:focus-visible), .jornada :global(button:focus-visible) { outline: 3px solid currentColor; outline-offset: 3px; }
</style>
