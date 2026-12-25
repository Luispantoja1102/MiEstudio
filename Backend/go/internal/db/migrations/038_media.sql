-- Fotos del negocio (productos y, después, trabajos del equipo). Se guardan en la base de datos: pocas por negocio,
-- cada una reducida en el navegador antes de subirse, y así no dependen del disco del contenedor.
CREATE TABLE media (
  id           BIGSERIAL PRIMARY KEY,
  business_id  BIGINT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
  kind         TEXT NOT NULL CHECK (kind IN ('product', 'work')),
  owner_id     BIGINT NOT NULL, -- id del producto o de la persona a la que pertenece
  content_type TEXT NOT NULL,
  data         BYTEA NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX media_owner ON media (business_id, kind, owner_id);

-- la foto vigente del producto; al borrarse la foto, el producto simplemente se queda sin ella
ALTER TABLE products ADD COLUMN photo_id BIGINT REFERENCES media(id) ON DELETE SET NULL;
