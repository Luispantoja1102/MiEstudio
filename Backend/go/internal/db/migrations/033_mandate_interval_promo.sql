-- Suscripción anual y promoción de lanzamiento (primeros 3 cobros mensuales a 1/3 del precio).
-- amount_cents es lo que Mercado Pago cobra ahora; full_amount_cents, lo que costará pasada la promoción.
ALTER TABLE subscription_mandates
  ADD COLUMN months INT NOT NULL DEFAULT 1 CHECK (months IN (1, 12)),
  ADD COLUMN promo_left INT NOT NULL DEFAULT 0 CHECK (promo_left >= 0),
  ADD COLUMN full_amount_cents INT NOT NULL DEFAULT 0;
UPDATE subscription_mandates SET full_amount_cents = amount_cents;
