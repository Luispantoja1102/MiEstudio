import { redirect } from '@sveltejs/kit';
import { api } from '$lib/api.js';
import { cacheGet, cacheSet, isNetworkError, net } from '$lib/offline.svelte.js';

export const session = $state({ me: null });

export async function loadSession() {
  try {
    session.me = await api('/api/me');
    cacheSet('me', session.me);
  } catch (e) {
    // sin internet se abre con la última sesión conocida; si no hay copia, es un error de verdad
    const saved = cacheGet('me');
    if (!isNetworkError(e) || !saved) throw e;
    session.me = saved;
    net.offline = true;
  }
  return session.me;
}

// ¿el plan del negocio incluye cobros (caja, ventas, inventario, reportes)? Básico solo trae agenda y citas.
export const hasPos = () => session.me?.business?.plan_features?.pos !== false;
// tope o función del plan (max_branches, max_staff, terminal…); undefined si el servidor no lo mandó
export const planLimit = (key) => session.me?.business?.plan_features?.[key];
// Mercado Pago solo sirve para anticipos con MP y para la terminal
export const hasMercadoPago = () => planLimit('deposits_mp') !== false || planLimit('terminal') !== false;
export const isAdmin = () => session.me?.role === 'admin';
export const canSeeNotes = () => ['admin', 'staff'].includes(session.me?.role);
export const isPlatform = (me = session.me) => me?.role === 'platform_admin' || me?.role === 'platform_support';
export const canWritePlatform = () => session.me?.role === 'platform_admin';

// A dónde va cada persona tras iniciar sesión.
export const homeFor = (me) => {
  if (isPlatform(me)) return '/plataforma';
  // un negocio nuevo pasa primero por el asistente de inicio (solo su titular, y si la cuenta ya está activa)
  const b = me?.business;
  if (b?.setup_pending && !['pending', 'suspended'].includes(b.status)) return '/bienvenida';
  return '/panel';
};

// Portada y «Iniciar sesión»: quien ya entró va directo a su panel. Solo se pregunta al servidor si este navegador
// ya abrió una sesión (la copia se borra al cerrarla), para no hacer esperar a las visitas nuevas.
export async function skipIfSignedIn({ fetch }) {
  if (!cacheGet('me')) return;
  const res = await fetch('/api/me').catch(() => null);
  if (res?.ok) redirect(307, homeFor(await res.json()));
}
