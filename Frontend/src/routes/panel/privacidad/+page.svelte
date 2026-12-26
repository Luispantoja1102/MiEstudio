<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import { formatDay, plural } from '$lib/format.js';
  import { session } from '$lib/session.svelte.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  let items = $state([]);
  let slug = $state('');
  let error = $state('');
  let loading = $state(true);
  let open = $state(null); // id de la solicitud que se está resolviendo
  let resolution = $state('');
  let busy = $state(false);

  const STATUS = { received: 'Recibida', in_progress: 'En proceso', resolved: 'Resuelta', rejected: 'Rechazada' };

  async function load() {
    items = await api('/api/arco');
  }
  onMount(async () => {
    if (session.me.role !== 'admin') return goto('/panel');
    try {
      const [, b] = await Promise.all([load(), api('/api/booking/settings')]);
      slug = b.slug;
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  async function patch(id, body) {
    error = '';
    busy = true;
    try {
      await api(`/api/arco/${id}`, { method: 'PATCH', body });
      open = null;
      resolution = '';
      await load();
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
  function toggle(x) {
    open = open === x.id ? null : x.id;
    resolution = '';
  }
  const pending = $derived(items.filter((x) => x.status === 'received' || x.status === 'in_progress'));
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if !loading}
  <Ajuste id="privacidad" title="Solicitudes de datos" value={pending.length ? `${plural(pending.length, 'pendiente', 'pendientes')}, la primera vence el ${formatDay(pending.map((x) => x.due_at).sort()[0])}` : 'Ninguna pendiente'}>
    <p class="ayuda">Tus clientes pueden pedir ver, corregir o borrar sus datos. Tienes 20 días hábiles para responder; para entregarlos o borrarlos, abre su ficha en <a href="/panel/clientes">Clientes</a>.</p>
    <ul>
      {#each items as x (x.id)}
        {@const viva = x.status === 'received' || x.status === 'in_progress'}
        <li>
          <b>{x.requester}: {x.kind_label.toLowerCase()}</b>
          <small class:tarde={x.overdue}>{viva ? `${STATUS[x.status]}, ${x.overdue ? 'venció' : 'vence'} el ${formatDay(x.due_at)}` : STATUS[x.status]} · {[x.email, x.phone].filter(Boolean).join(' · ')}</small>
          <p>{x.detail}</p>
          {#if x.resolution}<p class="resp">Respuesta: {x.resolution}</p>{/if}
          {#if viva && open !== x.id}
            <div class="form-actions"><button class="btn ghost sm" onclick={() => toggle(x)}>Responder</button>{#if x.status === 'received'}<button class="btn quiet sm" disabled={busy} onclick={() => patch(x.id, { status: 'in_progress' })}>Marcar en proceso</button>{/if}</div>
          {:else if viva}
            <label class="field">Respuesta para la persona <textarea bind:value={resolution} maxlength="2000" rows="4" placeholder="Ej. Borramos tus datos el…"></textarea></label>
            <div class="form-actions">
              <button class="btn sm" disabled={busy || resolution.trim().length < 3} onclick={() => patch(x.id, { status: 'resolved', resolution })}>Marcar resuelta</button>
              <button class="btn ghost sm" disabled={busy || resolution.trim().length < 3} onclick={() => patch(x.id, { status: 'rejected', resolution })}>Rechazar con motivo</button>
              <button class="btn quiet sm" onclick={() => toggle(x)}>Cancelar</button>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  </Ajuste>
  {#if slug}
    <Ajuste title="Aviso de privacidad" value="Lo ven tus clientes al reservar">
      {#snippet control()}<a class="btn ghost sm" href="/aviso/{slug}" target="_blank" rel="noopener">Abrir</a>{/snippet}
    </Ajuste>
    <Ajuste title="Formulario de datos" value="Aquí piden ver o borrar sus datos">
      {#snippet control()}<a class="btn ghost sm" href="/arco/{slug}" target="_blank" rel="noopener">Abrir</a>{/snippet}
    </Ajuste>
  {/if}
{/if}

<style>
  ul { list-style: none; margin: 0; padding: 0; }
  li { padding: 16px 0; border-top: 1px solid var(--border); }
  li b { display: block; }
  li small { color: var(--muted); font-size: 0.875rem; overflow-wrap: anywhere; }
  li p { margin: 6px 0 10px; white-space: pre-wrap; overflow-wrap: anywhere; }
  .resp { color: var(--muted); }
  .tarde { color: var(--danger); font-weight: 600; }
</style>
