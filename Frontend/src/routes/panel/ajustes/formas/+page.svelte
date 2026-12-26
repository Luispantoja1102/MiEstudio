<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { PAY_METHODS, payMethodOn } from '$lib/pos/payMethods.js';
  import { toCents, toPesos } from '$lib/format.js';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import Surface from '$lib/ui/Surface.svelte';

  // Formas de pago que se ofrecen al cobrar. Lo apagado no sale en la ventana de cobro; las ventas ya hechas no cambian.
  let off = $state(null); // lo apagado; null mientras carga
  let error = $state('');
  let saved = $state(false);
  let busy = $state(false);

  // Cobro en dólares: el tipo de cambio de referencia se confirma cada vez que se abre la caja
  let usd = $state({ enabled: false, rate: '' });
  let usdSaved = $state(false);

  onMount(async () => {
    try {
      off = (await api('/api/pay-methods')).disabled;
      const u = await api('/api/usd');
      usd = { enabled: u.enabled, rate: u.rate_cents ? toPesos(u.rate_cents) : '' };
    } catch (e) {
      error = e.message;
    }
  });

  // siempre debe quedar al menos una de efectivo, tarjeta o transferencia
  const lastOne = (id) => id !== 'split' && PAY_METHODS.filter((m) => m.id !== 'split' && m.id !== id).every((m) => off.includes(m.id));
  const splitBlocked = $derived(off !== null && !payMethodOn('split', off.filter((x) => x !== 'split')));

  async function saveUsd(e) {
    e.preventDefault();
    error = '';
    usdSaved = false;
    const rate = toCents(usd.rate || '0');
    if (usd.enabled && !(rate >= 100 && rate <= 50000)) return (error = 'Escribe el tipo de cambio en pesos por dólar (entre 1 y 500).');
    busy = true;
    try {
      await api('/api/usd', { method: 'PUT', body: { enabled: usd.enabled, rate_cents: Number.isNaN(rate) ? 0 : rate } });
      usdSaved = true;
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function toggle(id) {
    error = '';
    saved = false;
    const next = off.includes(id) ? off.filter((x) => x !== id) : [...off, id];
    busy = true;
    try {
      await api('/api/pay-methods', { method: 'PUT', body: { disabled: next } });
      off = next;
      saved = true;
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
</script>

<PageHeader title="Formas de pago" description="Apaga las que no uses: dejan de salir al cobrar." />

{#if off === null}
  {#if error}<InlineNotice tone="danger" message={error} />{:else}<LoadingState />{/if}
{:else}
  <div class="stack">
    <Surface>
      <ul class="list">
        {#each PAY_METHODS as m (m.id)}
          {@const on = payMethodOn(m.id, off)}
          <li>
            <div class="info">
              <b>{m.label}</b>
              <small>{m.hint}</small>
            </div>
            <label class="sw">
              <input
                type="checkbox"
                role="switch"
                checked={!off.includes(m.id)}
                disabled={busy || (m.id !== 'split' && !off.includes(m.id) && lastOne(m.id)) || (m.id === 'split' && !on && !off.includes('split'))}
                aria-label="{off.includes(m.id) ? 'Encender' : 'Apagar'} {m.label}"
                onchange={() => toggle(m.id)}
              />
              <span class="state" class:on={!off.includes(m.id) && on}>{off.includes(m.id) ? 'Apagada' : on ? 'Encendida' : 'No disponible'}</span>
            </label>
          </li>
        {/each}
      </ul>
      {#if splitBlocked && !off.includes('split')}<p class="meta">Mixto no se ofrece mientras Efectivo o Tarjeta estén apagados.</p>{/if}
      <p class="meta">Siempre tiene que quedar al menos una forma de pago. Los reportes y el historial siguen mostrando las ventas que ya se hicieron con las que apagues.</p>
      {#if error}<InlineNotice tone="danger" message={error} />{/if}
      {#if saved}<InlineNotice tone="success" message="Guardado." />{/if}
    </Surface>

    <Surface title="Cobro en dólares" description="Recibe dólares en efectivo. Al abrir la caja confirmas el tipo de cambio del día; el cambio se da en pesos y el corte cuenta los dólares aparte.">
      <form class="usd" onsubmit={saveUsd}>
        <label class="sw">
          <input type="checkbox" role="switch" bind:checked={usd.enabled} disabled={busy} aria-label="Cobrar en dólares" />
          <span class="state" class:on={usd.enabled}>{usd.enabled ? 'Encendido' : 'Apagado'}</span>
        </label>
        <label class="field">Tipo de cambio de referencia (pesos por dólar)
          <input inputmode="decimal" bind:value={usd.rate} placeholder="Ej. 18.50" disabled={busy} />
        </label>
        <button class="btn" disabled={busy}>Guardar</button>
      </form>
      {#if usdSaved}<InlineNotice tone="success" message="Guardado." />{/if}
    </Surface>
  </div>
{/if}

<style>
  .stack { display: grid; gap: 16px; max-width: 680px; }
  .list { list-style: none; margin: 0 0 12px; padding: 0; display: grid; }
  li { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 0; border-bottom: 1px solid var(--border); min-height: 56px; }
  li:last-child { border-bottom: 0; }
  .info { display: grid; gap: 2px; min-width: 0; }
  .info small, .meta { color: var(--muted); }
  .meta { margin: 8px 0 0; font-size: 0.9rem; }
  .sw { display: flex; align-items: center; gap: 10px; cursor: pointer; min-height: 44px; flex: none; }
  .sw input { width: 20px; height: 20px; accent-color: var(--accent); margin: 0; }
  .state { color: var(--muted); font-size: 0.88rem; min-width: 5.5rem; }
  .state.on { color: var(--ok); }
  .usd { display: grid; gap: 12px; justify-items: start; margin-bottom: 8px; }
  .usd .field { width: 100%; }
</style>
