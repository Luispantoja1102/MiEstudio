# Decisión: logo nuevo, una «B» hecha con tijeras

- **Contexto:** El logo anterior era un bigote azul con un punto, demasiado de barbería y ajeno a salones, uñas, pestañas y spas.
- **Decisión:** Nuevo símbolo: una «B» blanca sobre cuadro vino `#8b2e3c`. El trazo vertical es la hoja de unas tijeras con punta, el tornillo va en rosa `#e7a2ad` y las dos curvas son los aros de los dedos. La palabra «Barbella» va en Geist seminegrita. Un solo dibujo en `Frontend/src/lib/Logo.svelte`, `static/favicon.svg` y `static/apple-touch-icon.png` (180 px).
- **Consecuencias:** Todas las pantallas que usan `<Logo />` (landing, login, registro, panel, bienvenida) cambian solas. Los correos no llevan logo. El panel conserva su paleta azul y rojo: solo cambió el logo.
