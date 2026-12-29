package api

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Diseño de todos los correos: barra azul marino, la línea gruesa de la agenda en celeste, hoja blanca y la firma de Hyperion.
// Va con tablas y estilos en línea para que se vea igual en Gmail, Outlook y Apple Mail.

const mailFont = `font-family:'Segoe UI',system-ui,-apple-system,Roboto,Helvetica,Arial,sans-serif`

// mailHyperion es la firma al pie: Barbella es un producto de Hyperion.
const mailHyperion = `<p style="margin:22px 0 0;font-size:12px;line-height:1.5;color:#555f78">Un producto de</p>` +
	`<p style="margin:4px 0 0"><a href="https://www.hyperionmkt.com" style="color:#555f78;font-size:15px;font-weight:700;text-decoration:none">` +
	`<img src="https://www.hyperionmkt.com/brand/hyperion-correo.png" width="104" height="27" alt="Hyperion" style="display:inline-block;border:0"></a></p>`

// mailFrame envuelve un correo. business es el negocio que le escribe a su cliente; vacío, quien escribe es Barbella.
// note es la línea pequeña debajo de la hoja.
func mailFrame(business, title, body, note string) string {
	head := `<td style="padding:0 12px 0 0;vertical-align:middle"><img src="https://barbella.mx/apple-touch-icon.png" width="44" height="44" alt="" style="display:block;border:0"></td>` +
		`<td style="vertical-align:middle;font-size:24px;font-weight:700;color:#ffffff">Barbella</td>`
	if business != "" {
		head = `<td style="font-size:22px;line-height:1.25;font-weight:700;color:#ffffff">` + html.EscapeString(business) + `</td>`
		if note == "" {
			note = "Enviado con Barbella, la agenda de " + business + "."
		}
	}
	if note != "" {
		note = `<p style="margin:18px 0 0;font-size:12px;line-height:1.5;color:#555f78">` + html.EscapeString(note) + `</p>`
	}
	return `<!doctype html><html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"></head>` +
		`<body style="margin:0;background:#e9f3fd"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#e9f3fd;` + mailFont + `"><tr><td align="center" style="padding:28px 12px 32px">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border-radius:14px;overflow:hidden;text-align:left">` +
		`<tr><td style="background:#13234b;padding:20px 28px"><table role="presentation" cellpadding="0" cellspacing="0"><tr>` + head + `</tr></table></td></tr>` +
		`<tr><td style="background:#a9d6ff;height:8px;font-size:0;line-height:0">&nbsp;</td></tr>` +
		`<tr><td style="padding:30px 28px 32px;font-size:16px;line-height:1.55;color:#0f1a36"><h1 style="margin:0 0 14px;font-size:26px;line-height:1.2;font-weight:700;color:#13234b">` +
		html.EscapeString(title) + `</h1>` + body + `</td></tr></table>` + note + mailHyperion + `</td></tr></table></body></html>`
}

func mailButton(href, label string) string {
	return fmt.Sprintf(`<p style="margin:24px 0 0"><a href="%s" style="display:inline-block;padding:13px 22px;border-radius:8px;background:#a9d6ff;color:#0f1a36;font-weight:700;text-decoration:none">%s</a></p>`,
		html.EscapeString(href), html.EscapeString(label))
}

// mailRows es una lista de datos (etiqueta y valor); omite los que no tienen valor.
func mailRows(rows [][2]string) string {
	var b strings.Builder
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin:8px 0 0;border-collapse:collapse;font-size:15px;line-height:1.45">`)
	for _, r := range rows {
		if r[1] == "" {
			continue
		}
		fmt.Fprintf(&b, `<tr><td style="padding:10px 14px 10px 0;border-bottom:1px solid #d5dce9;color:#555f78;vertical-align:top;width:34%%">%s</td><td style="padding:10px 0;border-bottom:1px solid #d5dce9;font-weight:600;word-break:break-word">%s</td></tr>`,
			html.EscapeString(r[0]), html.EscapeString(r[1]))
	}
	b.WriteString(`</table>`)
	return b.String()
}

// mailSmall es texto secundario; recibe HTML ya escapado.
func mailSmall(inner string) string {
	return `<p style="margin:14px 0 0;font-size:13px;line-height:1.5;color:#555f78">` + inner + `</p>`
}

var mailURL = regexp.MustCompile(`https?://[^\s<]+`)

// mailFromText da el diseño a un correo que solo se escribió en texto: párrafos y enlaces que se pueden abrir.
func mailFromText(title, text string) string {
	text = strings.TrimSuffix(strings.TrimSpace(text), "— Barbella")
	body := ""
	for _, p := range strings.Split(strings.TrimSpace(text), "\n\n") {
		p = mailURL.ReplaceAllString(paragraphs(p), `<a href="$0" style="color:#23509c;word-break:break-all">$0</a>`)
		body += `<p style="margin:0 0 14px">` + p + `</p>`
	}
	return mailFrame("", title, body, "")
}
