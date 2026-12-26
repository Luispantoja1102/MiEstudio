<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { KINDS, zoneClock } from '$lib/format.js';
  import { loadSession, planLimit } from '$lib/session.svelte.js';
  import { ZONES } from '$lib/zones.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  // Datos del negocio: nombre, giro, zona horaria y, cuando el plan es de una sola sucursal, la dirección y el teléfono de esa sucursal.

  let form = $state(null);
  let startTz = $state('');
  let branch = $state(null); // la única sucursal, solo si el negocio no tiene más
  let error = $state('');
  let base = null; // lo guardado: se recupera al cerrar sin guardar

  const solo = $derived(branch !== null && (planLimit('max_branches') ?? 1) <= 1);

  onMount(async () => {
    try {
      const [b, list] = await Promise.all([api('/api/business'), api('/api/branches')]);
      startTz = b.timezone;
      form = { name: b.name, kind: b.kind, timezone: b.timezone, address: '', phone: '' };
      if (list.length === 1) {
        branch = list[0];
        form.address = list[0].address ?? '';
        form.phone = list[0].phone ?? '';
      }
      base = { ...form };
    } catch (e) {
      error = e.message;
    }
  });

  const zones = $derived(form && !ZONES.some(([z]) => z === form.timezone) ? [[form.timezone, form.timezone], ...ZONES] : ZONES);

  const clock = $derived(form ? zoneClock(form.timezone) : '');

  async function save() {
    await api('/api/business', { method: 'PUT', body: { name: form.name, kind: form.kind, timezone: form.timezone } });
    if (solo) await api(`/api/branches/${branch.id}`, { method: 'PATCH', body: { address: form.address, phone: form.phone } });
    startTz = form.timezone;
    base = { ...form };
    await loadSession(); // el nombre del negocio se muestra arriba
  }
  const reset = () => (form = { ...base });
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}

{#if form}
  <Ajuste title="Nombre y giro" value={`${form.name} · ${KINDS[form.kind]}`} onsave={save} onreset={reset}>
    <div class="form-grid">
      <label class="field">Nombre del negocio <input bind:value={form.name} required maxlength="120" /></label>
      <label class="field">Giro
        <select bind:value={form.kind}>{#each Object.entries(KINDS) as [v, l]}<option value={v}>{l}</option>{/each}</select>
      </label>
    </div>
  </Ajuste>
  {#if solo}
    <Ajuste title="Dirección y teléfono" value={[form.address, form.phone].filter(Boolean).join(' · ') || 'Sin capturar'} onsave={save} onreset={reset}>
      <label class="field">Dirección <input bind:value={form.address} maxlength="300" placeholder="Calle, número y colonia" /><span class="hint">La ven tus clientes al reservar y en el aviso de privacidad.</span></label>
      <label class="field">Teléfono <input type="tel" inputmode="tel" bind:value={form.phone} maxlength="30" placeholder="664 123 4567" /></label>
    </Ajuste>
  {/if}
  <Ajuste title="Zona horaria" value={`${zones.find(([z]) => z === form.timezone)?.[1] ?? form.timezone}${clock ? `, son las ${clock}` : ''}`} onsave={save} onreset={reset}>
    <label class="field">Zona horaria
      <select bind:value={form.timezone}>{#each zones as [v, l]}<option value={v}>{l}</option>{/each}</select>
      <span class="hint">{#if clock}Ahí son las <b>{clock}</b>. {/if}Define a qué hora empieza cada día en tu agenda y tu caja.</span>
    </label>
    {#if form.timezone !== startTz}<p class="ayuda">Las citas y los horarios de trabajo se leerán en la nueva zona. Revisa tu agenda después de guardar.</p>{/if}
  </Ajuste>
{/if}
