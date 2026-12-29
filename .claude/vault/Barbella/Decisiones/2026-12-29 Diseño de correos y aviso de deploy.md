# Decisión: un solo diseño de correos y vuelve el aviso de deploy

- **Diseño:** todos los correos salen de `mailFrame` (`Backend/go/internal/api/mail_layout.go`): barra azul marino, línea celeste, hoja blanca y la firma «Un producto de Hyperion». Cuando un negocio le escribe a su cliente, la barra lleva el nombre del negocio. Un correo que solo trae texto recibe el mismo diseño en `sendBackground`.
- **Aviso de deploy:** a petición de Manuel vuelve el correo que se había quitado el 2026-11-01. Lo manda el VPS: `~/miestudio/deploy.sh` llama a `scripts/aviso_deploy.py` al terminar, tanto si salió bien como si falló. Los destinatarios van en `DEPLOY_NOTICE_TO` del `.env` del servidor.
