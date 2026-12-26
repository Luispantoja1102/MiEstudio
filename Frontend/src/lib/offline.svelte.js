import { api } from '$lib/api.js';

// Venta sin internet. Todo vive en este navegador: una copia de lo que la caja necesita para cobrar
// (sesión, sucursales, catálogo) y una cola de ventas en efectivo que se mandan solas al volver la red.
export const net = $state({ offline: false, pending: [], problems: [], busy: false, synced: 0 });

// fetch sin respuesta (no hay red): el error no trae código HTTP
export const isNetworkError = (e) => !e?.status;

// ── copia local (se borra al cerrar sesión)
const CACHE = 'pos_cache_';
export function cacheGet(name) {
  try {
    return JSON.parse(localStorage.getItem(CACHE + name) || 'null');
  } catch {
    return null;
  }
}
export function cacheSet(name, value) {
  try {
    localStorage.setItem(CACHE + name, JSON.stringify(value));
  } catch {
    /* sin espacio: se sigue sin copia */
  }
}
export function clearOfflineCache() {
  try {
    Object.keys(localStorage).filter((k) => k.startsWith(CACHE)).forEach((k) => localStorage.removeItem(k));
  } catch {}
}

// ── cola de ventas pendientes (por negocio)
let key = '';
function save() {
  try {
    localStorage.setItem(key, JSON.stringify({ pending: net.pending, problems: net.problems }));
  } catch {}
}

export function enqueueSale(body, summary) {
  net.pending = [...net.pending, { id: body.client_token, at: body.sold_at, ...summary, body }];
  save();
}

// manda las ventas pendientes en orden; se detiene si no hay red o el servidor falla
export async function flush() {
  if (net.busy || !net.pending.length) return;
  net.busy = true;
  try {
    while (net.pending.length) {
      const item = net.pending[0];
      try {
        await api('/api/sales', { method: 'POST', body: item.body });
        net.pending = net.pending.slice(1);
        net.synced++;
        net.offline = false;
      } catch (e) {
        if (isNetworkError(e)) {
          net.offline = true;
          break;
        }
        if (e.status === 401 || e.status === 429 || e.status >= 500) break; // se reintenta más tarde
        // el servidor la rechazó (caja cerrada, falta existencia…): no se pierde, queda para revisarla
        net.pending = net.pending.slice(1);
        net.problems = [...net.problems, { ...item, error: e.message }];
      }
      save();
    }
  } finally {
    net.busy = false;
  }
}

export function retryProblem(id) {
  const item = net.problems.find((p) => p.id === id);
  if (!item) return;
  net.problems = net.problems.filter((p) => p.id !== id);
  net.pending = [...net.pending, { ...item, error: undefined }];
  save();
  flush();
}

export function discardProblem(id) {
  net.problems = net.problems.filter((p) => p.id !== id);
  save();
}

// ¿volvió la red? (el servidor responde)
async function ping() {
  try {
    const r = await fetch('/health', { cache: 'no-store' });
    return r.ok;
  } catch {
    return false;
  }
}

async function tick() {
  if (!net.offline && !net.pending.length) return;
  if (await ping()) {
    net.offline = false;
    flush();
  } else net.offline = true;
}

// se llama una vez con la sesión ya cargada; devuelve la función que lo detiene
export function startOutbox(businessId) {
  key = `pos_outbox_${businessId}`;
  try {
    const saved = JSON.parse(localStorage.getItem(key) || '{}');
    net.pending = saved.pending ?? [];
    net.problems = saved.problems ?? [];
  } catch {}
  const down = () => (net.offline = true);
  window.addEventListener('online', tick);
  window.addEventListener('offline', down);
  const timer = setInterval(tick, 15000);
  if (net.pending.length) flush();
  return () => {
    window.removeEventListener('online', tick);
    window.removeEventListener('offline', down);
    clearInterval(timer);
  };
}
