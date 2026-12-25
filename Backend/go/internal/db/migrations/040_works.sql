-- Fotos de trabajos del equipo (media.kind = 'work', owner_id = la persona) y el interruptor para mostrarlas en la página pública.
ALTER TABLE catalog_settings ADD COLUMN show_team BOOLEAN NOT NULL DEFAULT false;
