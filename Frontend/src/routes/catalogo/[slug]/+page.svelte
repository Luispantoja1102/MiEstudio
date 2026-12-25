<script>
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import PublicLayout from '$lib/PublicLayout.svelte';
  import ProductThumb from '$lib/ProductThumb.svelte';
  import { money, plural } from '$lib/format.js';

  // Página pública del negocio: sus productos con precio y foto, y un botón para agendar. No pide iniciar sesión.
  const slug = page.params.slug;
  let info = $state(null);
  let missing = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      const res = await fetch(`/api/public/${slug}/catalog`);
      if (res.status === 404) return (missing = true);
      if (!res.ok) throw new Error();
      info = await res.json();
    } catch {
      error = 'No pudimos cargar la página. Intenta de nuevo en un momento.';
    }
  });
</script>

<PublicLayout title={info?.business.name ?? ''} subtitle={info?.intro ?? ''} brand wide businessTheme={info?.theme ?? 'auto'}>
  {#if missing}
    <p class="note"><strong>Esta página no está disponible.</strong></p>
    <p class="note">Puede que el negocio todavía no la publique. Si tienes su enlace de reservas, también puedes agendar desde ahí.</p>
  {:else if error}
    <p class="note" role="alert">{error}</p>
  {:else if !info}
    <p class="note">Cargando…</p>
  {:else}
    {#if info.booking.enabled}
      <p class="cta"><a class="btn" href={info.booking.path}>Agendar cita</a></p>
    {/if}

    {#if info.team.length}
      <h2>Nuestro equipo</h2>
      <div class="team">
        {#each info.team as person (person.id)}
          <section class="person" aria-label={person.name}>
            <div class="phead">
              <b>{person.name}</b>
              {#if person.booking_path}<a class="btn ghost sm" href={person.booking_path}>Agendar con {person.name}</a>{/if}
            </div>
            <ul class="works">
              {#each person.works as w (w)}
                <li><a href={w} target="_blank" rel="noopener"><img src={w} alt="Trabajo de {person.name}" loading="lazy" decoding="async" /></a></li>
              {/each}
            </ul>
          </section>
        {/each}
      </div>
    {/if}

    {#if info.products.length}
      <h2>Productos <small>{plural(info.products.length, 'producto', 'productos')}</small></h2>
      <ul class="grid">
        {#each info.products as p (p.id)}
          <li class="pcard" class:out={!p.in_stock}>
            <ProductThumb name={p.name} src={p.photo} fill />
            <div class="body">
              <b>{p.name}</b>
              <span class="price">{money(p.price_cents)}</span>
              <span class="stock" class:ok={p.in_stock}>{p.in_stock ? 'En existencia' : 'Agotado'}</span>
            </div>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="note">Por ahora no hay productos publicados.</p>
    {/if}
  {/if}
</PublicLayout>

<style>
  .note { color: var(--muted); line-height: 1.5; }
  .note strong { color: var(--text); }
  .cta { margin: 0 0 1.5rem; }
  .cta .btn { display: inline-flex; align-items: center; min-height: 48px; padding: 0 28px; text-decoration: none; }
  h2 { font-size: 1.15rem; margin: 0 0 12px; display: flex; align-items: baseline; gap: 10px; }
  h2 small { color: var(--muted); font-size: 0.85rem; font-weight: 400; }
  .team { display: grid; gap: 18px; margin-bottom: 28px; }
  .person { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 14px; }
  .phead { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 12px; margin-bottom: 10px; }
  .phead b { font-size: 1.05rem; }
  .phead .btn { min-height: 44px; display: inline-flex; align-items: center; text-decoration: none; }
  .works { list-style: none; margin: 0; padding: 0; display: grid; gap: 8px; grid-template-columns: repeat(auto-fill, minmax(7.5rem, 1fr)); }
  .works li { aspect-ratio: 1; border-radius: var(--radius-sm); overflow: hidden; background: var(--surface-2); }
  .works img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .grid { list-style: none; margin: 0; padding: 0; display: grid; gap: 14px; grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr)); }
  .pcard { display: flex; flex-direction: column; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-sm); overflow: hidden; }
  .pcard.out { opacity: 0.7; }
  .body { display: grid; gap: 2px; padding: 10px 12px 12px; }
  .body b { overflow-wrap: anywhere; }
  .price { font-weight: 600; font-variant-numeric: tabular-nums lining-nums; }
  .stock { font-size: 0.82rem; color: var(--muted); }
  .stock.ok { color: var(--ok); }
</style>
