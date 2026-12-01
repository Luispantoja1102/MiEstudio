<script>
  import { api } from '$lib/api.js';
  import { formatDay, money } from '$lib/format.js';
  import Surface from '$lib/ui/Surface.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import MetricCard from '$lib/ui/MetricCard.svelte';

  // Cobros del mes y la parte de cada socio. `month` = AAAA-MM.
  let { month } = $props();

  let partners = $state(3);
  let data = $state(null);
  let error = $state('');

  const qs = $derived(`?month=${month}&partners=${partners}`);

  $effect(() => {
    const url = '/api/platform/income' + qs;
    api(url).then((d) => ((data = d), (error = ''))).catch((e) => (error = e.message));
  });
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if data}
  <div class="grid">
    <MetricCard label="Cobrado" value={money(data.collected_cents)} hint="{data.count} cobros (Mercado Pago o a mano)" />
    <MetricCard label="Gastos" value={money(data.expenses_cents)} />
    <MetricCard label="Comisiones de vendedores" value={money(data.commissions.total_cents)} hint="{money(data.commissions.pending_cents)} por pagar" />
    <MetricCard label="Utilidad a repartir" value={money(data.profit_cents)} />
  </div>
  <Surface title="Parte de cada socio" description="Partes iguales de lo cobrado y de la utilidad, después de gastos y comisiones.">
    <label class="field n">Socios
      <input type="number" min="1" max="20" bind:value={partners} />
    </label>
    <p><b>{money(data.per_partner_cents)}</b> de lo cobrado · <b>{money(data.profit_per_partner_cents)}</b> de la utilidad</p>
    <a class="btn ghost sm" href="/api/platform/income{qs}&format=csv" download>Descargar CSV</a>
  </Surface>
  <Surface title="Cobros del mes" padding="flush">
    {#if data.payments.length === 0}
      <p class="empty">Aún no hay cobros este mes.</p>
    {:else}
      <table>
        <thead><tr><th>Fecha</th><th>Negocio</th><th>Origen</th><th class="r">Monto</th></tr></thead>
        <tbody>
          {#each data.payments as p (p.id)}
            <tr><td>{formatDay(p.at)}</td><td>{p.business_name}</td><td>{p.source === 'mercado_pago' ? 'Mercado Pago' : 'A mano'}</td><td class="r">{money(p.amount_cents)}</td></tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </Surface>
{/if}

<style>
  .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr)); gap: 12px; margin-bottom: 16px; }
  .n { max-width: 120px; }
  .empty { padding: 16px 24px; color: var(--muted); }
  table { width: 100%; border-collapse: collapse; }
  th, td { padding: 10px 24px; text-align: left; border-top: 1px solid var(--border); }
  .r { text-align: right; }
</style>
