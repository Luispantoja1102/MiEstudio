<script>
  import { api } from '$lib/api.js';
  import { fmtTime, minutesOfDay } from '$lib/time.js';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';

  // Horarios libres de un servicio en un día, por parte del día. Sin persona elegida, cada hora muestra a quién le tocaría:
  // preferStaff si está libre y, si no, la primera persona disponible.
  // prefer: hora "HH:MM" que se elige sola cuando está libre (viene de un clic en la agenda).
  let { branchId, serviceId, date, staffId = '', tz, selected = null, onpick, preferStaff = null, prefer = '' } = $props();

  let staff = $state([]);
  let loading = $state(false);
  let error = $state('');
  let taken = $state(false); // la hora sugerida no está libre para este servicio
  let seq = 0;

  $effect(() => {
    const params = new URLSearchParams({ service_id: serviceId, branch_id: branchId, date });
    if (staffId) params.set('staff_id', staffId);
    if (!serviceId || !branchId || !date) {
      staff = [];
      return;
    }
    const mine = ++seq;
    loading = true;
    error = '';
    taken = false;
    api('/api/agenda/slots?' + params)
      .then((r) => {
        if (mine !== seq) return;
        staff = r.staff;
        if (!prefer) return;
        const hit = slots.find((s) => fmtTime(s.iso, tz) === prefer);
        if (hit) onpick(hit.pick);
        else taken = true;
      })
      .catch((e) => mine === seq && ((error = e.message), (staff = [])))
      .finally(() => mine === seq && (loading = false));
  });

  const slots = $derived.by(() => {
    const by = new Map();
    const order = [...staff].sort((a, b) => (b.staff_id === preferStaff) - (a.staff_id === preferStaff));
    for (const s of order) for (const iso of s.starts) if (!by.has(iso)) by.set(iso, { iso, name: s.staff_name, pick: { staffId: s.staff_id, startsAt: iso, staffName: s.staff_name } });
    return [...by.values()].sort((a, b) => a.iso.localeCompare(b.iso));
  });
  const parts = $derived(
    [['Mañana', 0, 720], ['Tarde', 720, 1140], ['Noche', 1140, 1441]]
      .map(([label, a, b]) => ({ label, list: slots.filter((s) => { const m = minutesOfDay(s.iso, tz); return m >= a && m < b; }) }))
      .filter((p) => p.list.length)
  );
</script>

<div class="slots" aria-live="polite" class:loading>
  {#if loading && !slots.length}
    <div class="grid" aria-label="Buscando horarios">{#each Array(8) as _}<i></i>{/each}</div>
  {:else if error}
    <InlineNotice tone="danger" message={error} />
  {:else if slots.length === 0}
    <p class="meta">No hay horarios libres ese día. Prueba con otra fecha o profesional.</p>
  {:else}
    {#if taken}<InlineNotice tone="warning" message={`A las ${prefer} no cabe este servicio. Elige otra hora.`} />{/if}
    {#each parts as p (p.label)}
      <p class="part">{p.label}</p>
      <div class="grid">
        {#each p.list as s (s.iso)}
          <button type="button" aria-pressed={selected?.startsAt === s.iso} title={s.name} onclick={() => onpick(s.pick)}>{fmtTime(s.iso, tz)}</button>
        {/each}
      </div>
    {/each}
  {/if}
</div>

<style>
  .slots { transition: opacity var(--dur-ui) var(--ease); }
  .loading { opacity: 0.6; }
  .meta { margin: 0; padding: 16px; border-radius: 12px; background: var(--surface-2); color: var(--muted); font-size: 0.9rem; }
  .part { margin: 12px 0 8px; font-size: 0.8125rem; font-weight: 500; color: var(--muted); }
  .part:first-child { margin-top: 0; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(76px, 1fr)); gap: 6px; }
  button, i { min-height: 42px; border-radius: 10px; }
  i { background: var(--surface-2); }
  button { padding: 0; font: inherit; font-size: 0.9rem; font-weight: 500; font-variant-numeric: tabular-nums; color: var(--text); background: var(--surface); border: 1px solid var(--border); cursor: pointer; transition: border-color var(--dur-ui) var(--ease), background-color var(--dur-ui) var(--ease), transform var(--dur-press) var(--ease); }
  button:hover { border-color: var(--accent); color: var(--accent); }
  button:active { transform: scale(0.96); }
  button[aria-pressed='true'] { background: var(--mark); border-color: var(--accent); color: var(--mark-ink); font-weight: 700; }
</style>
