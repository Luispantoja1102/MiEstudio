package api

import (
	"context"
	"net/http"
	"slices"

	"miestudio/backend-go/internal/auth"
)

// Formas de pago que un negocio puede apagar en Ajustes. «split» es el cobro mixto (efectivo y tarjeta juntos).
var payMethodNames = map[string]string{"cash": "efectivo", "card": "tarjeta", "transfer": "transferencia", "split": "mixto"}

// payMethodOf traduce el método de un pago de la venta a la forma de pago que el negocio puede apagar.
// El anticipo y las sesiones de paquete no se apagan: ya están pagados.
func payMethodOf(method string) string {
	switch method {
	case "cash", "transfer":
		return method
	case "card", "mp_point":
		return "card"
	}
	return ""
}

// cleanDisabledPayMethods valida la lista (sin repetidos, conservando el orden) y exige que quede al menos una forma de pago.
func cleanDisabledPayMethods(in []string) ([]string, error) {
	out := []string{}
	for _, id := range in {
		if _, ok := payMethodNames[id]; !ok {
			return nil, fail(http.StatusBadRequest, "forma de pago desconocida: "+id)
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if slices.Contains(out, "cash") && slices.Contains(out, "card") && slices.Contains(out, "transfer") {
		return nil, fail(http.StatusBadRequest, "debe quedar al menos una forma de pago encendida")
	}
	return out, nil
}

func loadDisabledPayMethods(ctx context.Context, q queryer, bizID int64) ([]string, error) {
	off := []string{}
	err := q.QueryRow(ctx, `SELECT disabled_pay_methods FROM businesses WHERE id = $1`, bizID).Scan(&off)
	return off, err
}

// checkPayMethodsOn rechaza una venta que cobre con una forma de pago apagada (el mixto se apaga aparte).
func checkPayMethodsOn(off []string, payments []paymentIn) error {
	var cashUsed, cardUsed bool
	for _, pay := range payments {
		id := payMethodOf(pay.Method)
		if id == "" {
			continue
		}
		if slices.Contains(off, id) {
			return fail(http.StatusBadRequest, "la forma de pago «"+payMethodNames[id]+"» está apagada en Ajustes")
		}
		cashUsed, cardUsed = cashUsed || id == "cash", cardUsed || id == "card"
	}
	if cashUsed && cardUsed && slices.Contains(off, "split") {
		return fail(http.StatusBadRequest, "el cobro «mixto» está apagado en Ajustes: cobra todo con una sola forma de pago")
	}
	return nil
}

func (a *API) getPayMethods(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	off, err := loadDisabledPayMethods(r.Context(), a.DB, p.BusinessID)
	if err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"disabled": off})
}

func (a *API) putPayMethods(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	var req struct {
		Disabled []string `json:"disabled"`
	}
	if !decode(w, r, &req) {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	off, err := cleanDisabledPayMethods(req.Disabled)
	if err != nil {
		writeFail(w, err)
		return
	}
	if _, err := a.DB.Exec(r.Context(), `UPDATE businesses SET disabled_pay_methods = $2 WHERE id = $1`, p.BusinessID, off); err != nil {
		serverErr(w)
		return
	}
	a.logActivity(r.Context(), p.UserID, p.BusinessID, "pay_methods_changed", map[string]any{"disabled": off})
	w.WriteHeader(http.StatusNoContent)
}
