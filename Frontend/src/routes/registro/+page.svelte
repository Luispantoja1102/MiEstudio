<script>
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import AuthLayout from '$lib/AuthLayout.svelte';
  import PasswordInput from '$lib/PasswordInput.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import { api } from '$lib/api.js';
  import { KINDS, cleanUsername, pesos } from '$lib/format.js';
  import { homeFor } from '$lib/session.svelte.js';

  const MIN = 8;
  const FOTO = { barberia: 'barberia', estetica: 'salon', spa: 'spa', unas: 'unas' };
  let form = $state({ business_name: '', kind: 'barberia', name: '', phone: '', email: '', username: '', password: '', accept_terms: false, plan: 'basico', referral_code: '' });
  let confirm = $state('');
  let userEdited = $state(false); // mientras no lo escriban, el usuario se sugiere desde el correo

  function onUsername(e) {
    userEdited = true;
    form.username = cleanUsername(e.currentTarget.value);
  }
  function onEmail() {
    if (!userEdited) form.username = cleanUsername(form.email.split('@')[0]);
    codeSent = false; // otro correo, otro código
    code = '';
  }
  let showPass = $state(false);
  let touched = $state(false);
  let error = $state('');
  let busy = $state(false);
  let mode = $state('open');
  let plans = $state([]); // para elegir el plan que quieren probar
  let verify = $state(false); // el servidor pide verificar el correo con un código
  let codeSent = $state(false);
  let code = $state('');
  let wait = $state(0); // segundos para poder pedir otro código
  let timer;

  async function sendCode() {
    await api('/api/auth/register/code', { method: 'POST', body: { email: form.email.trim() } });
    codeSent = true;
    wait = 60;
    clearInterval(timer);
    timer = setInterval(() => (wait = Math.max(0, wait - 1)), 1000);
  }
  async function resend() {
    error = '';
    busy = true;
    try {
      await sendCode();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  onMount(async () => {
    try {
      const info = await api('/api/auth/registration');
      mode = info.mode;
      verify = !!info.email_verification;
    } catch {}
    try {
      plans = await api('/api/plans');
      const want = new URLSearchParams(location.search).get('plan'); // los botones de la landing llegan con ?plan=
      if (plans.some((p) => p.id === want)) form.plan = want;
      form.referral_code = (new URLSearchParams(location.search).get('ref') || '').toUpperCase().slice(0, 12); // enlace del vendedor
    } catch {}
  });

  // 0..3: largo, mayúsculas con minúsculas y números, símbolos o contraseña larga
  const strength = $derived.by(() => {
    const p = form.password;
    let s = 0;
    if (p.length >= MIN) s++;
    if (/[a-z]/.test(p) && /[A-Z]/.test(p) && /\d/.test(p)) s++;
    if (p.length >= 12 || /[^A-Za-z0-9]/.test(p)) s++;
    return p ? Math.max(1, s) : 0;
  });
  const strengthLabel = ['', 'Débil', 'Aceptable', 'Fuerte'];
  const wanted = $derived(plans.find((p) => p.id === form.plan));
  const needsCode = $derived(verify && codeSent);
  const strengthTip = [
    '',
    `Usa al menos ${MIN} caracteres, con mayúsculas, minúsculas y números.`,
    'Para subirla, combina mayúsculas, minúsculas y números, y añade un símbolo o llega a 12 caracteres.',
    'Buena contraseña.'
  ];

  const problems = $derived({
    business_name: form.business_name.trim().length < 2 ? 'Escribe el nombre de tu negocio.' : '',
    name: form.name.trim().length < 2 ? 'Escribe tu nombre.' : '',
    phone: form.phone.trim() && form.phone.replace(/\D/g, '').length < 10 ? 'Escribe un celular de 10 dígitos.' : '',
    email: !/^\S+@\S+\.\S+$/.test(form.email.trim()) ? 'Escribe un correo válido.' : '',
    username: !/^[a-z0-9._-]{3,30}$/.test(form.username) ? 'Usa de 3 a 30 caracteres: letras, números, punto, guion o guion bajo.' : '',
    password: form.password.length < MIN ? `Mínimo ${MIN} caracteres.` : '',
    confirm: confirm !== form.password ? 'Las contraseñas no coinciden.' : '',
    accept_terms: !form.accept_terms ? 'Debes aceptar los términos.' : ''
  });
  const valid = $derived(Object.values(problems).every((p) => !p));

  // Tres pasos cortos (y un cuarto si hay que confirmar el correo). Todos los campos siguen en la página; solo se ve el paso actual.
  const PASOS = ['Tu negocio', 'Tus datos', 'Tu acceso'];
  const CAMPOS = [['business_name'], ['name', 'phone'], ['email', 'username', 'password', 'confirm', 'accept_terms']];
  let paso = $state(0);
  let formEl;
  async function ir(n) {
    paso = n;
    touched = false;
    error = '';
    await tick();
    formEl.querySelector('fieldset:not([hidden]) :is(input:not([type=radio]), input:checked)')?.focus();
  }

  async function submit(e) {
    e.preventDefault();
    touched = true;
    error = '';
    if (paso < 3 && CAMPOS[paso].some((k) => problems[k])) {
      await tick();
      formEl.querySelector('fieldset:not([hidden]) [aria-invalid=true]')?.focus();
      return;
    }
    if (paso < 2 || (paso === 2 && needsCode)) return ir(paso + 1); // con el código ya enviado no se pide otro
    if (!valid) {
      error = 'Revisa los campos marcados.';
      return;
    }
    busy = true;
    try {
      if (verify && !codeSent) {
        await sendCode(); // primero se comprueba que el correo es de quien se registra
        await ir(3);
        return;
      }
      await api('/api/auth/register', { method: 'POST', body: { ...form, email_code: code.replace(/\D/g, ''), business_name: form.business_name.trim(), name: form.name.trim(), phone: form.phone.trim(), email: form.email.trim(), username: form.username } });
      goto(homeFor(await api('/api/me'))); // un negocio nuevo pasa por el asistente de inicio
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Crear mi negocio · Barbella</title></svelte:head>

{#snippet err(key)}
  {#if touched && problems[key]}<span class="bad">{problems[key]}</span>{/if}
{/snippet}

{#snippet lado()}
  <div class="sigue">
    <h2>Después de crear tu cuenta</h2>
    <ol>
      <li><b>Configuras tu local</b><span>Un asistente te pide horario y equipo.</span></li>
      <li><b>Pones tus servicios</b><span>Cada uno con su duración y su precio.</span></li>
      <li><b>Compartes tu enlace</b><span>Tus clientes reservan desde su celular.</span></li>
    </ol>
  </div>
{/snippet}

<AuthLayout wide title="Crea tu" accent="negocio" subtitle="14 días gratis, sin tarjeta." {lado}>
  {#if mode === 'closed'}
    <div class="notice closed" role="status">
      <strong>El registro está cerrado por ahora.</strong>
      <span>Escríbenos para darte de alta. Mientras tanto, el formulario no se puede enviar.</span>
    </div>
  {:else if mode === 'approval'}
    <div class="notice" role="status">
      <strong>Revisamos cada registro.</strong>
      <span>Tu cuenta se activará cuando la aprobemos; no hace falta que vuelvas a registrarte.</span>
    </div>
  {/if}

  <ol class="pasos" aria-label="Pasos del registro">
    {#each PASOS as nombre, i}
      <li class:hecho={i < paso} aria-current={i === paso ? 'step' : undefined}>
        <button type="button" disabled={i >= paso || busy} onclick={() => ir(i)}><b>{i + 1}</b>{nombre}</button>
      </li>
    {/each}
  </ol>

  <form onsubmit={submit} novalidate bind:this={formEl}>
    <fieldset hidden={paso !== 0} disabled={mode === 'closed'}>
      <legend class="sr-only">Tu negocio</legend>
      <label class="field">Nombre del negocio
        <input bind:value={form.business_name} placeholder="Ej. Barbería Don Luis" autocomplete="organization" aria-invalid={touched && !!problems.business_name} />
        <span class="hint">Así lo verán tus clientes al reservar.</span>
        {@render err('business_name')}
      </label>
      <div class="field" role="radiogroup" aria-labelledby="r-giro">
        <span id="r-giro">Giro</span>
        <div class="giros">
          {#each Object.entries(KINDS) as [value, label]}
            <label><input type="radio" name="kind" {value} bind:group={form.kind} /><img src="/img/giros/{FOTO[value]}.jpg" alt="" /><span>{label}</span></label>
          {/each}
        </div>
      </div>
      {#if plans.length}
        <label class="field">Plan que quieres probar
          <select bind:value={form.plan}>
            {#each plans as p (p.id)}<option value={p.id}>{p.name} · {pesos(p.price_month)}/mes</option>{/each}
          </select>
          {#if form.plan === 'basico'}<span class="hint">Pruebas 14 días gratis, sin tarjeta.</span>{/if}
        </label>
        {#if form.plan !== 'basico'}
          <div class="planned">
            <InlineNotice tone="info">
              <b>Plan solicitado: {wanted?.name ?? form.plan}.</b>
              <span class="meta">Empiezas con 14 días del plan Básico. Revisamos tu solicitud y te activamos el plan elegido.</span>
            </InlineNotice>
          </div>
        {/if}
      {/if}
    </fieldset>

    <fieldset hidden={paso !== 1} disabled={mode === 'closed'}>
      <legend class="sr-only">Tus datos</legend>
      <label class="field">Nombre y apellido
        <input bind:value={form.name} placeholder="Ana López" autocomplete="name" aria-invalid={touched && !!problems.name} />
        <span class="hint">Serás quien administra la cuenta.</span>
        {@render err('name')}
      </label>
      <label class="field">Celular <span class="soft">(opcional)</span>
        <input type="tel" inputmode="tel" bind:value={form.phone} maxlength="30" placeholder="664 123 4567" autocomplete="tel-national" aria-invalid={touched && !!problems.phone} />
        <span class="hint">Para que podamos avisarte de tu cuenta.</span>
        {@render err('phone')}
      </label>
      <label class="field">Código de vendedor <span class="soft">(opcional)</span>
        <input bind:value={form.referral_code} maxlength="12" autocomplete="off" placeholder="Si alguien te invitó, escríbelo aquí" />
      </label>
    </fieldset>

    <fieldset hidden={paso !== 2} disabled={mode === 'closed'}>
      <legend class="sr-only">Tu acceso</legend>
      <div class="grid">
        <label class="field">Correo electrónico
          <input type="email" bind:value={form.email} oninput={onEmail} placeholder="negocio@correo.com" autocomplete="email" autocapitalize="none" spellcheck="false" aria-invalid={touched && !!problems.email} />
          {#if verify}<span class="hint">Te mandaremos un código para confirmar que es tuyo.</span>{/if}
          {@render err('email')}
        </label>
        <label class="field">Usuario
          <input value={form.username} oninput={onUsername} placeholder="ana.lopez" maxlength="30" autocomplete="username" autocapitalize="none" autocorrect="off" spellcheck="false" aria-invalid={touched && !!problems.username} />
          <span class="hint">Entras con él o con tu correo.</span>
          {@render err('username')}
        </label>
        <div class="field">
          <label for="r-pass">Contraseña</label>
          <PasswordInput id="r-pass" bind:value={form.password} bind:show={showPass} placeholder="Mínimo {MIN} caracteres" maxlength="72" autocomplete="new-password" aria-invalid={touched && !!problems.password} aria-describedby="r-pass-help" />
          <div id="r-pass-help" class="help">
            {#if form.password}
              <div class="meter" role="img" aria-label="Seguridad de la contraseña: {strengthLabel[strength]}">
                {#each [1, 2, 3] as bar}<i class:on={strength >= bar} data-level={strength}></i>{/each}
              </div>
              <span class="hint"><b class="lvl" data-level={strength}>{strengthLabel[strength]}.</b> {strengthTip[strength]}</span>
            {/if}
          </div>
          {@render err('password')}
        </div>
        <label class="field">Confirmar contraseña
          <input type={showPass ? 'text' : 'password'} bind:value={confirm} maxlength="72" placeholder="Escríbela otra vez" autocomplete="new-password" aria-invalid={touched && !!problems.confirm} />
          {@render err('confirm')}
        </label>
      </div>
      <div class="terms">
        <label class="check">
          <input type="checkbox" bind:checked={form.accept_terms} aria-invalid={touched && !!problems.accept_terms} />
          <span>Acepto los <a href="/terminos" target="_blank" rel="noopener" onclick={(e) => legalLink(e, 'terminos')}>términos</a> y el <a href="/privacidad" target="_blank" rel="noopener" onclick={(e) => legalLink(e, 'privacidad')}>aviso de privacidad</a></span>
        </label>
        {@render err('accept_terms')}
      </div>
    </fieldset>

    {#if needsCode && paso === 3}
      <fieldset disabled={mode === 'closed'}>
        <legend class="confirma">Confirma tu correo</legend>
        <label class="field">Código de 6 dígitos
          <input class="code" bind:value={code} inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="000000" />
          <span class="hint">Te lo mandamos a <b>{form.email.trim()}</b>. Vale 10 minutos; si no llega, revisa la carpeta de spam.</span>
        </label>
        <button type="button" class="link" disabled={busy || wait > 0} onclick={resend}>{wait > 0 ? `Pedir otro código en ${wait} s` : 'Pedir otro código'}</button>
      </fieldset>
    {/if}

    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="avanzar">
      {#if paso > 0}<button type="button" class="btn ghost lg" disabled={busy} onclick={() => ir(paso - 1)}>Atrás</button>{/if}
      <button class="btn lg" disabled={busy || mode === 'closed' || (paso === 3 && code.replace(/\D/g, '').length !== 6)}>
        {#if busy}{verify && !codeSent ? 'Enviando código…' : 'Creando…'}{:else if paso < 2 || (paso === 2 && needsCode)}Continuar{:else if verify && !codeSent}Enviar código a mi correo{:else if mode === 'approval'}Enviar mi registro{:else}Crear mi negocio{/if}
      </button>
    </div>
    {#if mode === 'approval'}<p class="after">Te avisaremos por correo cuando tu cuenta esté aprobada.</p>{/if}
  </form>

  <p class="alt">¿Ya tienes cuenta? <a href="/login">Inicia sesión</a></p>
</AuthLayout>

<style>
  fieldset { border: 0; margin: 0; padding: 0; min-width: 0; }
  .confirma { padding: 0; margin-bottom: 16px; font-size: 1.25rem; font-weight: 700; }

  /* los pasos usan la línea de la agenda: el actual va en verde */
  .pasos { list-style: none; display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; margin: 0 0 24px; padding: 0; }
  .pasos button { width: 100%; min-height: 48px; display: flex; align-items: center; gap: 8px; padding: 0; border: 0; border-top: 3px solid var(--border); background: none; color: var(--muted); font: inherit; font-size: 0.9375rem; font-weight: 600; text-align: left; }
  .pasos b { font-weight: 800; }
  .pasos [aria-current] button { border-color: var(--campo); color: var(--text); }
  .pasos .hecho button { border-color: var(--tinta); color: var(--text); cursor: pointer; }
  .pasos .hecho button:hover { text-decoration: underline; text-underline-offset: 4px; }

  .giros { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; margin-top: 8px; }
  .giros label { position: relative; display: flex; flex-direction: column; border-radius: 14px; background: var(--surface-2); font-size: 0.9375rem; line-height: 1.2; text-align: center; overflow: clip; cursor: pointer; transition: background-color 160ms var(--ease); }
  .giros input { position: absolute; opacity: 0; inset: 0; }
  .giros img { width: 100%; aspect-ratio: 4 / 3; object-fit: cover; }
  .giros label span { flex: 1; display: grid; place-items: center; padding: 10px 6px; }
  .giros label:hover { background: var(--accent-soft); }
  .giros label:has(:checked) { background: var(--campo); color: #fff; box-shadow: 0 0 0 3px var(--campo); }
  .giros label:has(:focus-visible) { outline: 3px solid var(--tinta); outline-offset: 4px; }

  .sigue h2 { margin: 0 0 20px; font-size: 1.25rem; font-weight: 700; }
  .sigue ol { list-style: none; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px; margin: 0; padding: 0 0 48px; }
  .sigue li { padding-top: 16px; border-top: 3px solid var(--tinta); }
  .sigue b { display: block; font-size: 1.125rem; line-height: 1.25; letter-spacing: -0.01em; }
  .sigue li span { display: block; margin-top: 6px; line-height: 1.45; }

  .avanzar { display: flex; gap: 12px; margin-top: 24px; }
  .avanzar .btn:last-child { flex: 1; }
  .soft { font-weight: 400; color: var(--muted); }
  .grid { display: grid; gap: 0 16px; grid-template-columns: 1fr; }
  .notice { display: grid; gap: 2px; margin-bottom: 1.25rem; padding: 0.85rem 1rem; border-radius: var(--radius-sm); background: var(--surface-2); font-size: 0.9rem; color: var(--text); }
  .notice.closed { background: var(--warn-soft); color: var(--warn); }
  .planned { margin-bottom: 1rem; }
  .meta { display: block; margin-top: 2px; }
  .bad { display: block; margin-top: 0.35rem; font-size: 0.875rem; font-weight: 600; color: var(--danger); }
  .meter { display: grid; grid-template-columns: repeat(3, 1fr); gap: 4px; margin-top: 0.6rem; }
  .meter i { height: 4px; border-radius: 2px; background: var(--border); }
  .meter i.on[data-level='1'] { background: var(--danger); }
  .meter i.on[data-level='2'] { background: var(--warn); }
  .meter i.on[data-level='3'] { background: var(--success); }
  .lvl { font-weight: 600; }
  .lvl[data-level='1'] { color: var(--danger); }
  .lvl[data-level='2'] { color: var(--warn); }
  .lvl[data-level='3'] { color: var(--success); }
  .code { max-width: 14rem; min-height: 52px; font-size: 1.5rem; font-weight: 700; letter-spacing: 0.3em; text-align: center; font-variant-numeric: tabular-nums; }
  .link { display: inline-flex; align-items: center; min-height: 44px; padding: 0; font: inherit; font-size: 0.88rem; font-weight: 500; color: var(--accent); background: none; border: 0; cursor: pointer; }
  .link:hover:not(:disabled) { text-decoration: underline; }
  .link:disabled { color: var(--muted); cursor: default; }
  .terms { margin-top: 4px; }
  .terms a, .alt a { color: var(--accent); font-weight: 600; }
  .after { margin: 12px 0 0; text-align: center; font-size: 0.9375rem; color: var(--muted); }
  .alt { margin: 16px 0 0; text-align: center; color: var(--muted); }
  .alt a { display: inline-flex; align-items: center; min-height: 44px; margin-left: 4px; }
  @media (max-width: 360px) { .pasos button { gap: 4px; font-size: 0.8125rem; } .avanzar { gap: 8px; } .avanzar .btn { padding: 0 14px; } }
  @media (max-width: 520px) { .giros { grid-template-columns: 1fr 1fr; } }
  @media (min-width: 560px) {
    .grid { grid-template-columns: 1fr 1fr; }
  }
</style>
