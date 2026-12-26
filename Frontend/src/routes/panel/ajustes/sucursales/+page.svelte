<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import { planLimit, session } from '$lib/session.svelte.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  let branches = $state([]);
  // el plan fija cuántas sucursales activas caben: al llegar al tope no se ofrece crear ni reactivar
  const maxBranches = $derived(planLimit('max_branches'));
  const full = $derived(typeof maxBranches === 'number' && branches.filter((b) => b.active).length >= maxBranches);
  let error = $state('');
  let abierta = $state(null); // id o 'new'
  let form = $state({ name: '', address: '', phone: '' });

  const load = async () => (branches = await api('/api/branches'));
  onMount(() => {
    if (session.me.role !== 'admin') return goto('/panel');
    load().catch((e) => (error = e.message));
  });

  const BLANCO = { name: '', address: '', phone: '' };
  const llenar = (b) => (form = b ? { name: b.name, address: b.address, phone: b.phone } : { ...BLANCO });

  async function save(b) {
    await api(b ? `/api/branches/${b.id}` : '/api/branches', { method: b ? 'PATCH' : 'POST', body: form });
    await load();
  }
  async function toggle(b) {
    error = '';
    try {
      await api(`/api/branches/${b.id}`, { method: 'PATCH', body: { active: !b.active } });
    } catch (err) {
      error = err.message;
    }
    await load();
  }
  // con una sola sucursal y un plan que no admite más, su dirección ya se edita en «Dirección y teléfono»
  const visible = $derived((maxBranches ?? 1) > 1 || branches.length > 1);
</script>

{#snippet campos()}
  <label class="field">Nombre <input bind:value={form.name} required /></label>
  <label class="field">Dirección <input bind:value={form.address} maxlength="300" /></label>
  <label class="field">Teléfono <input type="tel" bind:value={form.phone} maxlength="30" /></label>
{/snippet}

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if visible}
  {#each branches as b (b.id)}
    <Ajuste title={b.name} value={b.active ? [b.address, b.phone].filter(Boolean).join(' · ') || 'Sin dirección' : 'Inactiva'} onsave={() => save(b)} bind:open={() => abierta === b.id, (v) => { if (v) { llenar(b); abierta = b.id; } else if (abierta === b.id) abierta = null; }}>
      {@render campos()}
      {#if b.active || !full}<button type="button" class="btn quiet der" onclick={() => toggle(b)}>{b.active ? 'Desactivar' : 'Activar'}</button>{/if}
    </Ajuste>
  {/each}
  {#if full}
    <Ajuste title="Más sucursales" value={`Tu plan ${planLimit('name')} incluye ${maxBranches}.`}>{#snippet control()}<a class="btn ghost sm" href="/panel/ajustes?s=suscripcion">Ver planes</a>{/snippet}</Ajuste>
  {:else}
    <Ajuste nuevo title="Agregar sucursal" action="Agregar" done="Sucursal agregada" onsave={() => save(null)} bind:open={() => abierta === 'new', (v) => { if (v) { llenar(null); abierta = 'new'; } else if (abierta === 'new') abierta = null; }}>{@render campos()}</Ajuste>
  {/if}
{/if}

<style>
  .der { float: right; }
</style>
