<script>
  import { page } from '$app/state';
  import Icon from '$lib/Icon.svelte';
  import Logo from '$lib/Logo.svelte';
  import Avatar from '$lib/Avatar.svelte';
  import ThemeToggle from '$lib/ThemeToggle.svelte';
  import Buscador from '$lib/Buscador.svelte';

  // items: [icono, etiqueta, ruta (null = próximamente), rutas extra que también la marcan activa]
  // groups (opcional): [{ title, items }] con títulos de sección; footer: elementos fijos al pie de la barra lateral (Ajustes)
  // user: { name, detail, href } al pie de la barra; pages y clients alimentan el buscador (⌘K); quick: botones de la barra superior
  let { items = [], groups = null, footer = [], title = '', tag = '', user = null, pages = [], clients = false, onlogout, tools, quick, children } = $props();
  let searching = $state(false);
  // cada pantalla entra con un ascenso corto (sin volver a montar nada)
  let pageEl = $state();
  const section = $derived(page.url.pathname.split('/').slice(0, 3).join('/'));
  $effect(() => {
    section;
    if (pageEl && !matchMedia('(prefers-reduced-motion: reduce)').matches) pageEl.animate([{ opacity: 0, transform: 'translateY(10px)' }, { opacity: 1, transform: 'none' }], { duration: 380, easing: 'cubic-bezier(0.32, 0.72, 0, 1)' });
  });
  let mac = $state(true);
  $effect(() => void (mac = /mac|iphone|ipad/i.test(navigator.platform)));
  const blocks = $derived(groups ?? [{ title: '', items }]);
  // el logo vuelve al inicio del panel (nunca a la página pública, que parece haber cerrado la sesión)
  const home = $derived(blocks[0]?.items?.[0]?.[2] || '/panel');

  // las rutas raíz (/panel, /plataforma) solo coinciden exactas; las demás, por prefijo
  const isActive = (href, extra = []) =>
    href.split('/').length <= 2
      ? page.url.pathname === href
      : [href, ...extra].some((h) => page.url.pathname === h || page.url.pathname.startsWith(h + '/'));

  // celular: cuatro destinos a un toque del pulgar y «Más» con el resto
  const all = $derived(blocks.flatMap((g) => g.items).concat(footer).filter(([, , href]) => href));
  const primary = $derived(all.length > 5 ? all.slice(0, 4) : all);
  const more = $derived(all.length > 5 ? all.slice(4) : []);
  const moreActive = $derived(more.some(([, , href, extra]) => isActive(href, extra)));
  let sheet = $state(false);
  $effect(() => {
    page.url.pathname;
    sheet = false;
  });
  const onkey = (e) => {
    if (e.key === 'Escape') sheet = false;
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') (e.preventDefault(), (searching = !searching));
  };
</script>

<svelte:window onkeydown={onkey} />

{#snippet links(list)}
  {#each list as [icon, label, href, extra]}
    {#if href}
      <a class="item" class:active={isActive(href, extra)} {href} aria-current={isActive(href, extra) ? 'page' : undefined}>
        <Icon name={icon} size={20} /><span class="lbl">{label}</span>
      </a>
    {:else}
      <span class="item off" aria-disabled="true"><Icon name={icon} size={20} /><span class="lbl">{label}</span><em>Pronto</em></span>
    {/if}
  {/each}
{/snippet}

<div class="shell">
  <a class="skip" href="#contenido">Saltar al contenido</a>
  <aside class="side">
    <div class="brand"><Logo href={home} />{#if tag}<span class="tag">{tag}</span>{/if}</div>
    <nav aria-label="Módulos">
      {#each blocks as g}
        {#if g.title && blocks.length > 1}<p class="group">{g.title}</p>{/if}
        {@render links(g.items)}
      {/each}
    </nav>
    <div class="foot">
      {#if footer.length}<nav aria-label="Ajustes">{@render links(footer)}</nav>{/if}
      {#if user}
        <div class="me">
          <a href={user.href}><Avatar name={user.name} size="2.1rem" /><span><b>{user.name}</b><small>{user.detail}</small></span></a>
          <button class="icon-btn" onclick={onlogout} aria-label="Cerrar sesión" title="Cerrar sesión"><Icon name="logout" size={18} /></button>
        </div>
      {/if}
    </div>
  </aside>

  <div class="main">
    <header class="top">
      <div class="m-brand"><Logo href={home} /><span class="biz">{title}</span></div>
      <button class="find" onclick={() => (searching = true)} aria-label="Buscar" aria-keyshortcuts="Meta+K Control+K">
        <Icon name="search" size={18} /><span>{clients ? 'Buscar un cliente o una pantalla' : 'Buscar una pantalla'}</span><kbd>{mac ? '⌘' : 'Ctrl'} K</kbd>
      </button>
      <div class="tools">
        {#if quick}<div class="quick">{@render quick()}</div>{/if}
        <ThemeToggle />
        {@render tools?.()}
      </div>
    </header>

    <main class="content" id="contenido" tabindex="-1"><div bind:this={pageEl}>{@render children()}</div></main>
  </div>

  <nav class="bottom" aria-label="Módulos">
    {#each primary as [icon, label, href, extra]}
      <a href={href} class:active={isActive(href, extra)} aria-current={isActive(href, extra) ? 'page' : undefined}>
        <Icon name={icon} size={22} /><span>{label}</span>
      </a>
    {/each}
    {#if more.length || user}
      <button class:active={moreActive || sheet} aria-expanded={sheet} aria-controls="more-sheet" onclick={() => (sheet = !sheet)}>
        <Icon name="menu" size={22} /><span>Más</span>
      </button>
    {/if}
  </nav>

  <div class="scrim" class:open={sheet} onclick={() => (sheet = false)} aria-hidden="true"></div>
  <div class="sheet" id="more-sheet" class:open={sheet} role="dialog" aria-label="Más opciones" aria-hidden={!sheet} inert={!sheet}>
    <div class="grab" aria-hidden="true"></div>
    {#if user}<a class="who" href={user.href}><Avatar name={user.name} size="2.6rem" /><span><b>{user.name}</b><small>{user.detail}</small></span><Icon name="chevron-right" size={18} /></a>{/if}
    {#each more as [icon, label, href, extra]}
      <a class="item" class:active={isActive(href, extra)} {href}><Icon name={icon} size={20} />{label}</a>
    {/each}
    <button class="item out" onclick={onlogout}><Icon name="logout" size={20} />Cerrar sesión</button>
  </div>
</div>

<Buscador bind:open={searching} {pages} {clients} />

<style>
  .shell { display: grid; min-height: 100vh; min-height: 100dvh; }
  .main { min-width: 0; } /* evita que el contenido ancho ensanche la página */
  .skip { position: absolute; left: 12px; top: -60px; z-index: 80; padding: 10px 16px; border-radius: 10px; background: var(--btn); color: var(--btn-ink); font-weight: 600; text-decoration: none; }
  .skip:focus { top: 12px; }

  /* Barra lateral sobre el mismo lienzo; el lugar donde estás es la única pieza blanca y elevada */
  .side { display: none; flex-direction: column; gap: 4px; padding: 20px 14px 14px; color: var(--side-text); position: sticky; top: 0; height: 100vh; height: 100dvh; overflow-y: auto; border-right: 1px solid var(--side-line); background: var(--side); }
  .side :global(.logo) { --logo: var(--side-text); color: var(--side-text); }
  .side :global(:focus-visible) { outline-color: var(--side-text); }
  .brand { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 2px 8px 22px; }
  .tag { padding: 2px 8px; border-radius: 999px; font-size: 0.72rem; font-weight: 700; background: var(--side-mark); color: var(--side-mark-ink); }
  .side nav { display: grid; gap: 2px; }
  .side > nav { flex: 1; align-content: start; }
  .group { margin: 16px 12px 4px; font-size: 0.8rem; font-weight: 500; color: var(--side-muted); }
  .item {
    position: relative; display: flex; align-items: center; gap: 12px; min-height: 42px; padding: 0 12px; border-radius: 11px;
    color: var(--side-muted); text-decoration: none; font-size: 0.9375rem; font-weight: 500; white-space: nowrap;
    transition: background-color var(--dur-ui) var(--ease), color var(--dur-ui) var(--ease), box-shadow var(--dur-ui) var(--ease), transform var(--dur-press) var(--ease);
  }
  .item:active { transform: scale(0.98); }
  .item:hover { color: var(--side-text); background: var(--side-hover); }
  .item.active { color: var(--side-active-ink); background: var(--side-active); font-weight: 700; }
  .item.off { cursor: default; opacity: 0.6; }
  .item.off:hover { background: transparent; color: var(--side-muted); }
  .item :global(svg) { flex: none; stroke-width: 1.75; }
  .item em { margin-left: auto; font-size: 0.7rem; font-style: normal; font-weight: 600; color: var(--side-muted); }
  .foot { display: grid; gap: 10px; }
  .me { display: flex; align-items: center; gap: 2px; padding: 6px 4px 6px 6px; border-top: 1px solid var(--side-line); padding-top: 12px; }
  .me a, .who { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; padding: 4px; color: inherit; text-decoration: none; border-radius: 10px; }
  .me :global(.icon-btn) { color: var(--side-text); }
  .me :global(.icon-btn:hover) { background: var(--side-hover); }
  .me :global(.avatar) { color: var(--side-mark-ink); background: var(--side-mark); box-shadow: none; }
  .me span, .who span { display: grid; min-width: 0; line-height: 1.25; }
  .me a > span:last-child, .who > span:nth-child(2) { flex: 1; }
  b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 0.875rem; font-weight: 600; }
  small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 0.78rem; color: var(--side-muted); }

  .top { position: sticky; top: 0; z-index: 20; display: flex; align-items: center; justify-content: space-between; gap: 8px; min-height: 60px; padding: 8px 16px; background: color-mix(in srgb, var(--bg) 82%, transparent); -webkit-backdrop-filter: blur(16px) saturate(1.4); backdrop-filter: blur(16px) saturate(1.4); }
  .m-brand { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; }
  .m-brand :global(.word) { display: none; }
  .biz { font-size: 1rem; font-weight: 600; letter-spacing: -0.02em; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tools { display: flex; align-items: center; gap: 8px; flex: none; }
  .quick { display: none; gap: 8px; }
  .find { flex: none; display: inline-flex; align-items: center; justify-content: center; gap: 10px; width: 44px; height: 44px; font: inherit; font-size: 0.9rem; color: var(--muted); background: transparent; border: 0; border-radius: 12px; cursor: pointer; transition: box-shadow var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease); }
  .find span, .find kbd { display: none; }

  .content { width: 100%; max-width: 1320px; margin-inline: auto; padding: 12px 16px calc(112px + env(safe-area-inset-bottom)); outline: none; }

  /* celular: barra flotante de vidrio, como la de la landing */
  .bottom { position: fixed; inset: auto 10px calc(10px + env(safe-area-inset-bottom)); z-index: 30; display: grid; grid-auto-flow: column; grid-auto-columns: 1fr; gap: 2px; padding: 5px; border-radius: 20px; background: color-mix(in srgb, var(--surface) 88%, transparent); -webkit-backdrop-filter: blur(18px) saturate(1.4); backdrop-filter: blur(18px) saturate(1.4); border: 1px solid var(--border); box-shadow: 0 12px 32px -8px rgb(15 26 54 / 0.35); }
  .bottom a, .bottom button { display: grid; justify-items: center; align-content: center; gap: 2px; min-height: 52px; padding: 4px 2px; font: inherit; font-size: 0.72rem; font-weight: 500; color: var(--muted); background: transparent; border: 0; border-radius: 15px; text-decoration: none; cursor: pointer; transition: color var(--dur-ui) var(--ease), background-color var(--dur-ui) var(--ease), transform var(--dur-press) var(--ease); }
  .bottom a:active, .bottom button:active { transform: scale(0.95); }
  .bottom .active { color: var(--mark-ink); background: var(--mark); font-weight: 700; }

  .scrim { position: fixed; inset: 0; z-index: 40; background: var(--scrim); opacity: 0; pointer-events: none; transition: opacity 240ms var(--ease); }
  .scrim.open { opacity: 1; pointer-events: auto; }
  .sheet { position: fixed; inset: auto 0 0 0; z-index: 50; display: grid; gap: 2px; padding: 10px 14px calc(14px + env(safe-area-inset-bottom)); background: var(--surface); border-radius: 24px 24px 0 0; box-shadow: var(--shadow); transform: translateY(100%); visibility: hidden; transition: transform 320ms var(--ease), visibility 0s linear 320ms; }
  .sheet.open { transform: translateY(0); visibility: visible; transition: transform 320ms var(--ease); }
  .sheet .grab { width: 36px; height: 4px; margin: 0 auto 8px; border-radius: 2px; background: var(--border); }
  .who { padding: 8px 12px 14px; margin-bottom: 6px; border-bottom: 1px solid var(--border); border-radius: 0; color: var(--text); }
  .who b { font-size: 1rem; }
  .sheet .item { min-height: 52px; color: var(--text); font-size: 1rem; }
  .sheet .item:hover { background: var(--surface-2); color: var(--text); }
  .sheet .item.active { background: var(--mark); color: var(--mark-ink); }
  .sheet .out { font: inherit; font-weight: 500; background: transparent; border: 0; cursor: pointer; text-align: left; width: 100%; }

  @media (min-width: 900px) {
    .shell { grid-template-columns: 248px minmax(0, 1fr); }
    .side { display: flex; }
    .bottom, .scrim, .sheet, .m-brand { display: none; }
    .quick { display: flex; }
    .top { min-height: 72px; padding: 12px 32px; }
    .find { width: min(400px, 40vw); height: 42px; justify-content: flex-start; padding: 0 8px 0 14px; background: var(--surface); border: 1px solid var(--border); }
    .find:hover { border-color: var(--control-border); }
    .find span { display: block; flex: 1; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .find kbd { display: block; padding: 2px 7px; font: inherit; font-size: 0.75rem; font-weight: 500; border-radius: 6px; background: var(--surface-2); }
    .content { padding: 16px 32px 80px; }
  }
  @media (prefers-reduced-motion: reduce) { .sheet, .sheet.open { transition: none; } }
  @media print { .side, .top, .bottom { display: none; } }
</style>
