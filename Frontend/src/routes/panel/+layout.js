import { redirect } from '@sveltejs/kit';

// Los ajustes viven en una sola página con su menú siempre a la vista (/panel/ajustes?s=…).
// Las rutas sueltas siguen sirviendo (correos, regreso de Mercado Pago, enlaces guardados) y conservan sus parámetros.
const AJUSTES = /^\/panel\/(?:(equipo|reserva|mensajes|privacidad|pagos|suscripcion|cuenta)|ajustes\/(\w+))\/?$/;

export function load({ url }) {
  const m = AJUSTES.exec(url.pathname);
  if (!m) return;
  const q = new URLSearchParams(url.searchParams);
  q.set('s', m[1] ?? m[2]);
  redirect(307, `/panel/ajustes?${q}`);
}
