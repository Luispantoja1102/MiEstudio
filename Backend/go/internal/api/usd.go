package api

import (
	"context"
	"net/http"

	"miestudio/backend-go/internal/auth"
)

// Tipo de cambio en centavos de peso por dólar (1850 = $18.50): entre $1 y $500.
const (
	minUSDRate = 100
	maxUSDRate = 50_000
)

func validUSDRate(rate int) bool { return rate >= minUSDRate && rate <= maxUSDRate }

// usdPesos es lo que valen en pesos (centavos) unos dólares (centavos) al tipo de cambio dado.
func usdPesos(usdCents, rate int) int { return (usdCents*rate + 50) / 100 }

func loadUSD(ctx context.Context, q queryer, bizID int64) (enabled bool, rate int, err error) {
	err = q.QueryRow(ctx, `SELECT usd_enabled, usd_rate_cents FROM businesses WHERE id = $1`, bizID).Scan(&enabled, &rate)
	return
}

func (a *API) getUSD(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	enabled, rate, err := loadUSD(r.Context(), a.DB, p.BusinessID)
	if err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": enabled, "rate_cents": rate})
}

func (a *API) putUSD(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	var req struct {
		Enabled   bool `json:"enabled"`
		RateCents int  `json:"rate_cents"`
	}
	if !decode(w, r, &req) || ((req.Enabled || req.RateCents != 0) && !validUSDRate(req.RateCents)) {
		writeErr(w, http.StatusBadRequest, "indica el tipo de cambio en pesos por dólar (entre $1 y $500)")
		return
	}
	// apagado sin tipo de cambio conserva el de referencia
	if _, err := a.DB.Exec(r.Context(),
		`UPDATE businesses SET usd_enabled = $2, usd_rate_cents = CASE WHEN $3 > 0 THEN $3 ELSE usd_rate_cents END WHERE id = $1`,
		p.BusinessID, req.Enabled, req.RateCents); err != nil {
		serverErr(w)
		return
	}
	a.logActivity(r.Context(), p.UserID, p.BusinessID, "usd_changed", map[string]any{"enabled": req.Enabled, "rate_cents": req.RateCents})
	w.WriteHeader(http.StatusNoContent)
}

// usdRateFor es el tipo de cambio que se guarda en un pago: solo si trae dólares.
func usdRateFor(usdCents int, rate *int) *int {
	if usdCents > 0 {
		return rate
	}
	return nil
}
