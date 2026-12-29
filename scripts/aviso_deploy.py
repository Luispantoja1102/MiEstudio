#!/usr/bin/env python3
"""Avisa por correo cómo terminó un deploy de Barbella. Lo llama ~/miestudio/deploy.sh en el VPS.

  aviso_deploy.py ok|falla "<versión>" "<título del commit>" "<autor>" [--html archivo]

Lee ~/miestudio/.env: SMTP_*, MAIL_FROM y DEPLOY_NOTICE_TO (correos separados por comas). Con --html solo guarda el diseño.
Mismo diseño que Backend/go/internal/api/mail_layout.go. Un fallo aquí no afecta al deploy."""
import smtplib, ssl, sys
from datetime import datetime
from email.message import EmailMessage
from email.utils import formatdate, make_msgid
from html import escape
from pathlib import Path
from zoneinfo import ZoneInfo

estado, version, cambio, autor = sys.argv[1:5]
bien = estado == "ok"
titulo = "Barbella ya está publicada" if bien else "El deploy falló"
texto = ("El cambio ya está en línea y el sitio responde." if bien else
         "El cambio no quedó bien publicado. Revisa ~/miestudio/deploy.log en el servidor.")
ahora = datetime.now(ZoneInfo("America/Tijuana"))
mes = "ene feb mar abr may jun jul ago sep oct nov dic".split()[ahora.month - 1]
datos = [("Cambio", cambio), ("Versión", version), ("Lo subió", autor), ("Fecha", f"{ahora.day} {mes} {ahora.year}, {ahora:%H:%M} (Tijuana)")]

filas = "".join(
    f'<tr><td style="padding:10px 14px 10px 0;border-bottom:1px solid #d5dce9;color:#555f78;vertical-align:top;width:34%">{escape(k)}</td>'
    f'<td style="padding:10px 0;border-bottom:1px solid #d5dce9;font-weight:600;word-break:break-word">{escape(v)}</td></tr>' for k, v in datos)
html = f"""<!doctype html><html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"></head>
<body style="margin:0;background:#e9f3fd"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#e9f3fd;font-family:'Segoe UI',system-ui,-apple-system,Roboto,Helvetica,Arial,sans-serif"><tr><td align="center" style="padding:28px 12px 32px">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border-radius:14px;overflow:hidden;text-align:left">
<tr><td style="background:#13234b;padding:20px 28px"><table role="presentation" cellpadding="0" cellspacing="0"><tr>
<td style="padding:0 12px 0 0;vertical-align:middle"><img src="https://barbella.mx/apple-touch-icon.png" width="44" height="44" alt="" style="display:block;border:0"></td>
<td style="vertical-align:middle;font-size:24px;font-weight:700;color:#ffffff">Barbella</td></tr></table></td></tr>
<tr><td style="background:{'#a9d6ff' if bien else '#b3221a'};height:8px;font-size:0;line-height:0">&nbsp;</td></tr>
<tr><td style="padding:30px 28px 32px;font-size:16px;line-height:1.55;color:#0f1a36"><h1 style="margin:0 0 14px;font-size:26px;line-height:1.2;font-weight:700;color:{'#13234b' if bien else '#b3221a'}">{titulo}</h1>
<p style="margin:0 0 8px">{escape(texto)}</p>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin:8px 0 0;border-collapse:collapse;font-size:15px;line-height:1.45">{filas}</table>
<p style="margin:24px 0 0"><a href="https://barbella.mx" style="display:inline-block;padding:13px 22px;border-radius:8px;background:#a9d6ff;color:#0f1a36;font-weight:700;text-decoration:none">Abrir Barbella</a></p></td></tr></table>
<p style="margin:18px 0 0;font-size:12px;line-height:1.5;color:#555f78">Aviso automático para el equipo de Barbella.</p>
<p style="margin:22px 0 0;font-size:12px;line-height:1.5;color:#555f78">Un producto de</p>
<p style="margin:4px 0 0"><a href="https://www.hyperionmkt.com" style="color:#555f78;font-size:15px;font-weight:700;text-decoration:none"><img src="https://www.hyperionmkt.com/brand/hyperion-correo.png" width="104" height="27" alt="Hyperion" style="display:inline-block;border:0"></a></p>
</td></tr></table></body></html>"""
if "--html" in sys.argv:
    Path(sys.argv[sys.argv.index("--html") + 1]).write_text(html)
    sys.exit()

env = {}
for linea in (Path.home() / "miestudio/.env").read_text().splitlines():
    if "=" in linea and not linea.startswith("#"):
        k, v = linea.split("=", 1)
        env[k.strip()] = v.strip().strip("\"'")
para = [c.strip() for c in env.get("DEPLOY_NOTICE_TO", "").split(",") if "@" in c]
if not para:
    sys.exit("falta DEPLOY_NOTICE_TO: no se avisa del deploy")
with smtplib.SMTP(env["SMTP_HOST"], int(env.get("SMTP_PORT") or 587), timeout=20) as s:
    s.starttls(context=ssl.create_default_context())
    s.login(env["SMTP_USER"], env["SMTP_PASS"])
    for correo in para:
        m = EmailMessage()
        m["From"], m["To"], m["Subject"] = env["MAIL_FROM"], correo, ("Deploy listo · Barbella" if bien else "Deploy falló · Barbella")
        m["Date"], m["Message-ID"] = formatdate(localtime=True), make_msgid(domain="barbella.mx")
        m.set_content(f"{titulo}\n\n{texto}\n\n" + "\n".join(f"{k}: {v}" for k, v in datos) + "\n\nSitio: https://barbella.mx\n")
        m.add_alternative(html, subtype="html")
        s.send_message(m)
print(f"aviso de deploy enviado a {len(para)} correo(s)")
