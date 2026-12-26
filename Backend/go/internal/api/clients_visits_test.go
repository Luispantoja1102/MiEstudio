package api

import "testing"

// El historial trae las citas del cliente, de la más reciente a la más antigua, y otro negocio no puede leerlo.
func TestClientVisits(t *testing.T) {
	f := newFixture(t)
	f.mustBook(t, f.marco, at(monday, "09:00"))
	last := f.mustBook(t, f.marco, at(monday, "11:00"))

	v := list[visit](t, f.a, path("/api/clients/", f.cl, "/visits"), f.admin)
	if len(v) != 2 || v[0].ID != last || v[0].Service != "Corte" || v[0].Staff != "Marco" || v[0].PriceCents != 15000 {
		t.Fatalf("historial: %+v", v)
	}
	other := f.a.mustRegister(t, "Otra", "otra@x.com")
	if v := list[visit](t, f.a, path("/api/clients/", f.cl, "/visits"), other); len(v) != 0 {
		t.Fatalf("otro negocio vio el historial: %+v", v)
	}
}
