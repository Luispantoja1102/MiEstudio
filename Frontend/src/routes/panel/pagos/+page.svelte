<script>
  import { avisar, confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import { branches, loadBranches } from '$lib/branch.svelte.js';
  import { planLimit, session } from '$lib/session.svelte.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  let status = $state(null);
  let terminals = $state([]);
  let choice = $state({}); // branch_id -> terminal_id
  let error = $state('');
  let busy = $state(false);

  async function load() {
    status = await api('/api/payments/mercadopago');
    choice = Object.fromEntries(status.terminals.map((t) => [t.branch_id, t.terminal_id]));
    terminals = status.connected ? await api('/api/payments/mercadopago/terminals').catch((e) => ((error = e.message), [])) : [];
  }

  const REASONS = {
    cancelled: 'Cancelaste la conexión con Mercado Pago.',
    state: 'El enlace de conexión caducó o no es válido. Inténtalo de nuevo.',
    oauth_failed: 'Mercado Pago no aceptó la autorización. Inténtalo de nuevo.',
    unknown: 'No pudimos terminar la conexión. Inténtalo de nuevo.'
  };

  onMount(async () => {
    if (session.me.role !== 'admin') return goto('/panel');
    // resultado del regreso desde Mercado Pago (?mp=ok | ?mp=error&reason=…)
    const back = new URLSearchParams(location.search);
    if (back.get('mp') === 'ok') avisar('Cuenta de Mercado Pago conectada');
    if (back.get('mp') === 'error') error = REASONS[back.get('reason')] ?? REASONS.unknown;
    if (back.has('mp')) history.replaceState(null, '', '?s=pagos');
    try {
      await loadBranches();
      await load();
    } catch (e) {
      error = e.message;
    }
  });

  // lleva al dueño a autorizar la conexión en Mercado Pago
  async function connectOAuth() {
    error = '';
    busy = true;
    try {
      const { url } = await api('/api/payments/mercadopago/connect');
      window.location.href = url;
    } catch (e) {
      error = e.message;
      busy = false;
    }
  }

  async function run(fn, ok) {
    error = '';
    busy = true;
    try {
      await fn();
      avisar(ok);
      await load();
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }

  const register = (b) => run(() => api('/api/payments/mercadopago/terminals', { method: 'PUT', body: { branch_id: b.id, terminal_id: choice[b.id] } }), `Terminal registrada en ${b.name}.`);
  const disconnect = async () => (await confirmar({ title: '¿Desconectar Mercado Pago?', text: 'Dejarás de poder cobrar con la terminal.', action: 'Desconectar', danger: true })) && run(() => api('/api/payments/mercadopago', { method: 'DELETE' }), 'Cuenta desconectada.');
  const labelOf = (id) => status?.terminals.find((t) => t.branch_id === id)?.label;
  const puede = $derived(status?.enabled && (status.connected || status.oauth_available));
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if status}
  {#if !puede}
    <Ajuste title="Mercado Pago" value="No disponible todavía en la plataforma" />
  {:else}
    <Ajuste id="pagos" title="Mercado Pago" value={status.connected ? 'Cuenta conectada' : 'Sin conectar'}>
      {#if status.connected}
        <div class="form-actions">
          {#if status.oauth_available}<button class="btn ghost" onclick={connectOAuth} disabled={busy}>Volver a conectar</button>{/if}
          <button class="btn quiet" onclick={disconnect} disabled={busy}>Desconectar</button>
        </div>
      {:else}
        <p class="ayuda">Cobra anticipos y con tu terminal. Mercado Pago te pedirá autorizar a Barbella; nunca vemos tu contraseña.</p>
        <button class="btn" onclick={connectOAuth} disabled={busy}>{busy ? 'Abriendo…' : 'Conectar con Mercado Pago'}</button>
      {/if}
    </Ajuste>
  {/if}
  {#if status.connected && planLimit('terminal') !== false}
    <Ajuste title="Terminal de cobro" value={branches.list.map((b) => labelOf(b.id)).filter(Boolean).join(', ') || 'Sin terminal'}>
      {#if terminals.length === 0}<p class="ayuda">No encontramos terminales en tu cuenta de Mercado Pago.</p>{:else}<p class="ayuda">Al registrarla, la terminal solo cobra lo que envía Barbella.</p>{/if}
      {#each branches.list as b (b.id)}
        <div class="term">
          <label class="field">{b.name}
            <select bind:value={choice[b.id]}><option value={undefined}>Elige una terminal</option>{#each terminals as t (t.id)}<option value={t.id}>{t.external_pos_id || t.id}</option>{/each}</select>
          </label>
          <button class="btn ghost" disabled={!choice[b.id] || busy} onclick={() => register(b)}>Registrar</button>
        </div>
      {/each}
    </Ajuste>
  {/if}
{/if}

<style>
  .term { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: 12px; margin-bottom: 16px; }
  .term .field { margin: 0; }
</style>
