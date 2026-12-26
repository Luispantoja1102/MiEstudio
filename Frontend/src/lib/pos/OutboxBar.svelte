<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { net, flush, retryProblem, discardProblem } from '$lib/offline.svelte.js';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import { money } from '$lib/format.js';
</script>

{#if net.offline || net.pending.length || net.problems.length}
  <div class="bar">
    {#if net.offline}
      <InlineNotice tone="warning">
        Sin conexión. Puedes seguir cobrando en efectivo; las ventas se envían solas cuando vuelva el internet.
      </InlineNotice>
    {/if}
    {#if net.pending.length}
      <InlineNotice tone="info">
        {net.pending.length === 1 ? '1 venta guardada' : `${net.pending.length} ventas guardadas`} en este equipo, pendiente{net.pending.length === 1 ? '' : 's'} de enviar.
        {#snippet actions()}
          {#if !net.offline}<button type="button" class="btn ghost sm" disabled={net.busy} onclick={flush}>{net.busy ? 'Enviando…' : 'Enviar ahora'}</button>{/if}
        {/snippet}
      </InlineNotice>
    {/if}
    {#each net.problems as p (p.id)}
      <InlineNotice tone="danger">
        La venta de {money(p.total_cents)} hecha a las {new Date(p.at).toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit' })} no se pudo registrar: {p.error}.
        {#snippet actions()}
          <button type="button" class="btn ghost sm" onclick={() => retryProblem(p.id)}>Reintentar</button>
          <button type="button" class="btn ghost sm" onclick={async () => (await confirmar({ title: '¿Descartar esta venta?', text: 'No se registrará en el sistema.', action: 'Descartar', danger: true })) && discardProblem(p.id)}>Descartar</button>
        {/snippet}
      </InlineNotice>
    {/each}
  </div>
{/if}

<style>
  .bar { display: grid; gap: 8px; margin-bottom: 1rem; }
</style>
