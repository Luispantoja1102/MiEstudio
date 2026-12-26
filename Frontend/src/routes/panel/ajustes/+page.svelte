<script>
  import { page } from '$app/state';
  import AccountSettings from '$lib/AccountSettings.svelte';
  import BusinessProfile from '$lib/BusinessProfile.svelte';
  import SectionTabs from '$lib/SectionTabs.svelte';
  import { hasMercadoPago, hasPos, planLimit, session } from '$lib/session.svelte.js';
  import Equipo from '../equipo/+page.svelte';
  import Catalogo from './catalogo/+page.svelte';
  import Fidelidad from './fidelidad/+page.svelte';
  import Formas from './formas/+page.svelte';
  import Impresora from './impresora/+page.svelte';
  import Mensajes from '../mensajes/+page.svelte';
  import Pagos from '../pagos/+page.svelte';
  import Privacidad from '../privacidad/+page.svelte';
  import Reserva from '../reserva/+page.svelte';
  import Suscripcion from '../suscripcion/+page.svelte';
  import Sucursales from './sucursales/+page.svelte';
  import Trabajos from './trabajos/+page.svelte';

  // Siete temas; cada uno es una hoja de renglones (lib/Ajuste.svelte). ?s= acepta el tema o cualquiera de sus partes.
  const admin = session.me?.role === 'admin';
  const catalogo = planLimit('catalog') !== false;
  const TEMAS = [
    { id: 'negocio', label: 'Negocio', partes: { negocio: admin && BusinessProfile, sucursales: admin && Sucursales } },
    { id: 'equipo', label: 'Equipo', partes: { equipo: admin && Equipo } },
    { id: 'reservas', label: 'Reservas', partes: { reserva: admin && Reserva, catalogo: admin && catalogo && Catalogo } },
    { id: 'clientes', label: 'Clientes', partes: { mensajes: admin && Mensajes, fidelidad: admin && hasPos() && Fidelidad, privacidad: admin && Privacidad } },
    { id: 'cobros', label: 'Cobros', partes: { formas: admin && hasPos() && Formas, pagos: admin && hasMercadoPago() && Pagos, impresora: hasPos() && ['admin', 'cashier', 'reception'].includes(session.me?.role) && Impresora } },
    { id: 'suscripcion', label: 'Plan', partes: { suscripcion: admin && Suscripcion } },
    { id: 'cuenta', label: 'Mi cuenta', partes: { cuenta: AccountSettings, trabajos: session.me?.bookable && catalogo && Trabajos } }
  ]
    .map((t) => ({ ...t, partes: Object.entries(t.partes).filter(([, C]) => C) }))
    .filter((t) => t.partes.length);

  const s = $derived(page.url.searchParams.get('s'));
  const tema = $derived(TEMAS.find((t) => t.id === s || t.partes.some(([id]) => id === s)) ?? TEMAS[0]);
</script>

<SectionTabs label="Ajustes" tabs={TEMAS.map((t) => ({ label: t.label, href: `/panel/ajustes?s=${t.id}`, on: t === tema }))} />
<header class="page-head"><h1>{tema.label}</h1></header>
{#key tema.id}
  <div class="hoja">{#each tema.partes as [id, Parte] (id)}<Parte />{/each}</div>
{/key}
