# Decisión: logo nuevo, poste de barbería en vino y rosa

- **Contexto:** El logo anterior era un bigote azul. Probamos una «B» hecha con tijeras y no gustó: no se leía como tijeras y Manuel no quería tijeras. Él eligió el poste de barbería como referencia y los colores vino y rosa de la landing.
- **Decisión:** El símbolo es un poste de barbería con tapas espresso `#2a1a1d` y franjas diagonales vino `#8b2e3c` y rosa `#e7a2ad`, sobre un cuadro blanco con borde suave. La palabra «Barbella» va en Geist seminegrita. Es un solo dibujo en `Frontend/src/lib/Logo.svelte`, `static/favicon.svg` y `static/apple-touch-icon.png` (180 px), sin `clipPath` para que no choquen ids al repetirse en una página.
- **Consecuencias:** Cambian solas todas las pantallas que usan `<Logo />`: landing, login, registro, panel y bienvenida. Los correos no llevan logo. El panel conserva su paleta.
