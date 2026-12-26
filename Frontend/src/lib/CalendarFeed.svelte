<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import Ajuste from '$lib/Ajuste.svelte';

  // Calendario privado: tus citas aparecen en Google Calendar (u otro calendario) al suscribirte a esta dirección.
  // Es de un solo sentido: Barbella publica tus citas y nunca lee tu calendario.
  let feed = $state({ enabled: false, show_names: false, path: '' });
  let error = $state('');
  let busy = $state(false);
  let copied = $state(false);

  const url = $derived(feed.path ? location.origin + feed.path : '');
  const local = typeof location !== 'undefined' && ['localhost', '127.0.0.1'].includes(location.hostname);

  onMount(() => api('/api/me/calendar').then((f) => (feed = f)).catch((e) => (error = e.message)));

  async function send(action, show_names = feed.show_names) {
    error = '';
    busy = true;
    try {
      feed = await api('/api/me/calendar', { method: 'POST', body: { action, show_names } });
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
  async function rotate() {
    if (await confirmar({ title: '¿Cambiar la dirección?', text: 'La que ya agregaste a tu calendario dejará de funcionar y tendrás que agregar la nueva.', action: 'Cambiar' })) await send('rotate');
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      error = 'No se pudo copiar. Selecciona la dirección y cópiala a mano.';
    }
  }
</script>

<Ajuste title="Citas en Google Calendar" value={feed.enabled ? 'Encendido' : 'Apagado'}>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if !feed.enabled}
    <p class="ayuda">Mira tus citas junto con el resto de tu día. Barbella nunca lee tu calendario.</p>
    <button class="btn" disabled={busy} onclick={() => send('enable', false)}>{busy ? 'Activando…' : 'Activar'}</button>
  {:else}
    <label class="field">Dirección de tu calendario
      <span class="row"><input readonly value={url} onfocus={(e) => e.currentTarget.select()} aria-label="Dirección de tu calendario" /><button type="button" class="btn ghost" onclick={copy}>{copied ? 'Copiada' : 'Copiar'}</button></span>
      <span class="hint">Cópiala y pégala en <a href="https://calendar.google.com/calendar/u/0/r/settings/addbyurl" target="_blank" rel="noopener">Google Calendar → Desde URL</a>. Google puede tardar unas horas en mostrar cambios.</span>
    </label>
    {#if local}<p class="ayuda">En un servidor local Google no puede leer esta dirección.</p>{/if}
    <label class="interruptor"><span><b>Mostrar nombre y teléfono del cliente</b><small>Enciéndelo solo si tu calendario es privado.</small></span><input type="checkbox" role="switch" checked={feed.show_names} disabled={busy} onchange={(e) => send('enable', e.currentTarget.checked)} /></label>
    <div class="form-actions">
      <button class="btn ghost" disabled={busy} onclick={rotate}>Cambiar dirección</button>
      <button class="btn quiet" disabled={busy} onclick={() => send('disable')}>Apagar</button>
    </div>
  {/if}
</Ajuste>

<style>
  .row { display: flex; gap: 8px; align-items: center; margin-top: 0.4rem; }
  .row input { flex: 1; min-width: 0; margin: 0; }
</style>
