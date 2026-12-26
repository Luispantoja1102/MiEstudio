<script>
  import { onMount } from 'svelte';
  import Stamps from '$lib/loyalty/Stamps.svelte';
  import { api } from '$lib/api.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  // Tarjeta de lealtad: el negocio la activa, elige cuántas visitas pide y cuál es el premio.
  let form = $state({ enabled: false, visits_required: 10, reward: '' });
  let loading = $state(true);
  let base = null;
  let error = $state('');

  onMount(async () => {
    try {
      form = await api('/api/loyalty');
      base = { ...form };
    } catch (e) {
      error = e.message;
    }
    loading = false;
  });

  async function save() {
    form = await api('/api/loyalty', { method: 'PUT', body: { ...form, visits_required: Number(form.visits_required) } });
    base = { ...form };
  }
  const required = $derived(Math.min(50, Math.max(2, Number(form.visits_required) || 2)));
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if !loading}
  <Ajuste id="fidelidad" title="Tarjeta de lealtad" value={form.enabled ? `A las ${required} visitas: ${form.reward}` : 'Apagada'} onsave={save} onreset={() => base && (form = { ...base })}>
    <label class="interruptor"><span><b>Dar un sello por visita</b><small>Se suma al cobrar un servicio con el cliente en el ticket. El premio se canjea en su ficha.</small></span><input type="checkbox" role="switch" bind:checked={form.enabled} /></label>
    <div class="form-grid">
      <label class="field">Visitas para el premio <input type="number" min="2" max="50" step="1" bind:value={form.visits_required} required /></label>
      <label class="field">Premio <input bind:value={form.reward} maxlength="80" placeholder="Ej. Un corte gratis" required={form.enabled} /></label>
    </div>
    <div class="vista" aria-label="Así se ve la tarjeta"><Stamps {required} stamps={Math.min(3, required - 1)} /></div>
  </Ajuste>
{/if}

<style>
  .vista { margin-bottom: 20px; }
</style>
