<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { formatDay, money } from '$lib/format.js';
  import Surface from '$lib/ui/Surface.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  // Vendedores (referidos): alta, nivel de comisión, liquidación y anulación de comisiones.
  let list = $state([]);
  let open = $state(null); // detalle del vendedor abierto
  let form = $state({ name: '', email: '', phone: '', code: '' });
  let error = $state('');
  let busy = $state(false);

  const pct = (bp) => `${bp / 100} %`;
  async function load() {
    try {
      list = await api('/api/platform/referrers');
    } catch (e) {
      error = e.message;
    }
  }
  onMount(load);

  async function act(fn) {
    error = '';
    busy = true;
    try {
      await fn();
      await load();
      if (open) open = await api('/api/platform/referrers/' + open.referrer.id);
    } catch (e) {
      error = e.message;
    }
    busy = false;
  }
  const create = (e) => (e.preventDefault(), act(async () => {
    await api('/api/platform/referrers', { method: 'POST', body: { ...form, code: form.code.trim() || undefined } });
    form = { name: '', email: '', phone: '', code: '' };
  }));
  const show = async (r) => (open = open?.referrer.id === r.id ? null : await api('/api/platform/referrers/' + r.id));
  const pay = async (r) => (await confirmar({ title: `¿Registrar el pago de ${money(r.pending_cents)} a ${r.name}?`, action: 'Registrar pago' })) && act(() => api(`/api/platform/referrers/${r.id}/payouts`, { method: 'POST', body: {} }));
  const toggle = (r) => act(() => api('/api/platform/referrers/' + r.id, { method: 'PATCH', body: { status: r.status === 'active' ? 'inactive' : 'active' } }));
  const voidIt = async (c) => {
    const reason = await confirmar({ title: '¿Anular esta comisión?', input: 'Motivo (por ejemplo, reembolso)', action: 'Anular', danger: true });
    if (reason !== null) act(() => api(`/api/platform/commissions/${c.id}/void`, { method: 'POST', body: { reason } }));
  };
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
<Surface title="Vendedores" description="Cada cobro de un negocio que traen paga comisión: 15 % y sube con las ventas cerradas (5 → 17 %, 10 → 19 %, 20 → 21 %, 35 → 23 %, 50 → 25 %).">
  <form class="add" onsubmit={create}>
    <input bind:value={form.name} placeholder="Nombre" required maxlength="80" aria-label="Nombre" />
    <input bind:value={form.email} type="email" placeholder="Correo" aria-label="Correo" />
    <input bind:value={form.phone} placeholder="Teléfono" aria-label="Teléfono" />
    <input bind:value={form.code} placeholder="Código (opcional)" maxlength="12" aria-label="Código" />
    <button class="btn sm" disabled={busy}>Agregar</button>
  </form>
  {#if list.length === 0}
    <p class="meta">Aún no hay vendedores.</p>
  {:else}
    <table>
      <thead><tr><th>Vendedor</th><th>Código</th><th>Ventas</th><th>Nivel</th><th class="r">Por pagar</th><th class="r">Pagado</th><th></th></tr></thead>
      <tbody>
        {#each list as r (r.id)}
          <tr class:off={r.status !== 'active'}>
            <td><button class="link" onclick={() => show(r)}>{r.name}</button></td>
            <td><code>{r.code}</code></td>
            <td>{r.closed_sales} cerradas / {r.businesses}</td>
            <td>{pct(r.rate_bp)}{#if r.next_tier} <span class="meta">(faltan {r.next_tier.missing} para {pct(r.next_tier.rate_bp)})</span>{/if}</td>
            <td class="r">{money(r.pending_cents)}</td>
            <td class="r">{money(r.paid_cents)}</td>
            <td class="r">
              <button class="btn sm" disabled={busy || r.pending_cents <= 0} onclick={() => pay(r)}>Pagar</button>
              <button class="btn ghost sm" disabled={busy} onclick={() => toggle(r)}>{r.status === 'active' ? 'Desactivar' : 'Activar'}</button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</Surface>

{#if open}
  <Surface title="Comisiones de {open.referrer.name}" description="Enlace para sus clientes: {location.origin}/registro?ref={open.referrer.code}" padding="flush">
    {#if open.commissions.length === 0}
      <p class="meta pad">Aún no hay comisiones.</p>
    {:else}
      <table>
        <thead><tr><th>Fecha</th><th>Negocio</th><th class="r">Cobro</th><th>Tasa</th><th class="r">Comisión</th><th>Estado</th><th></th></tr></thead>
        <tbody>
          {#each open.commissions as c (c.id)}
            <tr class:off={c.status === 'void'}>
              <td>{formatDay(c.created_at)}</td><td>{c.business_name}</td><td class="r">{money(c.amount_cents)}</td><td>{pct(c.rate_bp)}</td>
              <td class="r">{money(c.commission_cents)}</td>
              <td>{{ pending: 'Pendiente', paid: 'Pagada', void: 'Anulada' }[c.status]}{c.void_reason ? ` · ${c.void_reason}` : ''}</td>
              <td class="r">{#if c.status === 'pending'}<button class="btn ghost sm" disabled={busy} onclick={() => voidIt(c)}>Anular</button>{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </Surface>
{/if}

<style>
  .add { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 8px; margin-bottom: 16px; }
  .meta { color: var(--muted); }
  .pad { padding: 16px 24px; }
  table { width: 100%; border-collapse: collapse; }
  th, td { padding: 10px 12px; text-align: left; border-top: 1px solid var(--border); }
  .r { text-align: right; }
  .off { opacity: 0.55; }
  .link { background: none; border: 0; padding: 0; font: inherit; font-weight: 600; color: var(--accent); cursor: pointer; }
  @media (max-width: 720px) { table { display: block; overflow-x: auto; } }
</style>
