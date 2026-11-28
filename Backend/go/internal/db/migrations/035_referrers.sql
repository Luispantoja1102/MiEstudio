-- Vendedores (referidos): traen negocios con su código y ganan una comisión por cada cobro de esos negocios.
CREATE TABLE referrers (
  id         BIGSERIAL PRIMARY KEY,
  name       TEXT NOT NULL,
  email      TEXT NOT NULL DEFAULT '',
  phone      TEXT NOT NULL DEFAULT '',
  code       TEXT NOT NULL UNIQUE,
  status     TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  notes      TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE businesses ADD COLUMN referrer_id BIGINT REFERENCES referrers(id) ON DELETE SET NULL;
CREATE INDEX businesses_referrer ON businesses (referrer_id) WHERE referrer_id IS NOT NULL;

-- Cada liquidación junta las comisiones pendientes de un vendedor en un solo pago.
CREATE TABLE referrer_payouts (
  id          BIGSERIAL PRIMARY KEY,
  referrer_id BIGINT NOT NULL REFERENCES referrers(id) ON DELETE CASCADE,
  total_cents INT NOT NULL CHECK (total_cents > 0),
  count       INT NOT NULL,
  note        TEXT NOT NULL DEFAULT '',
  paid_by     BIGINT REFERENCES users(id) ON DELETE SET NULL,
  paid_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Una comisión por cobro (payment_id único: un mismo cobro nunca paga dos veces). La tasa se guarda en el
-- registro: subir de nivel no cambia comisiones ya generadas.
CREATE TABLE commissions (
  id               BIGSERIAL PRIMARY KEY,
  referrer_id      BIGINT NOT NULL REFERENCES referrers(id) ON DELETE CASCADE,
  business_id      BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
  payment_id       BIGINT NOT NULL UNIQUE REFERENCES payments(id) ON DELETE CASCADE,
  amount_cents     INT NOT NULL,
  rate_bp          INT NOT NULL,           -- puntos base: 1500 = 15 %
  tier             INT NOT NULL,
  closed_sales     INT NOT NULL,
  commission_cents INT NOT NULL,
  status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'void')),
  payout_id        BIGINT REFERENCES referrer_payouts(id) ON DELETE SET NULL,
  void_reason      TEXT NOT NULL DEFAULT '',
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX commissions_referrer ON commissions (referrer_id, created_at DESC);
