package api

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// jpeg mínimo: la firma basta para que se reconozca como imagen
var tinyJPEG = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte{1}, 64)...)

func (a *API) getRaw(token, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.Routes().ServeHTTP(rec, req)
	return rec
}

func (p *posFx) photoOf(t *testing.T, product int64) any {
	t.Helper()
	for _, x := range list[map[string]any](t, p.a, "/api/products", p.admin) {
		if int64(x["id"].(float64)) == product {
			return x["photo_id"]
		}
	}
	t.Fatalf("no encontré el producto %d", product)
	return nil
}

func TestProductPhotoLifecycle(t *testing.T) {
	p := newPOS(t)
	url := fmt.Sprintf("/api/products/%d/photo", p.cera)

	if p.photoOf(t, p.cera) != nil {
		t.Fatal("un producto nuevo no tiene foto")
	}
	if r := p.a.doFile(t, url, p.cashier, "foto.png", tinyPNG); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no sube fotos: %d", r.Status)
	}
	if r := p.a.doFile(t, url, p.admin, "nota.txt", []byte("esto no es una imagen")); r.Status != http.StatusUnsupportedMediaType {
		t.Fatalf("solo imágenes: %d", r.Status)
	}
	if r := p.a.doFile(t, url, p.admin, "grande.png", append(append([]byte{}, tinyPNG...), bytes.Repeat([]byte{0}, 1500<<10)...)); r.Status != http.StatusRequestEntityTooLarge {
		t.Fatalf("más de 1.4 MB: %d", r.Status)
	}
	if r := p.a.doFile(t, "/api/products/999999/photo", p.admin, "foto.png", tinyPNG); r.Status != http.StatusNotFound {
		t.Fatalf("producto inexistente: %d", r.Status)
	}

	r := p.a.doFile(t, url, p.admin, "foto.png", tinyPNG)
	if r.Status != http.StatusCreated {
		t.Fatalf("subir: %d %s", r.Status, r.Raw)
	}
	first := p.photoOf(t, p.cera)
	if first == nil {
		t.Fatal("el producto debe traer su foto")
	}
	path1 := fmt.Sprintf("/api/media/%.0f", first)

	// cualquiera de la caja la ve, y el navegador la guarda
	for name, token := range map[string]string{"cajero": p.cashier, "recepción": p.recep, "administrador": p.admin} {
		rec := p.a.getRaw(token, path1)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), tinyPNG) {
			t.Fatalf("%s ve la foto: %d %s", name, rec.Code, rec.Header().Get("Content-Type"))
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("cabeceras: %q", cc)
		}
	}
	if rec := p.a.getRaw("", path1); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin iniciar sesión: %d", rec.Code)
	}
	// otro negocio no la ve ni la toca
	other := p.a.mustRegister(t, "Otro", "otro@x.com")
	if rec := p.a.getRaw(other, path1); rec.Code != http.StatusNotFound {
		t.Fatalf("foto de otro negocio: %d", rec.Code)
	}
	if r := p.a.doFile(t, url, other, "foto.png", tinyPNG); r.Status != http.StatusNotFound {
		t.Fatalf("subir a un producto ajeno: %d", r.Status)
	}

	// reemplazar: la foto nueva sale y la anterior se borra
	if r := p.a.doFile(t, url, p.admin, "otra.jpg", tinyJPEG); r.Status != http.StatusCreated {
		t.Fatalf("reemplazar: %d %s", r.Status, r.Raw)
	}
	second := p.photoOf(t, p.cera)
	if second == nil || second == first {
		t.Fatalf("debe haber una foto nueva: %v", second)
	}
	if rec := p.a.getRaw(p.admin, path1); rec.Code != http.StatusNotFound {
		t.Fatalf("la foto anterior se borra: %d", rec.Code)
	}
	if rec := p.a.getRaw(p.admin, fmt.Sprintf("/api/media/%.0f", second)); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("foto nueva: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}

	// quitar
	if r := p.a.do(t, "DELETE", url, p.cashier, nil); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no quita fotos: %d", r.Status)
	}
	if r := p.a.do(t, "DELETE", url, p.admin, nil); r.Status != http.StatusNoContent {
		t.Fatalf("quitar: %d", r.Status)
	}
	if p.photoOf(t, p.cera) != nil {
		t.Fatal("el producto ya no tiene foto")
	}
	if rec := p.a.getRaw(p.admin, fmt.Sprintf("/api/media/%.0f", second)); rec.Code != http.StatusNotFound {
		t.Fatalf("la foto quitada se borra: %d", rec.Code)
	}
	if r := p.a.do(t, "DELETE", url, p.admin, nil); r.Status != http.StatusNoContent {
		t.Fatalf("quitar otra vez no es un error: %d", r.Status)
	}
}
