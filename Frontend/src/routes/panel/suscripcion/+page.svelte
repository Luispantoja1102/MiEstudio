<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onDestroy, onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { api } from '$lib/api.js';
  import { BILLING, PAY_METHODS, formatDay, money, pesos, plural } from '$lib/format.js';
  import { loadSession, session } from '$lib/session.svelte.js';
  import Ajuste from '$lib/Ajuste.svelte';
  import DataTable from '$lib/ui/DataTable.svelte';
  import SegmentedControl from '$lib/ui/SegmentedControl.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';

  let b = $state(null);
  let error = $state('');
  let notice = $state('');
  let busy = $state('');
  let payerEmail = $state('');
  let checking = $state(false);
  let timer;

  async function load() {
    b = await api('/api/billing');
  }

  onMount(async () => {
    if (session.me.role !== 'admin') return goto('/panel');
    try {
      await load();
    } catch (e) {
      return (error = e.message);
    }
    const id = page.url.searchParams.get('checkout');
    if (id) follow(id);
    const sid = page.url.searchParams.get('subscription');
    if (sid) followSubscription(sid);
  });
  onDestroy(() => clearTimeout(timer));

  // al volver de Mercado Pago el pago puede tardar unos segundos en confirmarse
  async function follow(id, tries = 0) {
    checking = true;
    try {
      const c = await api(`/api/billing/checkouts/${id}`);
      if (c.status === 'paid') {
        checking = false;
        notice = '¡Listo! Recibimos tu pago y tu suscripción está vigente.';
        await Promise.all([load(), loadSession()]);
        history.replaceState(null, '', '?s=suscripcion');
        return;
      }
    } catch (e) {
      error = e.message;
      checking = false;
      return;
    }
    if (tries < 40) timer = setTimeout(() => follow(id, tries + 1), 3000);
    else {
      checking = false;
      notice = 'Aún no vemos tu pago. Si ya pagaste, se reflejará en unos minutos; si no, vuelve a intentarlo.';
    }
  }

  // al volver de Mercado Pago la autorización puede tardar unos segundos en reflejarse
  async function followSubscription(id, tries = 0) {
    checking = true;
    try {
      const c = await api(`/api/billing/subscriptions/${id}`);
      if (c.status === 'authorized') {
        checking = false;
        notice = '¡Listo! Autorizaste el cobro automático. Mercado Pago cobrará cada mes y tu suscripción se renovará sola.';
        await Promise.all([load(), loadSession()]);
        history.replaceState(null, '', '?s=suscripcion');
        return;
      }
      if (c.status === 'cancelled') {
        checking = false;
        notice = 'La suscripción no se completó. Puedes intentarlo de nuevo cuando quieras.';
        await load();
        history.replaceState(null, '', '?s=suscripcion');
        return;
      }
    } catch (e) {
      error = e.message;
      checking = false;
      return;
    }
    if (tries < 40) timer = setTimeout(() => followSubscription(id, tries + 1), 3000);
    else {
      checking = false;
      notice = 'Aún no vemos la autorización. Si ya la hiciste, se reflejará en unos minutos.';
      await load();
    }
  }

  let interval = $state('month'); // cobro automático: month | year
  const promoOn = $derived(b?.promo_eligible && interval === 'month');
  const promoPrice = (p) => Math.round(p.price_month / 3);

  async function subscribe(plan) {
    error = '';
    busy = `sub-${plan}`;
    try {
      const r = await api('/api/billing/subscribe', { method: 'POST', body: { plan, interval, payer_email: payerEmail.trim() || undefined } });
      location.href = r.pay_url;
    } catch (e) {
      error = e.message;
      busy = '';
    }
  }

  async function cancelSubscription() {
    if (!(await confirmar({ title: '¿Cancelar el cobro automático?', text: 'Conservas tu plan hasta el final del periodo pagado. Después tendrás que renovar a mano.', action: 'Cancelar el cobro', cancel: 'Conservarlo', danger: true }))) return;
    error = '';
    busy = 'cancel';
    try {
      await api('/api/billing/subscription/cancel', { method: 'POST', body: {} });
      notice = 'Cancelamos el cobro automático. Tu plan sigue vigente hasta el final del periodo pagado.';
      await load();
    } catch (e) {
      error = e.message;
    }
    busy = '';
  }

  async function pay(plan, months) {
    error = '';
    busy = `${plan}-${months}`;
    try {
      const r = await api('/api/billing/checkout', { method: 'POST', body: { plan, months } });
      location.href = r.pay_url;
    } catch (e) {
      error = e.message;
      busy = '';
    }
  }

  const lim = (n) => (n === null ? 'Sin límite' : n);
  const state = $derived(b ? BILLING[b.billing_state] : ['', '']);
  const yn = (v) => (v ? 'Sí' : 'No');
  const FEATURES = [
    { id: 'staff', label: 'Personas en agenda', get: (p) => lim(p.max_staff) },
    { id: 'branches', label: 'Sucursales', get: (p) => p.max_branches },
    { id: 'pos', label: 'Caja, ventas e inventario', get: (p) => yn(p.pos) },
    { id: 'deposits', label: 'Anticipo por transferencia', get: (p) => yn(p.deposits) },
    { id: 'deposits_mp', label: 'Anticipo con Mercado Pago', get: (p) => yn(p.deposits_mp) },
    { id: 'terminal', label: 'Cobro con terminal', get: (p) => yn(p.terminal) },
    { id: 'support', label: 'Soporte', get: (p) => p.support }
  ];
  const planCols = $derived(
    b ? [{ key: 'f', label: 'Plan' }, ...b.plans.map((p) => ({ key: p.id, label: p.id === b.plan.id ? `${p.name} · tu plan` : p.name }))] : []
  );
  const planRows = $derived([
    { id: 'price', label: 'Precio', get: (p) => `${pesos(p.price_month)} / mes` },
    ...FEATURES,
    ...(b?.online ? [{ id: 'pay', label: needsPlan ? 'Elige tu plan' : 'Cambiar o renovar' }] : [])
  ]);
  const payCols = [
    { key: 'created_at', label: 'Fecha' },
    { key: 'amount', label: 'Importe', numeric: true },
    { key: 'method', label: 'Método' },
    { key: 'plan', label: 'Plan' },
    { key: 'period', label: 'Cubre' }
  ];
  const needsPlan = $derived(b && ['trialing', 'trial_expired', 'past_due'].includes(b.billing_state));
  const sub = $derived(b?.subscription ?? null);
  const subOn = $derived(sub?.status === 'authorized');
  const nextCharge = $derived(b ? (b.billing_state === 'trialing' ? b.trial_ends_at : b.current_period_end) : null);
  const vigencia = $derived.by(() => {
    if (!b) return '';
    if (b.billing_state === 'trialing') return `prueba gratis hasta el ${formatDay(b.trial_ends_at)}`;
    if (b.billing_state === 'trial_expired') return `la prueba terminó el ${formatDay(b.trial_ends_at)}`;
    if (b.billing_state === 'past_due') return `venció el ${formatDay(b.current_period_end)}; tienes ${plural(b.grace_days, 'día', 'días')} de gracia`;
    return b.current_period_end ? `vigente hasta el ${formatDay(b.current_period_end)}` : 'activo sin vencimiento';
  });
  const deTope = (n, max, uno, varios) => (max === null ? plural(n, uno, varios) : `${n} de ${plural(max, uno, varios)}`);
  const pasado = $derived(b && ((b.plan.max_staff !== null && b.usage.staff > b.plan.max_staff) || b.usage.branches > b.plan.max_branches));
  const planDe = $derived(b?.plans.find((x) => x.id === sub?.plan)?.name ?? sub?.plan);
</script>

{#if error}<InlineNotice tone="danger" message={error} />{/if}
{#if notice}<InlineNotice tone="success" message={notice} />{/if}
{#if checking}<InlineNotice tone="info" message="Confirmando tu pago con Mercado Pago…" />{/if}

{#if !b}
  {#if !error}<LoadingState />{/if}
{:else}
  <Ajuste title="Plan {b.plan.name}" value={`${state[0]}: ${vigencia}`.replace(/^Activ[oa]: /, '').replace(/^./, (c) => c.toUpperCase())} />
  <Ajuste title="Lo que usas" value={`${deTope(b.usage.staff, b.plan.max_staff, 'persona', 'personas')} en agenda, ${deTope(b.usage.branches, b.plan.max_branches, 'sucursal', 'sucursales')} y ${plural(b.usage.clients, 'cliente', 'clientes')}${pasado ? '. Superas el límite de tu plan' : ''}`} />
  {#if sub}
    <Ajuste title="Cobro automático" value={sub.status === 'authorized' ? `${money(sub.amount_cents)} ${sub.months === 12 ? 'cada año' : 'cada mes'}` : sub.status === 'paused' ? 'En pausa: Mercado Pago no pudo cobrar' : 'Falta autorizarlo en Mercado Pago'}>
      <p class="ayuda">{#if sub.status === 'authorized'}Plan {planDe}. {#if sub.promo_left > 0}Te quedan {plural(sub.promo_left, 'cobro', 'cobros')} a este precio; después serán {money(sub.full_amount_cents)} al mes. {/if}{#if nextCharge}Próximo cobro alrededor del {formatDay(nextCharge)}.{/if}{:else if sub.status === 'paused'}Suele pasar cuando la tarjeta fue rechazada. Reactívala en Mercado Pago o vuelve a suscribirte con otra.{:else}No terminaste la suscripción. Elige el plan otra vez para continuar.{/if}</p>
      <button class="btn ghost" disabled={!!busy} onclick={cancelSubscription}>{busy === 'cancel' ? 'Cancelando…' : 'Cancelar cobro automático'}</button>
    </Ajuste>
  {/if}
  <Ajuste ancho title={needsPlan ? 'Elige tu plan' : 'Cambiar de plan'} value={`Desde ${pesos(Math.min(...b.plans.map((p) => p.price_month)))} al mes`} open={needsPlan}>
    {#if b.online}
      <div class="modo"><SegmentedControl label="Frecuencia del cobro automático" bind:value={interval} options={[{ value: 'month', label: 'Mensual' }, { value: 'year', label: 'Anual (2 meses gratis)' }]} /></div>
      {#if promoOn}<p class="ayuda">Promoción de lanzamiento: tus primeros 3 cobros mensuales son a 1/3 del precio.</p>{/if}
      <label class="field payer">Correo de tu cuenta de Mercado Pago (opcional)
        <input type="email" bind:value={payerEmail} autocomplete="email" /><span class="hint">Si lo dejas vacío usamos el de tu usuario.</span></label>
    {:else}
      <p class="ayuda">El pago en línea no está habilitado por ahora. Puedes pagar por transferencia y la plataforma registrará tu pago.</p>
    {/if}
    <DataTable caption="Comparación de planes" columns={planCols} rows={planRows} cell={planCell} />
    {#if b.online}<p class="ayuda nota">El primer cobro automático es al terminar tu prueba o tu periodo vigente, así no pagas dos veces. Un mes o un año suelto se suma a lo que ya tengas; el año cuesta 10 meses.</p>{/if}
  </Ajuste>
  {#if b.payments.length}
    <Ajuste ancho title="Pagos" value={`El último, de ${money(b.payments[0].amount_cents)}, el ${formatDay(b.payments[0].created_at)}`}><DataTable caption="Historial de pagos" columns={payCols} rows={b.payments} cell={payCell} /></Ajuste>
  {:else}<Ajuste title="Pagos" value="Aún no hay" />{/if}
{/if}

{#snippet planCell({ row, column })}
  {#if column.key === 'f'}
    <b class="fl">{row.label}</b>
  {:else}
    {@const p = b.plans.find((x) => x.id === column.key)}
    {#if row.id === 'pay'}
      <div class="pay">
        {#if subOn && sub.plan === p.id}
          <span class="meta"><b>Tu suscripción mensual está activa.</b></span>
        {:else}
          <button class="btn sm" disabled={!!busy} onclick={() => subscribe(p.id)}>{busy === `sub-${p.id}` ? 'Abriendo…' : `${subOn ? 'Cambiar a este plan' : 'Suscribirme'} · ${interval === 'year' ? `${pesos(p.price_year)}/año` : promoOn ? `${pesos(promoPrice(p))}/mes (3 meses)` : `${pesos(p.price_month)}/mes`}`}</button>
        {/if}
        <button class="btn ghost sm" disabled={!!busy} onclick={() => pay(p.id, 1)}>{busy === `${p.id}-1` ? 'Abriendo…' : `Pagar solo 1 mes · ${pesos(p.price_month)}`}</button>
        <button class="btn ghost sm" disabled={!!busy} onclick={() => pay(p.id, 12)}>{busy === `${p.id}-12` ? 'Abriendo…' : `Pagar 1 año · ${pesos(p.price_year)}`}</button>
      </div>
    {:else}
      <span class:price={row.id === 'price'}>{row.get(p)}</span>
    {/if}
  {/if}
{/snippet}

{#snippet payCell({ row, column })}
  {#if column.key === 'created_at'}{formatDay(row.created_at)}
  {:else if column.key === 'amount'}{money(row.amount_cents)}
  {:else if column.key === 'method'}{PAY_METHODS[row.method]}
  {:else if column.key === 'plan'}{row.plan}
  {:else}{plural(row.months, 'mes', 'meses')} · hasta {formatDay(row.period_end)}{/if}
{/snippet}

<style>
  .modo { margin-bottom: 16px; }
  .payer { max-width: 30rem; }
  .fl { font-weight: 500; white-space: nowrap; }
  .price { font-weight: 700; font-size: 1.05rem; font-variant-numeric: tabular-nums lining-nums; white-space: nowrap; }
  .pay { display: grid; gap: 8px; min-width: 190px; }
  .meta { color: var(--muted); font-size: 0.88rem; }
  .nota { margin-top: 16px; }
</style>
