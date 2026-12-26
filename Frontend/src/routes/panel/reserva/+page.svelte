<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api.js';
  import { money, plural } from '$lib/format.js';
  import { session } from '$lib/session.svelte.js';
  import { BANKS } from '$lib/banks.js';
  import { avisar } from '$lib/avisos.svelte.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';

  let s = $state(null);
  const canTransfer = session.me?.business?.plan_features?.deposits !== false;
  const canMP = session.me?.business?.plan_features?.deposits_mp !== false;
  const canDeposit = canTransfer || canMP;
  const mpReady = $derived(canMP && meta.mp_connected);
  let meta = $state({ public_path: '', mp_connected: false, mail_enabled: false, whatsapp_available: false, is_owner: false });
  let services = $state([]);
  let error = $state('');
  let base = null; // lo guardado
  let bankOther = $state(false);
  const bankSelect = $derived(bankOther ? '__otro' : (s?.transfer_bank ?? ''));
  function pickBank(e) {
    const v = e.currentTarget.value;
    if (v === '__otro') { bankOther = true; s.transfer_bank = ''; } else { bankOther = false; s.transfer_bank = v; }
  }
  let copied = $state(false);

  const link = $derived(meta.public_path ? location.origin + meta.public_path : '');

  async function load() {
    const [r, svc] = await Promise.all([api('/api/booking/settings'), api('/api/services')]);
    s = { ...r.settings };
    base = { ...r.settings };
    meta = { public_path: r.public_path, mp_connected: r.mp_connected, mail_enabled: r.mail_enabled, whatsapp_available: r.whatsapp_available, is_owner: r.is_owner };
    services = svc.filter((x) => x.active);
    bankOther = !!s.transfer_bank && !BANKS.includes(s.transfer_bank);
  }

  onMount(() => {
    if (session.me.role !== 'admin') return goto('/panel');
    load().catch((e) => (error = e.message));
  });

  async function save() {
      const { enabled, min_notice_hours, max_days_ahead, cancel_min_hours, deposit_percent, reminder_hours, show_prices, welcome_text, privacy_email, whatsapp_reminders, public_theme, transfer_enabled, transfer_bank, transfer_holder, transfer_clabe, transfer_card, transfer_whatsapp, transfer_hold_hours } = s;
      await api('/api/booking/settings', {
        method: 'PUT',
        body: { enabled, min_notice_hours: +min_notice_hours, max_days_ahead: +max_days_ahead, cancel_min_hours: +cancel_min_hours,
          deposit_percent: +deposit_percent, reminder_hours: +reminder_hours, show_prices, welcome_text, privacy_email, whatsapp_reminders: !!whatsapp_reminders && meta.whatsapp_available,
          transfer_enabled: !!transfer_enabled, transfer_bank, transfer_holder, transfer_clabe, transfer_card, transfer_whatsapp, transfer_hold_hours: +transfer_hold_hours || 12,
          ...(meta.is_owner ? { public_theme: public_theme || 'auto' } : {}) }
      });
      await load();
  }
  const reset = () => ((s = { ...base }), (bankOther = !!s.transfer_bank && !BANKS.includes(s.transfer_bank)));
  // los interruptores se guardan al tocarlos; si falla, regresan a como estaban
  async function cambiar(k, v) {
    s = { ...base, [k]: v };
    try {
      await save();
      avisar('Cambios guardados');
    } catch (err) {
      reset();
      avisar(err.message, 'danger');
    }
  }

  async function toggleService(x) {
    error = '';
    try {
      await api(`/api/services/${x.id}`, { method: 'PATCH', body: { online_bookable: !x.online_bookable } });
      x.online_bookable = !x.online_bookable;
      services = [...services];
    } catch (err) {
      services = [...services];
      avisar(err.message, 'danger');
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      error = 'No se pudo copiar; selecciona el enlace y cópialo a mano.';
    }
  }

  const TEMAS = [['auto', 'La que use cada cliente', 'Claro u oscuro, según su teléfono'], ['light', 'Marino', 'Claro, con celeste'], ['lino', 'Lino', 'Claro y cálido'], ['ivory', 'Marfil', 'Claro y sobrio'], ['dark', 'Oscuro', 'Marino y celeste']];
  const horas = (n) => (+n % 24 === 0 && +n >= 48 ? plural(+n / 24, 'día', 'días') : plural(+n, 'hora', 'horas'));
  const conTransfer = $derived(canTransfer && s?.transfer_enabled);
  const anticipo = $derived(!canDeposit ? 'No incluido en tu plan' : +s?.deposit_percent > 0 && (mpReady || conTransfer) ? `${s.deposit_percent} % del precio, ${mpReady ? 'con Mercado Pago' : 'por transferencia'}` : 'No se pide');
  const enLinea = $derived(services.filter((x) => x.online_bookable).length);
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if !s}
  {#if !error}<LoadingState />{/if}
{:else}
  <Ajuste title="Reservas en línea" value={s.enabled ? 'Tus clientes agendan solos' : 'Apagadas: el enlace dice «no disponible»'} checked={s.enabled} onswitch={(v) => cambiar('enabled', v)} />
  <Ajuste title="Tu enlace" value={link.replace(/^https?:\/\//, '')}>
    {#snippet control()}
      <button class="btn ghost sm" onclick={copy}>{copied ? 'Copiado' : 'Copiar'}</button>
      <a class="btn ghost sm" href={meta.public_path} target="_blank" rel="noopener">Abrir</a>
    {/snippet}
  </Ajuste>
  <Ajuste title="Con cuánto tiempo" value={`Desde ${horas(s.min_notice_hours)} antes y hasta ${plural(+s.max_days_ahead, 'día', 'días')} adelante`} onsave={save} onreset={reset}>
    <div class="form-grid">
      <label class="field">Reservar mínimo (horas antes) <input type="number" min="0" max="720" bind:value={s.min_notice_hours} /></label>
      <label class="field">Reservar máximo (días adelante) <input type="number" min="1" max="365" bind:value={s.max_days_ahead} /></label>
      <label class="field">Cancelar en línea hasta (horas antes) <input type="number" min="0" max="720" bind:value={s.cancel_min_hours} /></label>
    </div>
  </Ajuste>
  <Ajuste title="Servicios" value={services.length ? `${enLinea} de ${services.length} se pueden reservar` : 'Aún no tienes servicios'}>
    {#each services as x (x.id)}
      <label class="interruptor"><span><b>{x.name}</b><small>{x.duration_min} min · {money(x.price_cents)}</small></span>
        <input type="checkbox" role="switch" checked={x.online_bookable} onchange={() => toggleService(x)} aria-label="Ofrecer {x.name} en línea" /></label>
    {:else}<p class="ayuda"><a href="/panel/servicios">Crear un servicio</a></p>{/each}
  </Ajuste>
  <Ajuste title="Precios a la vista" value={s.show_prices ? 'Se muestran al reservar' : 'No se muestran'} checked={s.show_prices} onswitch={(v) => cambiar('show_prices', v)} />
  <Ajuste title="Anticipo" value={anticipo} onsave={canDeposit ? save : undefined} onreset={reset}>
    {#if !canDeposit}
      <p class="ayuda">Tu plan no incluye anticipos. <a href="/panel/ajustes?s=suscripcion">Ver planes</a></p>
    {:else}
      <label class="field">Porcentaje del precio
        <input type="number" min="0" max="100" bind:value={s.deposit_percent} disabled={!mpReady && !conTransfer} />
        <span class="hint">{#if mpReady}0 = sin anticipo. Se paga con Mercado Pago al reservar y se devuelve si cancela a tiempo.{:else if conTransfer}0 = sin anticipo. El cliente transfiere, sube su comprobante y tú confirmas la cita.{:else if canMP}Primero <a href="/panel/ajustes?s=pagos">conecta Mercado Pago</a> o acepta transferencias.{:else}Primero acepta transferencias y captura tu CLABE.{/if}</span>
      </label>
      <label class="interruptor"><span><b>Aceptar transferencias</b><small>Quien reserva ve estos datos para pagar.</small></span><input type="checkbox" role="switch" bind:checked={s.transfer_enabled} disabled={!canTransfer} /></label>
      {#if s.transfer_enabled}
        <div class="form-grid">
          <label class="field">Banco
            <select value={bankSelect} onchange={pickBank}>
              <option value="" disabled>Elige tu banco</option>
              {#each BANKS as b (b)}<option value={b}>{b}</option>{/each}
              <option value="__otro">Otro banco…</option>
            </select>
          </label>
          {#if bankOther}<label class="field">Nombre del banco <input bind:value={s.transfer_bank} maxlength="60" /></label>{/if}
          <label class="field">Titular <input bind:value={s.transfer_holder} maxlength="100" placeholder="Nombre o razón social" /></label>
          <label class="field">CLABE <input bind:value={s.transfer_clabe} inputmode="numeric" maxlength="24" placeholder="18 dígitos" /></label>
          <label class="field">Número de tarjeta <input bind:value={s.transfer_card} inputmode="numeric" maxlength="23" placeholder="15 o 16 dígitos" autocomplete="off" /><span class="hint">Basta con la CLABE o la tarjeta.</span></label>
          <label class="field">WhatsApp para comprobantes (opcional) <input type="tel" bind:value={s.transfer_whatsapp} maxlength="30" placeholder="664 123 4567" /></label>
          <label class="field">Horas para mandar el comprobante <input type="number" min="1" max="168" bind:value={s.transfer_hold_hours} /><span class="hint">Si no llega, el horario se libera solo.</span></label>
        </div>
      {/if}
    {/if}
  </Ajuste>
  <Ajuste title="Recordatorio de la cita" value={!meta.mail_enabled ? 'No disponible: falta activar el correo' : +s.reminder_hours ? `${horas(s.reminder_hours)} antes, por correo${s.whatsapp_reminders ? ' y WhatsApp' : ''}` : 'No se envía'} onsave={save} onreset={reset}>
    <label class="field">Horas antes de la cita
      <input type="number" min="0" max="168" bind:value={s.reminder_hours} disabled={!meta.mail_enabled} />
      <span class="hint">{meta.mail_enabled ? '0 = sin recordatorio. Solo llega a quien lo aceptó.' : 'Quien administra la plataforma debe activar el correo.'}</span>
    </label>
    <label class="interruptor"><span><b>También por WhatsApp</b><small>{meta.whatsapp_available ? 'Solo a quien lo aceptó al reservar.' : 'Aún no está habilitado en la plataforma.'}</small></span><input type="checkbox" role="switch" bind:checked={s.whatsapp_reminders} disabled={!meta.whatsapp_available || !+s.reminder_hours} /></label>
    <p></p>
  </Ajuste>
  <Ajuste title="Mensaje de bienvenida" value={s.welcome_text || 'Sin mensaje'} onsave={save} onreset={reset}>
    <label class="field">Se lee arriba de tu página <input bind:value={s.welcome_text} maxlength="300" placeholder="Ej. Atendemos con cita, te esperamos" /></label>
  </Ajuste>
  {#if meta.is_owner}
    <Ajuste title="Colores de tu página" value={TEMAS.find(([v]) => v === (s.public_theme || 'auto'))?.[1]} onsave={save} onreset={reset}>
      <fieldset><legend class="sr-only">Colores de tu página</legend>
        {#each TEMAS as [v, name, hint] (v)}
          <label class="opcion"><input type="radio" name="public_theme" value={v} checked={(s.public_theme || 'auto') === v} onchange={() => (s.public_theme = v)} /><span><b>{name}</b><small>{hint}</small></span></label>
        {/each}
      </fieldset>
    </Ajuste>
  {/if}
  <Ajuste title="Correo de privacidad" value={s.privacy_email || 'Sin correo; las solicitudes llegan a tu panel'} onsave={save} onreset={reset}>
    <label class="field">Correo para solicitudes de datos <input type="email" bind:value={s.privacy_email} maxlength="200" placeholder="privacidad@tunegocio.mx" /><span class="hint">Se muestra en tu aviso de privacidad.</span></label>
  </Ajuste>
{/if}

<style>
  fieldset { margin: 0 0 12px; padding: 0; border: 0; }
</style>
