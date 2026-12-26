<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { avisar } from '$lib/avisos.svelte.js';
  import { PAY_METHODS, payMethodOn } from '$lib/pos/payMethods.js';
  import { toCents, toPesos } from '$lib/format.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';

  // Formas de pago que se ofrecen al cobrar. Lo apagado no sale en la ventana de cobro; las ventas ya hechas no cambian.
  let off = $state(null); // lo apagado; null mientras carga
  let error = $state('');
  let busy = $state(false);

  // Cobro en dólares: el tipo de cambio de referencia se confirma cada vez que se abre la caja
  let usd = $state({ enabled: false, rate: '' });
  let usdBase = null;

  onMount(async () => {
    try {
      off = (await api('/api/pay-methods')).disabled;
      const u = await api('/api/usd');
      usd = { enabled: u.enabled, rate: u.rate_cents ? toPesos(u.rate_cents) : '' };
      usdBase = { ...usd };
    } catch (e) {
      error = e.message;
    }
  });

  // siempre debe quedar al menos una de efectivo, tarjeta o transferencia
  const lastOne = (id) => id !== 'split' && PAY_METHODS.filter((m) => m.id !== 'split' && m.id !== id).every((m) => off.includes(m.id));
  const splitBlocked = $derived(off !== null && !payMethodOn('split', off.filter((x) => x !== 'split')));

  async function saveUsd() {
    const rate = toCents(usd.rate || '0');
    if (usd.enabled && !(rate >= 100 && rate <= 50000)) throw new Error('Escribe el tipo de cambio en pesos por dólar (entre 1 y 500).');
    await api('/api/usd', { method: 'PUT', body: { enabled: usd.enabled, rate_cents: Number.isNaN(rate) ? 0 : rate } });
    usdBase = { ...usd };
  }

  async function toggle(id) {
    error = '';
    const next = off.includes(id) ? off.filter((x) => x !== id) : [...off, id];
    busy = true;
    try {
      await api('/api/pay-methods', { method: 'PUT', body: { disabled: next } });
      off = next;
      avisar('Cambios guardados');
    } catch (e) {
      off = [...off];
      avisar(e.message, 'danger');
    } finally {
      busy = false;
    }
  }
  const activas = $derived(off === null ? '' : new Intl.ListFormat('es').format(PAY_METHODS.filter((m) => payMethodOn(m.id, off)).map((m, i) => (i ? m.label.toLowerCase() : m.label))));
</script>

{#if off === null}
  {#if error}<InlineNotice tone="danger" message={error} />{:else}<LoadingState />{/if}
{:else}
  <Ajuste id="formas" title="Formas de pago" value={activas}>
    {#each PAY_METHODS as m (m.id)}
      {@const on = !off.includes(m.id)}
      <label class="interruptor"><span><b>{m.label}</b><small>{m.id !== 'split' && on && lastOne(m.id) ? 'Debe quedar al menos una encendida.' : m.hint}</small></span>
        <input type="checkbox" role="switch" checked={on} aria-label={m.label} disabled={busy || (m.id !== 'split' && on && lastOne(m.id)) || (m.id === 'split' && splitBlocked && !on)} onchange={() => toggle(m.id)} /></label>
    {/each}
  </Ajuste>
  <Ajuste title="Cobro en dólares" value={usd.enabled ? `A ${usd.rate} pesos por dólar` : 'Apagado'} onsave={saveUsd} onreset={() => usdBase && (usd = { ...usdBase })}>
    <label class="interruptor"><span><b>Recibir dólares en efectivo</b><small>El cambio se da en pesos y el corte los cuenta aparte.</small></span><input type="checkbox" role="switch" bind:checked={usd.enabled} /></label>
    {#if usd.enabled}<label class="field">Pesos por dólar <input inputmode="decimal" bind:value={usd.rate} placeholder="Ej. 18.50" /><span class="hint">Lo confirmas cada día al abrir la caja.</span></label>{:else}<p></p>{/if}
  </Ajuste>
{/if}
