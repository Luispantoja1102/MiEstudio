package api

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"testing"
)

func (p *posFx) slug(t *testing.T) string {
	t.Helper()
	r := p.a.do(t, "GET", "/api/business", p.admin, nil)
	return r.Body["slug"].(string)
}

func (p *posFx) setCatalog(t *testing.T, enabled bool, mod map[string]any) resp {
	t.Helper()
	body := map[string]any{"enabled": enabled, "show_products": true, "intro": ""}
	for k, v := range mod {
		body[k] = v
	}
	return p.a.do(t, "PUT", "/api/catalog", p.admin, body)
}

func (p *posFx) markPublic(t *testing.T, product int64, on bool) {
	t.Helper()
	p.must(t, p.a.do(t, "PATCH", path("/api/products/", product), p.admin, map[string]any{"public": on}))
}

func (p *posFx) setPlan(t *testing.T, plan string) {
	t.Helper()
	if _, err := p.a.DB.Exec(context.Background(), `UPDATE businesses SET plan = $1`, plan); err != nil {
		t.Fatal(err)
	}
}

func (p *posFx) bookingEnabled(t *testing.T, on bool) {
	t.Helper()
	if _, err := p.a.DB.Exec(context.Background(),
		`INSERT INTO booking_settings (business_id, enabled) SELECT id, $1 FROM businesses ON CONFLICT (business_id) DO UPDATE SET enabled = EXCLUDED.enabled`, on); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogIsOnlyForPlansThatIncludeIt(t *testing.T) {
	p := newPOS(t)
	for _, plan := range []string{"individual", "basico"} {
		p.setPlan(t, plan)
		if r := p.a.do(t, "GET", "/api/catalog", p.admin, nil); r.Status != http.StatusForbidden || r.Body["code"] != "plan_feature" {
			t.Fatalf("%s: leer ajustes: %d %v", plan, r.Status, r.Body)
		}
		if r := p.setCatalog(t, true, nil); r.Status != http.StatusForbidden {
			t.Fatalf("%s: guardar ajustes: %d", plan, r.Status)
		}
		if me := p.a.do(t, "GET", "/api/me", p.admin, nil); me.Body["business"].(map[string]any)["plan_features"].(map[string]any)["catalog"] != false {
			t.Fatalf("%s: /api/me debe decir que no incluye el catálogo", plan)
		}
	}
	for _, plan := range []string{"crecimiento", "pro"} {
		p.setPlan(t, plan)
		if r := p.a.do(t, "GET", "/api/catalog", p.admin, nil); r.Status != http.StatusOK {
			t.Fatalf("%s: %d %v", plan, r.Status, r.Body)
		}
		if me := p.a.do(t, "GET", "/api/me", p.admin, nil); me.Body["business"].(map[string]any)["plan_features"].(map[string]any)["catalog"] != true {
			t.Fatalf("%s: /api/me debe decir que sí lo incluye", plan)
		}
	}
	// si el negocio la tenía encendida y baja de plan, la página deja de verse
	slug := p.slug(t)
	p.must(t, p.setCatalog(t, true, nil))
	if r := p.a.do(t, "GET", "/api/public/"+slug+"/catalog", "", nil); r.Status != http.StatusOK {
		t.Fatalf("con plan: %d", r.Status)
	}
	p.setPlan(t, "basico")
	if r := p.a.do(t, "GET", "/api/public/"+slug+"/catalog", "", nil); r.Status != http.StatusNotFound {
		t.Fatalf("sin plan: %d", r.Status)
	}
}

func TestPlatformCanEditWhichPlansIncludeTheCatalog(t *testing.T) {
	f := newPB(t)
	if publicPlan(t, f, "crecimiento")["catalog"] != true || publicPlan(t, f, "pro")["catalog"] != true || publicPlan(t, f, "basico")["catalog"] != false {
		t.Fatal("de fábrica: Crecimiento y Pro sí; Individual y Básico no")
	}
	if r := f.a.do(t, "PUT", "/api/platform/plans/basico", f.plat, planBody(map[string]any{"pos": false, "catalog": true})); r.Status >= 300 {
		t.Fatalf("editar plan: %d %v", r.Status, r.Body)
	}
	if publicPlan(t, f, "basico")["catalog"] != true {
		t.Fatal("la plataforma enciende el catálogo en un plan")
	}
}

func TestCatalogSettings(t *testing.T) {
	p := newPOS(t)
	r := p.a.do(t, "GET", "/api/catalog", p.admin, nil)
	if r.Status != http.StatusOK || r.Body["enabled"] != false || r.Body["show_products"] != true {
		t.Fatalf("de fábrica está apagada: %d %v", r.Status, r.Body)
	}
	if r.Body["path"] != "/catalogo/"+p.slug(t) {
		t.Fatalf("enlace: %v", r.Body["path"])
	}
	if r := p.a.do(t, "PUT", "/api/catalog", p.cashier, map[string]any{"enabled": true}); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no cambia ajustes: %d", r.Status)
	}
	if r := p.setCatalog(t, true, map[string]any{"intro": string(bytes.Repeat([]byte("a"), 301))}); r.Status != http.StatusBadRequest {
		t.Fatalf("presentación muy larga: %d", r.Status)
	}
	p.must(t, p.setCatalog(t, true, map[string]any{"intro": "  Bienvenido a la barbería  ", "show_products": false}))
	got := p.a.do(t, "GET", "/api/catalog", p.admin, nil)
	if got.Body["enabled"] != true || got.Body["show_products"] != false || got.Body["intro"] != "Bienvenido a la barbería" {
		t.Fatalf("guardado: %v", got.Body)
	}
}

func TestPublicCatalogShowsOnlyVisibleProducts(t *testing.T) {
	p := newPOS(t)
	slug := p.slug(t)
	url := "/api/public/" + slug + "/catalog"
	other := id(p.a.do(t, "POST", "/api/products", p.admin, map[string]any{"name": "Pomada", "price_cents": 9500, "cost_cents": 3000, "stock": 0}))
	hidden := id(p.a.do(t, "POST", "/api/products", p.admin, map[string]any{"name": "Solo interno", "price_cents": 100, "cost_cents": 10, "stock": 4}))
	_ = hidden

	if r := p.a.do(t, "GET", url, "", nil); r.Status != http.StatusNotFound {
		t.Fatalf("apagada: %d", r.Status)
	}
	p.must(t, p.setCatalog(t, true, map[string]any{"intro": "Hola"}))
	p.markPublic(t, p.cera, true)
	p.markPublic(t, other, true)
	// un producto inactivo no se publica aunque esté marcado
	gone := id(p.a.do(t, "POST", "/api/products", p.admin, map[string]any{"name": "Descontinuado", "price_cents": 500, "cost_cents": 10, "stock": 1}))
	p.markPublic(t, gone, true)
	p.must(t, p.a.do(t, "PATCH", path("/api/products/", gone), p.admin, map[string]any{"active": false}))

	r := p.a.do(t, "GET", url, "", nil) // sin iniciar sesión
	if r.Status != http.StatusOK || r.Body["intro"] != "Hola" {
		t.Fatalf("página: %d %v", r.Status, r.Body)
	}
	items := r.Body["products"].([]any)
	if len(items) != 2 {
		t.Fatalf("solo los visibles y activos: %v", items)
	}
	byName := map[string]map[string]any{}
	for _, x := range items {
		m := x.(map[string]any)
		byName[m["name"].(string)] = m
		for _, secret := range []string{"cost_cents", "stock", "min_stock", "barcode", "active"} {
			if _, ok := m[secret]; ok {
				t.Fatalf("no debe publicar %q: %v", secret, m)
			}
		}
	}
	if byName["Cera"]["price_cents"] != float64(12000) || byName["Cera"]["in_stock"] != true || byName["Pomada"]["in_stock"] != false {
		t.Fatalf("precio y disponibilidad: %v", byName)
	}
	if byName["Cera"]["photo"] != nil {
		t.Fatalf("sin foto: %v", byName["Cera"]["photo"])
	}

	// con foto, se publica por una ruta pública del propio negocio
	p.must(t, p.a.doFile(t, fmt.Sprintf("/api/products/%d/photo", p.cera), p.admin, "f.png", tinyPNG))
	items = p.a.do(t, "GET", url, "", nil).Body["products"].([]any)
	var photo string
	for _, x := range items {
		if m := x.(map[string]any); m["name"] == "Cera" {
			photo, _ = m["photo"].(string)
		}
	}
	if photo == "" || photo[:len("/api/public/"+slug+"/media/")] != "/api/public/"+slug+"/media/" {
		t.Fatalf("ruta de la foto: %q", photo)
	}
	rec := p.a.getRaw("", photo)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), tinyPNG) {
		t.Fatalf("foto pública: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cc := rec.Header().Get("Cache-Control"); cc == "" || cc[:6] != "public" {
		t.Fatalf("la foto pública se guarda en caché: %q", cc)
	}

	// show_products apagado: la página sale sin productos
	p.must(t, p.setCatalog(t, true, map[string]any{"show_products": false}))
	if items := p.a.do(t, "GET", url, "", nil).Body["products"].([]any); len(items) != 0 {
		t.Fatalf("sin productos: %v", items)
	}
}

func TestPublicCatalogPhotosAreOnlyForPublishedProducts(t *testing.T) {
	p := newPOS(t)
	slug := p.slug(t)
	p.must(t, p.setCatalog(t, true, nil))
	p.must(t, p.a.doFile(t, fmt.Sprintf("/api/products/%d/photo", p.cera), p.admin, "f.png", tinyPNG))
	var photo int64
	p.a.DB.QueryRow(context.Background(), `SELECT photo_id FROM products WHERE id = $1`, p.cera).Scan(&photo)
	media := fmt.Sprintf("/api/public/%s/media/%d", slug, photo)

	if rec := p.a.getRaw("", media); rec.Code != http.StatusNotFound {
		t.Fatalf("producto que no se publica: %d", rec.Code)
	}
	p.markPublic(t, p.cera, true)
	if rec := p.a.getRaw("", media); rec.Code != http.StatusOK {
		t.Fatalf("producto publicado: %d", rec.Code)
	}
	// otra dirección no sirve las fotos de este negocio
	other := p.a.mustRegister(t, "Otro", "otro@x.com")
	otherSlug := p.a.do(t, "GET", "/api/business", other, nil).Body["slug"].(string)
	p.a.do(t, "PUT", "/api/catalog", other, map[string]any{"enabled": true, "show_products": true, "intro": ""})
	if rec := p.a.getRaw("", fmt.Sprintf("/api/public/%s/media/%d", otherSlug, photo)); rec.Code != http.StatusNotFound {
		t.Fatalf("foto de otro negocio: %d", rec.Code)
	}
	// catálogo apagado
	p.must(t, p.setCatalog(t, false, nil))
	if rec := p.a.getRaw("", media); rec.Code != http.StatusNotFound {
		t.Fatalf("apagado: %d", rec.Code)
	}
	if r := p.a.do(t, "GET", "/api/public/no-existe/catalog", "", nil); r.Status != http.StatusNotFound {
		t.Fatalf("dirección inexistente: %d", r.Status)
	}
}

func TestPublicCatalogLinksToBookingOnlyWhenItIsOn(t *testing.T) {
	p := newPOS(t)
	slug := p.slug(t)
	p.must(t, p.setCatalog(t, true, nil))
	booking := func() map[string]any {
		return p.a.do(t, "GET", "/api/public/"+slug+"/catalog", "", nil).Body["booking"].(map[string]any)
	}
	if b := booking(); b["enabled"] != false {
		t.Fatalf("sin reserva en línea: %v", b)
	}
	p.bookingEnabled(t, true)
	if b := booking(); b["enabled"] != true || b["path"] != "/reservar/"+slug {
		t.Fatalf("con reserva en línea: %v", b)
	}
	// un negocio sin acceso (suspendido) no publica nada
	p.a.DB.Exec(context.Background(), `UPDATE businesses SET status = 'suspended'`)
	if r := p.a.do(t, "GET", "/api/public/"+slug+"/catalog", "", nil); r.Status != http.StatusNotFound {
		t.Fatalf("negocio suspendido: %d", r.Status)
	}
}
