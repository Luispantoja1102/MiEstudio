<script>
  import { goto } from '$app/navigation';
  import Icon from '$lib/Icon.svelte';
  import Avatar from '$lib/Avatar.svelte';
  import { api } from '$lib/api.js';
  // Buscador rápido (⌘K / Ctrl K): abre una pantalla o la ficha de un cliente. pages: [icono, nombre, ruta, palabras clave].
  let { open = $bindable(false), pages = [], clients = false } = $props();
  let dlg = $state();
  let q = $state('');
  let found = $state([]);
  let at = $state(0);
  let timer;
  let seq = 0;

  const plain = (t) => t.toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '');
  const hits = $derived.by(() => {
    const words = plain(q.trim()).split(/\s+/).filter(Boolean);
    return pages.filter(([, name, , more = '']) => words.every((w) => plain(name + ' ' + more).includes(w))).slice(0, q.trim() ? 6 : 8);
  });
  const all = $derived([...found.map((c) => ({ href: `/panel/clientes/${c.id}`, client: c })), ...hits.map((p) => ({ href: p[2], page: p }))]);

  $effect(() => {
    if (!dlg) return;
    if (open && !dlg.open) (dlg.showModal(), (q = ''), (found = []), (at = 0));
    if (!open && dlg.open) dlg.close();
  });

  function type() {
    at = 0;
    clearTimeout(timer);
    const term = q.trim();
    if (!clients || term.length < 2) return void (found = []);
    const mine = ++seq;
    timer = setTimeout(async () => {
      try {
        const r = await api('/api/clients?q=' + encodeURIComponent(term));
        if (mine === seq) found = r.slice(0, 5);
      } catch {}
    }, 180);
  }
  function pick(r) {
    open = false;
    if (r) goto(r.href);
  }
  function key(e) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      at = (at + (e.key === 'ArrowDown' ? 1 : -1) + all.length) % Math.max(1, all.length);
      dlg.querySelector(`#res-${at}`)?.scrollIntoView({ block: 'nearest' });
    } else if (e.key === 'Enter') (e.preventDefault(), pick(all[at]));
  }
</script>

<dialog bind:this={dlg} onclose={() => (open = false)} onclick={(e) => e.target === dlg && (open = false)} aria-label="Buscar">
  {#if open}
    <div class="q">
      <Icon name="search" size={20} />
      <!-- svelte-ignore a11y_autofocus -->
      <input autofocus bind:value={q} oninput={type} onkeydown={key} placeholder={clients ? 'Nombre, teléfono o pantalla' : 'Escribe una pantalla'} role="combobox" aria-expanded="true" aria-controls="res" aria-activedescendant={all.length ? `res-${at}` : undefined} aria-label="Buscar" autocomplete="off" />
      <button class="icon-btn" onclick={() => (open = false)} aria-label="Cerrar"><Icon name="x" size={18} /></button>
    </div>
    <div class="res" id="res" role="listbox" aria-label="Resultados">
      {#each all as r, i (r.href)}
        {#if i === 0 && r.client}<p>Clientes</p>{/if}
        {#if r.page && i === found.length}<p>{q.trim() ? 'Pantallas' : 'Ir a'}</p>{/if}
        <a id="res-{i}" href={r.href} role="option" aria-selected={i === at} class:on={i === at} onmousemove={() => (at = i)} onclick={(e) => (e.preventDefault(), pick(r))}>
          {#if r.client}<Avatar name={r.client.name} size="2rem" /><span><b>{r.client.name}</b><small>{r.client.phone || r.client.email || 'Sin contacto'}</small></span>
          {:else}<i><Icon name={r.page[0]} size={18} /></i><span><b>{r.page[1]}</b></span>{/if}
          <Icon name="chevron-right" size={16} />
        </a>
      {:else}
        <div class="none">No encontramos «{q}». Prueba con otra palabra{clients ? ' o con el teléfono del cliente' : ''}.</div>
      {/each}
    </div>
  {/if}
</dialog>

<style>
  dialog { width: min(600px, calc(100vw - 24px)); margin: min(14vh, 120px) auto auto; padding: 0; overflow: hidden; border: 0; border-radius: 20px; background: var(--surface); color: var(--text); box-shadow: var(--shadow); }
  dialog[open] { animation: baja 240ms var(--ease); }
  dialog::backdrop { background: var(--scrim); }
  @keyframes baja { from { opacity: 0; transform: translateY(-12px) scale(0.98); } }
  .q { display: flex; align-items: center; gap: 12px; padding: 8px 10px 8px 20px; border-bottom: 1px solid var(--border); color: var(--muted); }
  .q input:not([type='checkbox']):not([type='radio']) { flex: 1; min-width: 0; min-height: 52px; padding: 0; border: 0; box-shadow: none; background: transparent; font-size: 1.0625rem; }
  .res { max-height: min(440px, 60vh); overflow-y: auto; padding: 8px; }
  p { margin: 8px 12px 4px; font-size: 0.8rem; font-weight: 500; color: var(--muted); }
  a { display: flex; align-items: center; gap: 12px; min-height: 48px; padding: 6px 12px; border-radius: 12px; color: var(--text); text-decoration: none; }
  a > :global(svg) { color: var(--muted); opacity: 0; }
  a.on { background: var(--mark); color: var(--mark-ink); }
  a.on small, a.on > :global(svg) { color: inherit; }
  a.on > :global(svg) { opacity: 1; }
  a > span:not(:global(.avatar)) { flex: 1; min-width: 0; display: grid; line-height: 1.3; }
  i { display: grid; place-items: center; width: 32px; height: 32px; border-radius: 10px; background: var(--surface-2); color: var(--text); }
  b { font-size: 0.9375rem; font-weight: 500; }
  small { color: var(--muted); font-size: 0.8125rem; font-variant-numeric: tabular-nums; }
  .none { padding: 28px 16px; text-align: center; color: var(--muted); font-size: 0.9rem; }
</style>
