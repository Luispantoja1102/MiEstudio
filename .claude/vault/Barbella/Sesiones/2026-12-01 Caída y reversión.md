# Sesión 2026-12-01

- **Qué se pidió:** restaurar barbella.mx (respondía 502; reiniciar el VPS no lo levantó; sin acceso al VPS en esta sesión).
- **Qué se hizo:** `720cfa4` revierte `bc8d106` y `17ce1b3` (código igual a `6fc0a8f`), subido a `main`. La versión anterior queda en la rama `respaldo/antes-de-revertir-2026-12-01`.
- **Cómo se probó:** antes del commit, `go vet`, `go build`, `go test ./...`, `npm run build` y la prueba de `chargeMemory`. Después, `/health`, `/` y `/login` en 200 a los 46 s de esperar.
- **Pendiente / dudas:**
  - Causa probable, sin ver los registros del VPS: faltan `MP_WEBHOOK_SECRET` o `MPP_WEBHOOK_SECRET` en producción. En un ensayo local, la versión nueva se cierra sin `MP_WEBHOOK_SECRET`.
  - No volver a subir esos cambios hasta que alguien con acceso al VPS configure las claves. Después: `git revert 720cfa4`, probar y subir.

## Después
- Rama local `reaplicar-cobros` (sin commit ni push): vuelve a aplicar lo revertido; la falta de claves de webhook ahora solo avisa en el registro. Pasan las pruebas de Go y el frontend; actualización probada con datos de ejemplo en modo producción.
- Promoción corregida: se acredita el cargo completo aunque la app no registrara la subida, y una subida fallida se reintenta cada hora (`billing_promo_test.go`). Sin probar con Mercado Pago real. No hay variables de entorno nuevas.
- Sin corregir: texto «suscripción mensual activa» también en la anual.
- Publicado: `4262bea` en `main` el 2026-12-01; la versión nueva respondió a los 75 s y siguió estable más de 150 s.
- Promoción de 3 meses en pausa a petición del usuario: `promoEnabled = false` en `billing_subscription.go` (para reactivarla, `true`). Quien ya la contrató la conserva.

## 2026-12-25: robustez de la terminal (sin commit)
- Migración `036_mp_charge_keys.sql` (`sale_key`, `attempt`, `approved_seen_at`, estado `review`). `POST /api/payments/point/charges` acepta `sale_key`: retoma el cobro de esa venta (también si ya tiene venta, para el caso «la venta se guardó pero la respuesta no llegó»), repite la misma clave ante Mercado Pago y, antes de cobrar, resuelve o cancela (≥5 min) un cobro anterior abierto o avisa `terminal_busy`.
- `action_required` pasa a `review` y se ve en Caja; un pago aprobado antes de cerrarse la orden se acepta tras una segunda revisión (5 s). `mpCall` ya no pisa la clave de idempotencia que se le pasa.
- `PayDialog`: manda `sale_key`, espera 4 min (+90 s si ya está en la terminal) y muestra avisos. Se eliminó `chargeMemory.js` (el servidor lo hace mejor).
- Probado con pruebas nuevas (`mp_robust_test.go`), batería completa, actualización con datos y revisión en pantalla con Mercado Pago simulado. Sin terminal real. Si se recarga la página con un cobro ya aprobado, el ticket nuevo no sabe de él: queda en la lista de Caja.

## 2026-12-25: formas de pago configurables (punto 4a, sin commit)
- Migración `037_pay_methods.sql` (`businesses.disabled_pay_methods`). `GET/PUT /api/pay-methods` (lectura para quien cobra, cambio solo administrador). `buildSale` rechaza una forma apagada (la terminal cuenta como tarjeta; el mixto se apaga aparte; anticipos y paquetes no se apagan). Siempre queda al menos una de efectivo, tarjeta o transferencia.
- Pantalla: Ajustes → Dinero → «Formas de pago» (`routes/panel/ajustes/formas`) y `PayDialog` ofrece solo las encendidas (`lib/pos/payMethods.js`, con prueba de Node).
- Pendiente del punto 4: devolución parcial (toca reportes, comisiones, sellos de lealtad y existencias: necesita decisiones) y Corte X.

## 2026-12-25: catálogo público, etapa 1: fotos de productos (sin commit)
- Pedido: página pública/catálogo (solo planes Crecimiento y Pro) con productos marcados como visibles (precio, foto, agotado/en existencia), fotos de trabajos por persona (hasta 5, activable en Ajustes), botón para agendar. Etapas: 1 fotos de productos en inventario y punto de venta; 2 página pública y su sección en Ajustes; 3 fotos de trabajos del equipo.
- Etapa 1 hecha: migración `038_media.sql` (tabla `media` genérica, `products.photo_id`); `media.go` (`POST/DELETE /api/products/{id}/photo` solo administrador, `GET /api/media/{id}` de su negocio; JPG/PNG/WebP hasta 1.4 MB, guardadas en la base de datos como MiConsultorio). Pantalla: `PhotoCrop.svelte` (recorte cuadrado a 640 px), `ProductThumb.svelte`, foto en el formulario del inventario y mosaico con foto en la pestaña Productos de Cobrar.
- Falta: bandera `catalog` en los planes, marca «visible en el catálogo» por producto, página pública (`/catalogo/{negocio}`), Ajustes y fotos del equipo.

## 2026-12-25: catálogo público, etapa 2 (sin commit)
- Migración `039_catalog.sql`: `plan_settings.catalog`, `products.public`, tabla `catalog_settings`. Bandera `catalog` del plan: Crecimiento y Pro (editable en Plataforma → Planes).
- `catalog.go`: `GET/PUT /api/catalog` (solo administrador, exige plan con catálogo) y públicas `GET /api/public/{slug}/catalog` y `/media/{id}` (404 si está apagada, el plan no la incluye o el negocio no está en uso; las fotos solo de productos activos y marcados; sin costo ni existencias, solo «en existencia/agotado»). Independiente de la reserva en línea; el botón «Agendar cita» sale solo si la reserva está encendida.
- Pantalla: Ajustes → Página pública (`ajustes/catalogo`), casilla «Mostrar en el catálogo público» por producto, página `/catalogo/{negocio}`, interruptor en Planes de la plataforma.
- Falta: etapa 3 (fotos de trabajos por persona, activable en Ajustes).

## 2026-12-25: catálogo público, etapa 3: fotos de trabajos del equipo (sin commit)
- Migración `040_works.sql` (`catalog_settings.show_team`). `works.go`: `GET/POST /api/works`, `DELETE /api/works/{id}` (`media.kind = 'work'`, hasta 5 por persona; la persona sube las suyas y el administrador las de cualquiera; solo quienes están en agenda y activos; exige plan con catálogo). `/api/me` ahora trae `bookable`.
- Público: `team` en `GET /api/public/{slug}/catalog` (solo activos, en agenda y con al menos una foto; sin correo ni comisión; `booking_path` = `/reservar/{slug}?persona={id}` si la reserva está encendida) y las fotos por `/media/{id}`. La reserva preselecciona a la persona con `?persona=`.
- Pantalla: `WorkPhotos.svelte`, Ajustes → Mis trabajos (quien atiende), botón «Trabajos» en Equipo (administrador), interruptor «Mostrar al equipo y sus trabajos» en Ajustes → Página pública, sección «Nuestro equipo» en `/catalogo/{negocio}`.
- Con esto queda completo el pedido del catálogo público (etapas 1 a 3).

## 2026-12-25: cobro en dólares (opción 5, sin commit)
- Migración `041_usd.sql`: `businesses.usd_enabled/usd_rate_cents` (referencia), `cash_sessions.usd_rate_cents/expected_usd_cents/counted_usd_cents`, `sale_payments.usd_cents/usd_rate_cents`.
- Servidor (`usd.go`, `pos_cash.go`, `pos_sales.go`): `GET/PUT /api/usd` (admin cambia); al abrir caja se fija el tipo de cambio del día (`usd_rate_cents`, si no se manda usa el de referencia; rango $1–$500). El pago en efectivo lleva `usd_cents`; `received_cents` sigue siendo todo lo entregado en pesos equivalentes y el cambio sale en pesos. Cajón de pesos esperado = inicial + efectivo cobrado − valor en pesos de los dólares + entradas − salidas; dólares esperados = suma de lo recibido. El corte exige contar los dólares si se recibieron.
- Límites: cancelar una venta de una caja ya cerrada devuelve el efectivo en pesos por el importe de la venta (no en dólares); no hay entradas/salidas de dólares en Caja; el historial de cortes solo muestra pesos.
- Pantalla: Ajustes → Formas de pago (bloque «Cobro en dólares»), campo de tipo de cambio al abrir caja (`UsdRate.svelte`, en Cobrar y Caja), «Dólares recibidos» en el cobro, tarjeta y conteo de dólares en Caja, ticket de venta y corte (pantalla y térmica) con dólares.

## 2026-12-25: venta sin internet (opción 5, sin commit)
- Alcance elegido por el dueño: **solo efectivo**, y que funcione también al **recargar** la página.
- Servidor: `POST /api/sales` acepta `sold_at` (hora real del cobro). Se respeta si no es futura (+5 min) ni de hace más de 72 h; si no, se usa la hora del servidor (`saleTime` en `pos_sales.go`). Se apoya en `client_token`, que ya evitaba cobrar dos veces. Pruebas en `offline_sale_test.go`.
- Frontend: `src/service-worker.js` guarda la app (archivos de `build` y la página `/`; nunca `/api` ni `/health`). `lib/offline.svelte.js` guarda copia local de sesión, sucursales y catálogo de Cobrar (`pos_cache_*`, se borra al salir) y la cola de ventas (`pos_outbox_<negocio>`). `lib/pos/OutboxBar.svelte` (en el layout del panel) avisa «Sin conexión», las ventas pendientes y las que el servidor rechazó, con Reintentar/Descartar.
- Sin red el cobro solo ofrece Efectivo (tarjeta, transferencia, mixto, anticipos y paquetes necesitan al servidor). La caja debe estar abierta antes de perder la conexión. Al volver la red (evento `online` o prueba de `/health` cada 15 s) las ventas se envían en orden; si el servidor rechaza una (caja cerrada, sin existencia, cita ya cobrada) queda como problema, no se pierde.
- Límites: no se imprime ticket de una venta pendiente (se imprime después desde el historial); las existencias no bajan en pantalla hasta enviar; `sold_at` solo fija `created_at` de la venta; otros registros internos (p. ej. movimientos de inventario) pueden llevar la hora del envío; no se puede buscar clientes ni abrir caja sin internet; una versión nueva de la app solo se toma cuando hay internet.
- Probado en Edge real (service worker): con el servidor apagado la página recargó y cobró en efectivo, al encender se envió sola con su hora, y con la caja cerrada quedó como problema y «Reintentar» la registró. El navegador integrado de la app no permite registrar service workers.
