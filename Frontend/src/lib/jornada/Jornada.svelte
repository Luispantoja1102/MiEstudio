<script>
  // Landing de Barbella. El hero (Recorrido) es el video que avanza con el scroll y no se toca; después del hero va la página
  // de producto: qué es, para quién, cómo se ve por dentro, cuánto cuesta y cómo empezar. Paleta propia del oficio de la belleza.
  import '@fontsource-variable/archivo/wdth.css';
  import '@fontsource-variable/geist/wght.css';
  import Logo from '$lib/Logo.svelte';
  import Recorrido from './Recorrido.svelte';
  import Confianza from '$lib/sitio/Confianza.svelte';
  import Problema from '$lib/sitio/Problema.svelte';
  import Tour from '$lib/sitio/Tour.svelte';
  import Galeria from '$lib/sitio/Galeria.svelte';
  import Lema from '$lib/sitio/Lema.svelte';
  import Giros from '$lib/sitio/Giros.svelte';
  import Pasos from '$lib/sitio/Pasos.svelte';
  import Incluye from '$lib/sitio/Incluye.svelte';
  import Precios from '$lib/sitio/Precios.svelte';
  import Preguntas from '$lib/sitio/Preguntas.svelte';
  import Final from '$lib/sitio/Final.svelte';
  import { onMount } from 'svelte';

  // La barra se pensó sobre el video oscuro. Al pasar sobre los capítulos claros (.despues) cambia a tinta sobre vidrio blanco para leerse;
  // sobre el hero conserva exactamente su aspecto.
  let claro = $state(false);
  onMount(() => {
    const el = document.querySelector('.despues');
    if (!el) return;
    const io = new IntersectionObserver(([e]) => (claro = e.isIntersecting), { rootMargin: '-30px 0px -90% 0px' });
    io.observe(el);
    return () => io.disconnect();
  });

  const links = [['Funciones', '#funciones'], ['Para quién', '#para-quien'], ['Precios', '#precios'], ['Preguntas', '#preguntas']];
</script>

<div class="jornada">
  <a class="saltar" href="#contenido">Saltar al contenido</a>
  <!-- Barra pequeña, fija arriba a la izquierda -->
  <header class="barra" class:claro>
    <Logo />
    <nav aria-label="Secciones">{#each links as [l, h]}<a href={h}>{l}</a>{/each}</nav>
    <a class="entrar" href="/login">Entrar</a>
    <a class="btn btn-chico" href="/registro">Probar gratis</a>
  </header>
  <main id="contenido">
    <Recorrido />
    <!-- Todo lo posterior al video vive en un ámbito claro propio (paleta de Barbella): el hero y la barra conservan sus tokens oscuros -->
    <div class="despues">
      <Confianza />
      <Problema />
      <Galeria />
      <Tour />
      <Lema />
      <Giros />
      <Pasos />
      <Incluye />
      <Precios />
      <Preguntas />
      <Final />
    </div>
  </main>
</div>

<style>
  .jornada {
    /* Materiales del oficio */
    /* Tema oscuro. «tinta» es el color del texto y «ticket» el del fondo: al invertir sus valores, todo lo que ya los usa en pareja
       (botones, selectores, tarjetas) se invierte con ellos. */
    --tinta: #ece9e2;
    --tinta-suave: #a5a39b;
    --ink-rgb: 236 233 226;       /* mismos canales de «tinta», para líneas y fondos con transparencia */
    --ticket: #0f1012;
    --ticket-rgb: 15 16 18;
    --carta: #1a1b1e;             /* tarjetas y teléfono: un escalón sobre el fondo */
    --noche: #161a22;
    --luna: #c9d0dc;
    --bermellon: #c4485c;         /* vino de la marca en versión para fondo oscuro (botón del hero y de la barra) */
    --bermellon-osc: #a83a4d;
    --cuero: #d49a7e;             /* el café del sillón, aclarado para leerse sobre oscuro */
    --esmalte: #d98e88;
    --eucalipto: #8fb29f;
    --miel: #d2a24c;
    --s-barberia: #2a2120;        /* fondos suaves de cada oficio */
    --s-unas: #2e2020;
    --s-pestanas: #202127;
    --s-spa: #1d2723;
    --display: 'Archivo Variable', system-ui, sans-serif;
    --ancho: 112%;
    --rotulo: 'Archivo Variable', 'Arial Narrow', sans-serif;
    --texto: 'Archivo Variable', system-ui, sans-serif;
    --ease: cubic-bezier(0.32, 0.72, 0, 1);

    font-family: var(--texto);
    font-size: 1rem;
    color: var(--tinta);
    background: var(--ticket);
    color-scheme: dark;
    -webkit-font-smoothing: antialiased;
  }
  .jornada :global(*) { box-sizing: border-box; }

  .saltar { position: absolute; left: 12px; top: -60px; z-index: 50; padding: 10px 16px; border-radius: 8px; background: var(--ticket); color: var(--tinta); font-weight: 600; }
  .saltar:focus { top: 12px; }

  .barra {
    position: fixed; z-index: 40; top: 14px; left: 14px;
    display: flex; align-items: center; gap: 4px; padding: 5px 5px 5px 8px; border-radius: 14px;
    background: rgb(var(--ticket-rgb) / 0.4); color: var(--tinta);
    -webkit-backdrop-filter: blur(18px) saturate(1.3); backdrop-filter: blur(18px) saturate(1.3);
    box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.14), 0 12px 28px -14px rgb(0 0 0 / 0.6);
  }
  .barra.claro {
    --tinta: #1f1915; --ink-rgb: 31 25 21; --ticket-rgb: 255 252 248; --bermellon: #8b2e3c; --bermellon-osc: #74222f;
    background: rgb(255 252 248 / 0.82);
    box-shadow: inset 0 0 0 1px rgb(31 25 21 / 0.12), 0 8px 24px -14px rgb(31 25 21 / 0.3);
  }
  .barra { transition: background-color 200ms var(--ease), box-shadow 200ms var(--ease); }
  .barra :global(.logo) { gap: 8px; margin-right: 6px; }
  .barra :global(.mark) { width: 30px; height: 30px; border-radius: 8px; }
  .barra :global(.word) { font-family: var(--display); font-stretch: var(--ancho); font-size: 1.02rem; color: var(--tinta); }
  nav { display: flex; }
  nav a, .entrar { padding: 7px 10px; border-radius: 8px; color: var(--tinta); text-decoration: none; font-weight: 500; font-size: 0.9rem; }
  nav a:hover, .entrar:hover { color: var(--tinta); background: rgb(var(--ink-rgb) / 0.06); }

  /* Ámbito claro: neutro limpio (no beige), tarjetas blancas con borde y sombra, vino como acento de acción.
     Tipografía Geist para leer; el hero conserva Archivo. */
  .despues {
    --tinta: #111114;
    --tinta-suave: #5c5c66;      /* 6.4:1 sobre el fondo */
    --ink-rgb: 17 17 20;
    --ticket: #f4f4f6;           /* fondo de página */
    --ticket-rgb: 244 244 246;
    --papel-2: #ebebef;          /* franjas */
    --carta: #ffffff;            /* tarjetas */
    --bermellon: #8b2e3c;        /* vino: acción (texto blanco 8.6:1) */
    --bermellon-osc: #74222f;
    --rubor: #fbeef0;
    --rubor-2: #f1d3d8;
    --laton: #a07a2c;
    --salvia: #2f7a5b;
    --ambar: #9a6a12;
    --noche: #141416;
    --linea: rgb(17 17 20 / 0.09);
    --sombra: 0 1px 2px rgb(17 17 20 / 0.05), 0 4px 12px -2px rgb(17 17 20 / 0.06), 0 16px 40px -16px rgb(17 17 20 / 0.14);
    --sombra-alta: 0 1px 2px rgb(17 17 20 / 0.06), 0 12px 24px -8px rgb(17 17 20 / 0.12), 0 40px 80px -24px rgb(17 17 20 / 0.28);
    --display: 'Geist Variable', system-ui, sans-serif;
    --texto: 'Geist Variable', system-ui, sans-serif;
    --rotulo: 'Geist Variable', system-ui, sans-serif;
    --ancho: 100%;
    /* tokens de la interfaz del panel */
    --text: var(--tinta);
    --muted: var(--tinta-suave);
    --border: var(--linea);
    --surface: var(--carta);
    --surface-2: #f1f1f4;
    --radius: 12px;
    --radius-sm: 8px;
    --radius-xs: 6px;
    --accent: var(--bermellon);
    --accent-soft: var(--rubor);

    font-family: var(--texto);
    background: var(--ticket);
    color: var(--tinta);
    color-scheme: light;
    overflow-x: clip;            /* las derivas horizontales no generan scroll lateral (clip no rompe sticky ni view()) */
  }
  .despues :global(.envoltura) { max-width: 1200px; margin: 0 auto; padding: 0 clamp(16px, 4vw, 40px); }
  .despues :global(.sr) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
  .despues :global(.rotulo) { display: inline-flex; align-items: center; gap: 8px; margin: 0 0 16px; padding: 4px 12px 4px 8px; border-radius: 999px; background: var(--carta); box-shadow: 0 0 0 1px var(--linea), 0 1px 2px rgb(17 17 20 / 0.05); font-size: 0.8125rem; font-weight: 500; color: var(--tinta); }
  .despues :global(.rotulo::before) { content: ''; width: 6px; height: 6px; border-radius: 50%; background: var(--bermellon); }
  .despues :global(.titulo) { margin: 0; font-family: var(--display); font-weight: 600; font-size: clamp(2rem, 4.2vw, 3.5rem); line-height: 1.05; letter-spacing: -0.035em; text-wrap: balance; }
  .despues :global(.entrada) { margin: 16px 0 0; max-width: 58ch; font-size: 1.125rem; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  .despues :global(.ejemplo) { margin: 0; font-size: 0.75rem; font-weight: 500; color: var(--tinta-suave); }
  .despues :global(.tarjeta) { background: var(--carta); border: 1px solid var(--linea); border-radius: 20px; box-shadow: var(--sombra); }
  /* Movimiento ligado al scroll (como la galería). Usa translate/scale sueltos para no chocar con el transform de revelar.
     sd-izq / sd-der: deriva horizontal; sd-sube / sd-baja: parallax vertical; sd-entra: se acerca al entrar. */
  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) {
      .despues :global(:is(.sd-izq, .sd-der, .sd-sube, .sd-baja, .titulo)) { animation: linear both; animation-timeline: view(); animation-range: cover 0% cover 100%; }
      .despues :global(.sd-izq) { animation-name: sd-izq; }
      .despues :global(.sd-der) { animation-name: sd-der; }
      .despues :global(.sd-sube) { animation-name: sd-sube; }
      .despues :global(.sd-baja) { animation-name: sd-baja; }
      .despues :global(.titulo) { animation-name: sd-titulo; animation-range: entry 0% cover 40%; }
      .despues :global(.sd-entra) { animation: sd-entra linear both; animation-timeline: view(); animation-range: entry 0% cover 40%; }
      @media (max-width: 860px) { .despues :global(:is(.sd-sube, .sd-baja)) { animation: none; } }
    }
  }
  @keyframes -global-sd-izq { from { translate: 5% 0; } to { translate: -5% 0; } }
  @keyframes -global-sd-der { from { translate: -5% 0; } to { translate: 5% 0; } }
  @keyframes -global-sd-sube { from { translate: 0 48px; } to { translate: 0 -48px; } }
  @keyframes -global-sd-baja { from { translate: 0 -24px; } to { translate: 0 24px; } }
  @keyframes -global-sd-titulo { from { translate: -6% 0; opacity: 0.2; } to { translate: 0 0; opacity: 1; } }
  @keyframes -global-sd-entra { from { scale: 0.9; opacity: 0.5; } to { scale: 1; opacity: 1; } }
  .despues :global(.por-ver) { opacity: 0; transform: translateY(28px); filter: blur(6px); transition: opacity 800ms var(--ease) var(--retraso, 0ms), transform 800ms var(--ease) var(--retraso, 0ms), filter 800ms var(--ease) var(--retraso, 0ms); }
  .despues :global(.por-ver.visto) { opacity: 1; transform: none; filter: none; }
  .despues :global(a.btn) { font-weight: 600; border-radius: 12px; box-shadow: 0 1px 2px rgb(17 17 20 / 0.2), inset 0 1px 0 rgb(255 255 255 / 0.14); }
  .despues :global(a.btn:hover) { transform: translateY(-1px); box-shadow: 0 6px 16px -6px rgb(139 46 60 / 0.6), inset 0 1px 0 rgb(255 255 255 / 0.14); }
  .despues :global(a.btn-linea) { background: var(--carta); color: var(--tinta); box-shadow: 0 0 0 1px var(--linea), 0 1px 2px rgb(17 17 20 / 0.06); }
  .despues :global(a.btn-linea:hover) { background: var(--carta); color: var(--tinta); box-shadow: 0 0 0 1px rgb(17 17 20 / 0.2), 0 6px 16px -8px rgb(17 17 20 / 0.25); }

  /* Botones de toda la landing */
  .jornada :global(.btn) {
    display: inline-flex; align-items: center; justify-content: center; min-height: 52px; padding: 0 26px; border-radius: 10px; border: 0;
    background: var(--bermellon); color: #fff; font-weight: 700; font-size: 1rem; text-decoration: none;
    transition: background-color 200ms var(--ease), transform 200ms var(--ease);
  }
  .jornada :global(.btn:hover) { background: var(--bermellon-osc); }
  .jornada :global(.btn:active) { transform: translateY(1px); }
  .jornada :global(.btn-chico) { min-height: 42px; padding: 0 16px; font-size: 0.95rem; }
  .jornada :global(.btn-linea) { background: transparent; color: var(--tinta); box-shadow: inset 0 0 0 2px var(--tinta); }
  .jornada :global(.btn-linea:hover) { background: var(--tinta); color: var(--ticket); }
  .jornada :global(.link) { color: inherit; font-weight: 600; text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 5px; }
  .jornada :global(a:focus-visible), .jornada :global(button:focus-visible) { outline: 3px solid var(--bermellon); outline-offset: 3px; }

  .barra :global(.btn-chico) { min-height: 36px; padding: 0 14px; font-size: 0.88rem; }
  @media (max-width: 900px) { nav { display: none; } }
  /* celular: la barra ocupa el ancho, «Entrar» sigue visible y en pantallas muy angostas se queda solo la marca del logo */
  @media (max-width: 420px) {
    .barra { right: 14px; }
    .barra :global(.logo) { margin-right: auto; }
    .entrar { display: inline-flex; align-items: center; min-height: 36px; padding: 0 12px; box-shadow: inset 0 0 0 1px rgb(var(--ink-rgb) / 0.3); }
  }
  @media (max-width: 360px) { .barra :global(.word) { display: none; } }
</style>
