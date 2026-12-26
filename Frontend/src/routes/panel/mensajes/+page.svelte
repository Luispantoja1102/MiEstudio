<script>
  import { onMount } from 'svelte';
  import { api } from '$lib/api.js';
  import { formatDate, plural } from '$lib/format.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';

  let s = $state(null);
  let meta = $state({ mail_enabled: true, promo_clients: 0, survey_clients: 0 });
  let surveys = $state({ sent: 0, answered: 0, average: null, items: [] });
  let error = $state('');
  let base = null;

  async function load() {
    const [e, v] = await Promise.all([api('/api/engagement'), api('/api/surveys')]);
    s = e.settings;
    base = { ...e.settings };
    meta = e;
    surveys = v;
  }
  onMount(() => load().catch((err) => (error = err.message)));

  async function save() {
    await api('/api/engagement', { method: 'PUT', body: { ...s, winback_days: Number(s.winback_days), survey_delay_hours: Number(s.survey_delay_hours) } });
    base = { ...s };
  }
  const reset = () => (s = { ...base });
  const estado = (on, texto) => (!on ? 'No se envía' : !meta.mail_enabled ? 'En espera: falta activar el correo' : texto);
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if !s}
  {#if !error}<LoadingState />{/if}
{:else}
  <Ajuste title="Felicitar en su cumpleaños" value={estado(s.birthday_enabled, `Llega a ${plural(meta.promo_clients, 'cliente', 'clientes')}`)} onsave={save} onreset={reset}>
    <label class="interruptor"><span><b>Enviar un correo ese día</b><small>Solo a quien aceptó promociones: {plural(meta.promo_clients, 'cliente', 'clientes')}.</small></span><input type="checkbox" role="switch" bind:checked={s.birthday_enabled} /></label>
    {#if s.birthday_enabled}<label class="field">Mensaje (opcional)
      <textarea rows="3" maxlength="500" bind:value={s.birthday_message} placeholder="Este mes tu corte tiene 20 % de descuento."></textarea></label>{:else}<p></p>{/if}
  </Ajuste>
  <Ajuste title="Invitar a volver" value={estado(s.winback_enabled, `A los ${s.winback_days} días sin venir`)} onsave={save} onreset={reset}>
    <label class="interruptor"><span><b>Escribir a quien dejó de venir</b><small>Un solo correo, y nunca a quien ya tiene cita.</small></span><input type="checkbox" role="switch" bind:checked={s.winback_enabled} /></label>
    {#if s.winback_enabled}
      <label class="field">Días sin venir <input type="number" min="14" max="365" bind:value={s.winback_days} /></label>
      <label class="field">Mensaje (opcional) <textarea rows="3" maxlength="500" bind:value={s.winback_message} placeholder="Te esperamos con un café de cortesía."></textarea></label>
    {:else}<p></p>{/if}
  </Ajuste>
  <Ajuste title="Preguntar cómo les fue" value={estado(s.survey_enabled, `${plural(+s.survey_delay_hours, 'hora', 'horas')} después de la cita`)} onsave={save} onreset={reset}>
    <label class="interruptor"><span><b>Enviar una encuesta</b><small>Máximo una por semana a cada cliente. Pueden recibirla {meta.survey_clients}.</small></span><input type="checkbox" role="switch" bind:checked={s.survey_enabled} /></label>
    {#if s.survey_enabled}
      <label class="field">Horas después de la cita <input type="number" min="1" max="168" bind:value={s.survey_delay_hours} /></label>
      <label class="field">Tu enlace de reseñas en Google (opcional) <input type="url" bind:value={s.review_url} placeholder="https://g.page/r/…/review" /><span class="hint">Se ofrece a todos los que contestan; Google no permite pedirla solo a los contentos.</span></label>
    {:else}<p></p>{/if}
  </Ajuste>
  {#if surveys.answered > 0}
    <Ajuste title="Opiniones" value={`${surveys.average?.toFixed(1)} de 5, con ${plural(surveys.answered, 'respuesta', 'respuestas')}`}>
      <ul>
        {#each surveys.items as it}
          <li><span><b>{it.client}</b><small>{it.service} · {formatDate(it.answered_at)}</small>{#if it.comment}<p>{it.comment}</p>{/if}</span><strong class:baja={it.score < 4}>{it.score} de 5</strong></li>
        {/each}
      </ul>
    </Ajuste>
  {/if}
{/if}

<style>
  ul { list-style: none; margin: 0; padding: 0; max-height: 28rem; overflow-y: auto; }
  li { display: flex; justify-content: space-between; gap: 16px; padding: 12px 0; border-top: 1px solid var(--border); }
  li:first-child { border-top: 0; }
  li b { display: block; font-weight: 600; }
  li small { color: var(--muted); font-size: 0.875rem; }
  li p { margin: 4px 0 0; }
  li strong { white-space: nowrap; font-variant-numeric: tabular-nums; }
  .baja { color: var(--danger); }
</style>
