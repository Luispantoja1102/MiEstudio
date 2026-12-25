-- Página pública con catálogo de productos (planes Crecimiento y Pro; la plataforma puede cambiar qué planes la incluyen).
ALTER TABLE plan_settings ADD COLUMN catalog BOOLEAN;
UPDATE plan_settings SET catalog = plan_id IN ('crecimiento', 'pro'); -- lo ya guardado conserva el alcance de fábrica
ALTER TABLE plan_settings ALTER COLUMN catalog SET NOT NULL, ALTER COLUMN catalog SET DEFAULT false;

-- Qué productos se publican (por omisión, ninguno: nada se publica sin que el negocio lo marque).
ALTER TABLE products ADD COLUMN public BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE catalog_settings (
  business_id   BIGINT PRIMARY KEY REFERENCES businesses(id) ON DELETE CASCADE,
  enabled       BOOLEAN NOT NULL DEFAULT false,
  show_products BOOLEAN NOT NULL DEFAULT true,
  intro         TEXT NOT NULL DEFAULT '' CHECK (char_length(intro) <= 300),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
