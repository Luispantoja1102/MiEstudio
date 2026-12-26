<script>
  import { onMount } from 'svelte';
  import Logo from '$lib/Logo.svelte';
  // Barra de la landing: una franja del mismo marino con la línea de la agenda. La sección en pantalla se marca en celeste,
  // igual que la cita que sigue en la portada. En celular las secciones viven en un menú (popover nativo: Escape y clic fuera lo cierran).
  const links = [['Funciones', 'funciones'], ['Para quién', 'para-quien'], ['Precios', 'precios'], ['Preguntas', 'preguntas']];
  let aqui = $state('');
  let abierto = $state(false);
  let menu;
  let enlaces = $state({});
  let marca = $state('');
  const medir = () => { const a = enlaces[aqui]; if (a?.offsetWidth) marca = `translate: ${a.offsetLeft}px 0; width: ${a.offsetWidth}px;`; };
  $effect(medir);
  onMount(() => {
    // una franja a media pantalla decide en qué sección estás; entre secciones sin enlace no se marca nada
    const io = new IntersectionObserver((es) => { for (const e of es) { if (e.isIntersecting) aqui = e.target.id; else if (aqui === e.target.id) aqui = ''; } }, { rootMargin: '-45% 0px -54% 0px' });
    for (const [, id] of links) { const s = document.getElementById(id); if (s) io.observe(s); }
    document.fonts?.ready.then(medir);
    return () => io.disconnect();
  });
</script>

<svelte:window onresize={medir} />

<header class="barra">
  <div class="dentro">
    <Logo />
    <nav class="secciones" aria-label="Secciones">
      <span class="marca" class:visible={aqui} style={marca} aria-hidden="true"></span>
      {#each links as [l, id]}<a href="#{id}" bind:this={enlaces[id]} aria-current={aqui === id ? 'location' : undefined}>{l}</a>{/each}
    </nav>
    <div class="acciones">
      <a class="entrar" href="/login">Entrar</a>
      <a class="btn" href="/registro"><span>Probar <span class="gratis">gratis</span></span></a>
      <button type="button" class="abrir" class:abierto popovertarget="menu-landing" aria-label={abierto ? 'Cerrar menú' : 'Abrir menú'}><i></i><i></i></button>
    </div>
  </div>
  <div id="menu-landing" class="menu" popover bind:this={menu} ontoggle={(e) => (abierto = e.newState === 'open')}>
    <nav aria-label="Menú">
      {#each links as [l, id]}<a href="#{id}" onclick={() => menu.hidePopover()} aria-current={aqui === id ? 'location' : undefined}>{l}</a>{/each}
    </nav>
    <a class="btn btn-linea" href="/login">Entrar</a>
  </div>
</header>

<style>
  .barra { --alto: 72px; position: fixed; z-index: 40; inset: 0 0 auto; background: var(--campo); border-bottom: 3px solid var(--tinta); }
  .dentro { display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; gap: 24px; height: calc(var(--alto) - 3px); max-width: 1800px; margin: 0 auto; padding: 0 clamp(16px, 3.4vw, 48px); }
  .barra :global(.logo) { justify-self: start; min-height: 44px; }
  .barra :global(.mark svg) { width: 36px; height: 36px; }
  .barra :global(.word) { font-size: 1.5rem; color: var(--tinta); }

  .secciones { position: relative; display: flex; gap: 4px; }
  .secciones a { position: relative; display: inline-flex; align-items: center; min-height: 44px; padding: 0 16px; border-radius: 12px; }
  .secciones a, .entrar { color: var(--tinta); font-size: 1rem; font-weight: 600; text-decoration: none; transition: color 260ms var(--ease); }
  .secciones a:hover, .entrar:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 6px; }
  .secciones a[aria-current] { color: var(--activo-tx); text-decoration: none; }
  .marca { position: absolute; inset: 0 auto 0 0; border-radius: 12px; background: var(--activo); opacity: 0; transition: translate 420ms var(--ease), width 420ms var(--ease), opacity 200ms var(--ease); }
  .marca.visible { opacity: 1; }

  .acciones { justify-self: end; display: flex; align-items: center; gap: 8px; }
  .entrar { display: inline-flex; align-items: center; min-height: 44px; padding: 0 16px; }
  .acciones .btn.btn { min-height: 44px; padding: 0 20px; white-space: nowrap; }
  .abrir { display: none; position: relative; width: 44px; height: 44px; margin-right: -10px; padding: 0; border: 0; border-radius: 12px; background: none; color: var(--tinta); cursor: pointer; }
  .abrir i { position: absolute; left: 10px; right: 10px; top: 20.5px; height: 3px; border-radius: 2px; background: currentColor; translate: 0 -5px; transition: translate 240ms var(--ease), rotate 240ms var(--ease); }
  .abrir i + i { translate: 0 5px; }
  .abrir.abierto i { translate: 0 0; rotate: 45deg; }
  .abrir.abierto i + i { rotate: -45deg; }

  /* deja la barra a la vista: el mismo botón abre y cierra */
  .menu { position: fixed; inset: var(--alto) 0 0; width: auto; height: auto; max-width: none; max-height: none; margin: 0; padding: 8px 16px 24px; border: 0; background: var(--campo); color: var(--tinta); overflow-y: auto; overscroll-behavior: contain; }
  .menu:popover-open { display: flex; flex-direction: column; justify-content: space-between; gap: 32px; animation: bajar 320ms var(--ease); }
  .menu nav { display: grid; }
  .menu nav a { display: flex; align-items: center; min-height: 76px; border-bottom: 3px solid var(--tinta); color: var(--tinta); font-size: 2rem; font-weight: 800; letter-spacing: -0.035em; text-decoration: none; }
  .menu nav a[aria-current] { margin-top: 8px; padding: 0 16px; border-color: transparent; border-radius: 18px; background: var(--activo); color: var(--activo-tx); }
  @keyframes bajar { from { clip-path: inset(0 0 100% 0); } to { clip-path: inset(0); } }

  :global(html:has(.jornada)) { scroll-padding-top: 72px; }
  :global(:is(#para-quien, #preguntas)) { scroll-margin-top: 56px; }   /* estas dos no traen aire arriba */
  @media (max-width: 960px) {
    .barra { --alto: 64px; }
    :global(html:has(.jornada)) { scroll-padding-top: 64px; }
    :global(html:has(#menu-landing:popover-open)) { overflow: hidden; }
    .dentro { grid-template-columns: 1fr auto; gap: 12px; }
    .secciones { display: none; }
    .abrir { display: block; }
    .barra :global(.mark svg) { width: 32px; height: 32px; }
    .barra :global(.word) { font-size: 1.375rem; }
  }
  @media (min-width: 961px) { .menu.menu { display: none; } }
  /* en celular «Entrar» se queda a la vista: quien ya tiene cuenta no debe buscarlo en el menú */
  @media (max-width: 520px) {
    .dentro { gap: 8px; }
    .acciones { gap: 4px; }
    .entrar { padding: 0 8px; }
    .acciones .btn.btn { padding: 0 14px; font-size: 0.9375rem; }
    .barra :global(.logo) { gap: 8px; }
    .barra :global(.word) { font-size: 1.25rem; }
  }
  @media (max-width: 374px) { .gratis { display: none; } }
  @media (max-width: 340px) { .barra :global(.word) { display: none; } }
  @media (prefers-reduced-motion: reduce) { .marca, .abrir i { transition: none; } .menu:popover-open { animation: none; } }
</style>
