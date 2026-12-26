# Decisión: logo nuevo, una agenda con bigote

- **Contexto:** El logo anterior era un bigote azul suelto. Se probaron una «B» de tijeras y un poste de barbería, y no gustaron. Manuel pidió algo propio, minimalista y con un bigote discreto, en vino y rosa; de siete propuestas eligió la de la agenda.
- **Decisión:** El símbolo es una hoja de calendario con dos aros y un bigote recortado (es un hueco, deja ver el fondo). Va en vino `#8b2e3c` sobre claro y en blanco sobre oscuro, con la variable `--logo`. La palabra «Barbella» va en Geist seminegrita. Mismo dibujo en `Frontend/src/lib/Logo.svelte`, `static/favicon.svg` y `static/apple-touch-icon.png` (180 px), estos dos en blanco sobre cuadro vino.
- **Consecuencias:** Cambian solas todas las pantallas que usan `<Logo />`. Un contenedor oscuro nuevo debe definir `--logo` en claro (ya lo hacen la barra del hero, el pie y el tema oscuro). Los correos no llevan logo.

## Cambio del 2026-12-26: vuelven los pétalos y la gota

- **Contexto:** El cofounder recordó que el primer logo (`dc737ff`) representaba todos los giros: dos pétalos que forman un bigote (belleza y barbería) y una gota de aceite (spa).
- **Decisión:** La agenda queda igual. Adentro van esos dos pétalos y la gota, en verde botella `#0d4f36` o blanco según el fondo. Manuel la eligió entre tres opciones.
