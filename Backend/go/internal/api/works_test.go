package api

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// uploadWork sube una foto de trabajo; user = 0 la sube para quien inicia sesión.
func (p *posFx) uploadWork(t *testing.T, token string, user int64, name string, content []byte) resp {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if user != 0 {
		mw.WriteField("user_id", strconv.FormatInt(user, 10))
	}
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(content)
	mw.Close()
	req := httptest.NewRequest("POST", "/api/works", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	p.a.Routes().ServeHTTP(rec, req)
	out := resp{Status: rec.Code, Raw: rec.Body.Bytes()}
	jsonUnmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

func (p *posFx) works(t *testing.T, token string, user int64) []int64 {
	t.Helper()
	url := "/api/works"
	if user != 0 {
		url += "?user_id=" + strconv.FormatInt(user, 10)
	}
	r := p.a.do(t, "GET", url, token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("listar trabajos: %d %v", r.Status, r.Body)
	}
	var ids []int64
	for _, x := range r.Body["works"].([]any) {
		ids = append(ids, int64(x.(map[string]any)["id"].(float64)))
	}
	return ids
}

func TestWorkPhotosPermissionsAndLimit(t *testing.T) {
	p := newPOS(t)
	p.setPlan(t, "basico")
	if r := p.a.do(t, "GET", "/api/works", p.staff, nil); r.Status != http.StatusForbidden || r.Body["code"] != "plan_feature" {
		t.Fatalf("plan sin catálogo: %d %v", r.Status, r.Body)
	}
	if r := p.uploadWork(t, p.staff, 0, "t.png", tinyPNG); r.Status != http.StatusForbidden {
		t.Fatalf("subir sin plan: %d", r.Status)
	}
	p.setPlan(t, "crecimiento")

	if got := p.works(t, p.staff, 0); len(got) != 0 {
		t.Fatalf("empieza sin fotos: %v", got)
	}
	if r := p.uploadWork(t, p.staff, 0, "nota.txt", []byte("no es imagen")); r.Status != http.StatusUnsupportedMediaType {
		t.Fatalf("solo imágenes: %d", r.Status)
	}
	var mine []int64
	for i := 0; i < 5; i++ {
		r := p.uploadWork(t, p.staff, 0, "t.png", tinyPNG)
		if r.Status != http.StatusCreated {
			t.Fatalf("foto %d: %d %s", i+1, r.Status, r.Raw)
		}
		mine = append(mine, int64(r.Body["id"].(float64)))
	}
	if r := p.uploadWork(t, p.staff, 0, "t.png", tinyPNG); r.Status != http.StatusConflict {
		t.Fatalf("la sexta foto: %d %v", r.Status, r.Body)
	}
	if got := p.works(t, p.staff, 0); len(got) != 5 {
		t.Fatalf("5 fotos: %v", got)
	}

	// cada quien sube lo suyo; el administrador, lo de cualquiera
	if r := p.uploadWork(t, p.staff, p.ana, "t.png", tinyPNG); r.Status != http.StatusForbidden {
		t.Fatalf("Marco no sube las de Ana: %d", r.Status)
	}
	if r := p.a.do(t, "GET", fmt.Sprintf("/api/works?user_id=%d", p.ana), p.staff, nil); r.Status != http.StatusForbidden {
		t.Fatalf("Marco no ve las de Ana: %d", r.Status)
	}
	if r := p.uploadWork(t, p.cashier, 0, "t.png", tinyPNG); r.Status != http.StatusForbidden {
		t.Fatalf("quien no atiende no tiene trabajos: %d", r.Status)
	}
	if r := p.uploadWork(t, p.admin, 999999, "t.png", tinyPNG); r.Status != http.StatusNotFound {
		t.Fatalf("persona inexistente: %d", r.Status)
	}
	r := p.uploadWork(t, p.admin, p.ana, "t.png", tinyJPEG)
	if r.Status != http.StatusCreated {
		t.Fatalf("el administrador sube las de Ana: %d %s", r.Status, r.Raw)
	}
	anas := int64(r.Body["id"].(float64))
	if got := p.works(t, p.admin, p.ana); len(got) != 1 || got[0] != anas {
		t.Fatalf("fotos de Ana: %v", got)
	}

	// quitar
	if r := p.a.do(t, "DELETE", path("/api/works/", anas), p.staff, nil); r.Status != http.StatusForbidden {
		t.Fatalf("Marco no quita las de Ana: %d", r.Status)
	}
	if r := p.a.do(t, "DELETE", path("/api/works/", mine[0]), p.staff, nil); r.Status != http.StatusNoContent {
		t.Fatalf("quitar la propia: %d", r.Status)
	}
	if r := p.uploadWork(t, p.staff, 0, "t.png", tinyPNG); r.Status != http.StatusCreated {
		t.Fatalf("al quitar una, vuelve a caber: %d", r.Status)
	}
	if r := p.a.do(t, "DELETE", path("/api/works/", anas), p.admin, nil); r.Status != http.StatusNoContent {
		t.Fatalf("el administrador quita las de Ana: %d", r.Status)
	}
	if r := p.a.do(t, "DELETE", path("/api/works/", anas), p.admin, nil); r.Status != http.StatusNotFound {
		t.Fatalf("ya no existe: %d", r.Status)
	}
	// una foto de producto no se borra por esta ruta
	p.must(t, p.a.doFile(t, fmt.Sprintf("/api/products/%d/photo", p.cera), p.admin, "f.png", tinyPNG))
	var photo int64
	p.a.DB.QueryRow(context.Background(), `SELECT photo_id FROM products WHERE id = $1`, p.cera).Scan(&photo)
	if r := p.a.do(t, "DELETE", path("/api/works/", photo), p.admin, nil); r.Status != http.StatusNotFound {
		t.Fatalf("foto de producto: %d", r.Status)
	}
	// /api/me dice quién atiende
	if me := p.a.do(t, "GET", "/api/me", p.staff, nil); me.Body["bookable"] != true {
		t.Fatalf("Marco atiende: %v", me.Body)
	}
	if me := p.a.do(t, "GET", "/api/me", p.cashier, nil); me.Body["bookable"] != false {
		t.Fatalf("el cajero no atiende: %v", me.Body)
	}
}

func TestPublicTeamShowsWorksOnlyWhenEnabled(t *testing.T) {
	p := newPOS(t)
	slug := p.slug(t)
	url := "/api/public/" + slug + "/catalog"
	p.must(t, p.setCatalog(t, true, nil))
	var marcos []int64
	for i := 0; i < 2; i++ {
		r := p.uploadWork(t, p.staff, 0, "t.png", tinyPNG)
		marcos = append(marcos, int64(r.Body["id"].(float64)))
	}
	team := func() []any { return p.a.do(t, "GET", url, "", nil).Body["team"].([]any) }
	workURL := fmt.Sprintf("/api/public/%s/media/%d", slug, marcos[0])

	if len(team()) != 0 {
		t.Fatalf("el equipo no se muestra de fábrica: %v", team())
	}
	if rec := p.a.getRaw("", workURL); rec.Code != http.StatusNotFound {
		t.Fatalf("foto con el equipo apagado: %d", rec.Code)
	}
	if got := p.a.do(t, "GET", "/api/catalog", p.admin, nil).Body; got["show_team"] != false || got["team_visible"] != float64(1) {
		t.Fatalf("ajustes: %v", got)
	}

	p.must(t, p.setCatalog(t, true, map[string]any{"show_team": true}))
	got := team()
	if len(got) != 1 { // Ana no tiene fotos: no sale
		t.Fatalf("solo quien tiene fotos: %v", got)
	}
	m := got[0].(map[string]any)
	if m["name"] != "Marco" || len(m["works"].([]any)) != 2 {
		t.Fatalf("Marco y sus 2 fotos: %v", m)
	}
	for _, secret := range []string{"email", "role", "commission_pct", "username"} {
		if _, ok := m[secret]; ok {
			t.Fatalf("no debe publicar %q", secret)
		}
	}
	if _, ok := m["booking_path"]; ok {
		t.Fatalf("sin reserva en línea no hay enlace para agendar: %v", m)
	}
	rec := p.a.getRaw("", workURL)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), tinyPNG) {
		t.Fatalf("foto pública: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cc := rec.Header().Get("Cache-Control"); len(cc) < 6 || cc[:6] != "public" {
		t.Fatalf("caché: %q", cc)
	}

	p.bookingEnabled(t, true)
	if m := team()[0].(map[string]any); m["booking_path"] != fmt.Sprintf("/reservar/%s?persona=%d", slug, p.marco) {
		t.Fatalf("agendar con esa persona: %v", m["booking_path"])
	}

	// otro negocio no sirve estas fotos
	other := p.a.mustRegister(t, "Otro", "otro@x.com")
	otherSlug := p.a.do(t, "GET", "/api/business", other, nil).Body["slug"].(string)
	p.a.do(t, "PUT", "/api/catalog", other, map[string]any{"enabled": true, "show_team": true})
	if rec := p.a.getRaw("", fmt.Sprintf("/api/public/%s/media/%d", otherSlug, marcos[0])); rec.Code != http.StatusNotFound {
		t.Fatalf("foto de otro negocio: %d", rec.Code)
	}

	// quien deja de atender o se desactiva ya no sale
	p.must(t, p.a.do(t, "PATCH", path("/api/team/", p.marco), p.admin, map[string]any{"active": false}))
	if len(team()) != 0 {
		t.Fatalf("persona desactivada: %v", team())
	}
	if rec := p.a.getRaw("", workURL); rec.Code != http.StatusNotFound {
		t.Fatalf("sus fotos tampoco: %d", rec.Code)
	}
}
