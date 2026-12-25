-- Cobros de la terminal: a qué venta pertenecen (para reutilizar el cobro al reintentar y repetir la misma clave
-- ante Mercado Pago), cuántos intentos lleva, cuándo se vio por primera vez el pago aprobado y el estado «review»
-- (Mercado Pago pide confirmar el pago en la terminal).
ALTER TABLE mp_charges
  ADD COLUMN sale_key TEXT NOT NULL DEFAULT '',
  ADD COLUMN attempt INT NOT NULL DEFAULT 1,
  ADD COLUMN approved_seen_at TIMESTAMPTZ;
ALTER TABLE mp_charges DROP CONSTRAINT mp_charges_status_check;
ALTER TABLE mp_charges ADD CONSTRAINT mp_charges_status_check CHECK (status IN ('open', 'approved', 'canceled', 'error', 'review'));
CREATE INDEX mp_charges_sale_key ON mp_charges (business_id, sale_key) WHERE sale_key <> '';
