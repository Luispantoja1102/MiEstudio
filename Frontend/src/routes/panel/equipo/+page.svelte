<script>
  import { avisar, confirmar } from '$lib/avisos.svelte.js';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import HoursEditor from '$lib/HoursEditor.svelte';
  import WorkPhotos from '$lib/WorkPhotos.svelte';
  import Ajuste from '$lib/Ajuste.svelte';
  import Avatar from '$lib/Avatar.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import { api } from '$lib/api.js';
  import { ROLES, cleanUsername } from '$lib/format.js';
  import { hasPos, planLimit, session } from '$lib/session.svelte.js';

  let team = $state([]);
  let branches = $state([]);
  let hoursFor = $state(null); // id de la persona cuyo horario se edita
  let worksFor = $state(null); // id de la persona cuyas fotos de trabajos se editan
  let loading = $state(true);
  let error = $state('');
  let form = $state(blank());
  // el plan fija cuántas personas caben en la agenda (null = sin tope): al llegar al tope no se suman más
  const maxStaff = $derived(planLimit('max_staff'));
  const staffFull = $derived(typeof maxStaff === 'number' && team.filter((m) => m.active && m.bookable).length >= maxStaff);
  const pos = $derived(hasPos());

  function blank() {
    return { name: '', email: '', username: '', password: '', role: 'staff', bookable: true, commission_pct: 0 };
  }

  async function load() {
    team = await api('/api/team');
    branches = (await api('/api/branches')).filter((b) => b.active);
    loading = false;
  }

  onMount(() => {
    if (session.me.role !== 'admin') return goto('/panel');
    load().catch((e) => ((error = e.message), (loading = false)));
  });

  async function add() {
    await api('/api/team', { method: 'POST', body: { ...form, username: form.username || undefined, bookable: form.bookable && !staffFull, commission_pct: Number(form.commission_pct) } });
    form = blank();
    await load();
  }
  const resumen = (m) =>
    m.active ? [ROLES[m.role], m.bookable && 'atiende citas', pos && m.commission_pct > 0 && `${m.commission_pct} % de comisión`].filter(Boolean).join(', ') : 'Sin acceso';

  async function patch(member, changes) {
    error = '';
    try {
      await api(`/api/team/${member.id}`, { method: 'PATCH', body: changes });
      await load();
      avisar('Cambios guardados');
    } catch (err) {
      error = err.message;
      await load();
    }
  }

  async function resetTwoFactor(m) {
    if (!(await confirmar({ title: `¿Quitar la verificación en dos pasos a ${m.name}?`, text: 'Úsalo si perdió su teléfono. Tendrá que volver a iniciar sesión.', action: 'Quitar' }))) return;
    error = '';
    try {
      await api(`/api/team/${m.id}/2fa/reset`, { method: 'POST' });
      await load();
    } catch (err) {
      error = err.message;
    }
  }
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if loading}
  <LoadingState />
{:else}
  {#each team as m (m.id)}
    {@const me = m.id === session.me.id}
    <Ajuste title={me ? `${m.name} (tú)` : m.name} value={resumen(m)} onreset={() => ((hoursFor = null), (worksFor = null))}>
      {#snippet lead()}<Avatar name={m.name} size="2.5rem" />{/snippet}
      <p class="ayuda">Entra con {m.email}{m.username ? ` o ${m.username}` : ''}</p>
      <div class="form-grid">
        <label class="field">Rol
          <select value={m.role} disabled={me} onchange={(e) => patch(m, { role: e.currentTarget.value })}>
            {#each Object.entries(ROLES) as [value, label]}<option {value}>{label}</option>{/each}
          </select>
        </label>
        {#if pos}
          <label class="field">Comisión (%)
            <input type="number" inputmode="decimal" min="0" max="100" step="0.5" value={m.commission_pct} onchange={(e) => patch(m, { commission_pct: Number(e.currentTarget.value) })} />
          </label>
        {/if}
      </div>
      <label class="interruptor"><span><b>Atiende citas</b><small>{!m.bookable && staffFull ? `Tu plan permite ${maxStaff} en la agenda.` : 'Aparece en la agenda y en tus reservas.'}</small></span>
        <input type="checkbox" role="switch" checked={m.bookable} disabled={!m.bookable && staffFull} onchange={(e) => patch(m, { bookable: e.currentTarget.checked })} /></label>
      <div class="form-actions">
        {#if m.bookable && m.active}
          <button class="btn ghost sm" aria-expanded={hoursFor === m.id} onclick={() => ((worksFor = null), (hoursFor = hoursFor === m.id ? null : m.id))}>Horario</button>
          {#if planLimit('catalog') !== false}<button class="btn ghost sm" aria-expanded={worksFor === m.id} onclick={() => ((hoursFor = null), (worksFor = worksFor === m.id ? null : m.id))}>Fotos de trabajos</button>{/if}
        {/if}
        {#if m.two_factor && !me}<button class="btn quiet sm" onclick={() => resetTwoFactor(m)}>Quitar 2 pasos</button>{/if}
        {#if !me && (m.active || !m.bookable || !staffFull)}<button class="btn quiet sm" onclick={() => patch(m, { active: !m.active })}>{m.active ? 'Quitar acceso' : 'Devolver acceso'}</button>{/if}
      </div>
      {#if hoursFor === m.id}<HoursEditor member={m} {branches} />{/if}
      {#if worksFor === m.id}<div class="fotos"><WorkPhotos userId={m.id} /></div>{/if}
    </Ajuste>
  {/each}

  <Ajuste nuevo title="Agregar persona" action="Agregar" done="Persona agregada" onsave={add}>
    <div class="form-grid">
      <label class="field">Nombre <input bind:value={form.name} required /></label>
      <label class="field">Correo <input type="email" bind:value={form.email} required autocapitalize="none" spellcheck="false" /></label>
      <label class="field">Contraseña inicial
        <input type="password" bind:value={form.password} minlength="8" maxlength="72" autocomplete="new-password" required />
        <span class="hint">Mínimo 8 caracteres. Podrá cambiarla.</span>
      </label>
      <label class="field">Usuario (opcional)
        <input value={form.username} oninput={(e) => (form.username = cleanUsername(e.currentTarget.value))} maxlength="30" placeholder="Se genera desde el correo" autocomplete="off" autocapitalize="none" autocorrect="off" spellcheck="false" />
      </label>
      <label class="field">Rol
        <select bind:value={form.role}>{#each Object.entries(ROLES) as [value, label]}<option {value}>{label}</option>{/each}</select>
      </label>
      {#if pos}<label class="field">Comisión (%) <input type="number" min="0" max="100" step="0.5" bind:value={form.commission_pct} /></label>{/if}
    </div>
    <label class="interruptor"><span><b>Atiende citas</b>{#if staffFull}<small>Tu plan {planLimit('name')} permite {maxStaff} en la agenda. <a href="/panel/ajustes?s=suscripcion">Ver planes</a></small>{/if}</span>
      <input type="checkbox" role="switch" checked={form.bookable && !staffFull} disabled={staffFull} onchange={(e) => (form.bookable = e.currentTarget.checked)} /></label>
    <p></p>
  </Ajuste>
{/if}

<style>
  .fotos { margin-top: 20px; }
</style>
