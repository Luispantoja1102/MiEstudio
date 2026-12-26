-- Cobro en dólares. El negocio lo enciende con un tipo de cambio de referencia (pesos por dólar, en centavos: 1850 = $18.50);
-- al abrir la caja se confirma el del día y queda fijo en esa caja. Los dólares se cuentan aparte en el corte.
ALTER TABLE businesses ADD COLUMN usd_enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE businesses ADD COLUMN usd_rate_cents INT NOT NULL DEFAULT 0;
ALTER TABLE cash_sessions ADD COLUMN usd_rate_cents INT;
ALTER TABLE cash_sessions ADD COLUMN expected_usd_cents INT;
ALTER TABLE cash_sessions ADD COLUMN counted_usd_cents INT;
-- usd_cents: dólares (en centavos de dólar) con los que se pagó parte del efectivo; usd_rate_cents: el tipo de cambio usado.
ALTER TABLE sale_payments ADD COLUMN usd_cents INT NOT NULL DEFAULT 0;
ALTER TABLE sale_payments ADD COLUMN usd_rate_cents INT;
