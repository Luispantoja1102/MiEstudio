/// <reference lib="webworker" />
import { build, version } from '$service-worker';

// Guarda la app (no los datos) para que abra aunque no haya internet. Las llamadas a /api nunca pasan por aquí:
// la caja guarda sus propios datos (lib/offline.svelte.js).
const sw = /** @type {ServiceWorkerGlobalScope} */ (/** @type {unknown} */ (self));
const CACHE = `app-${version}`;
const ASSETS = new Set(build);

sw.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE).then(async (cache) => {
      await cache.addAll(build);
      await cache.add('/'); // el servidor devuelve la misma página para cualquier ruta de la app
    })
  );
});

sw.addEventListener('activate', (event) => {
  event.waitUntil(caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k)))));
});

sw.addEventListener('fetch', (event) => {
  const req = event.request;
  if (req.method !== 'GET') return;
  const url = new URL(req.url);
  if (url.origin !== location.origin || url.pathname.startsWith('/api/') || url.pathname === '/health') return;

  if (req.mode === 'navigate') {
    // con internet, siempre la página del servidor; sin él, la guardada
    event.respondWith(fetch(req).catch(() => caches.match('/').then((r) => r ?? Response.error())));
    return;
  }
  if (ASSETS.has(url.pathname)) {
    event.respondWith(caches.match(req).then((hit) => hit ?? fetch(req)));
  }
});
