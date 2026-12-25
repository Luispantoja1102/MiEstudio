package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"miestudio/backend-go/internal/auth"
)

// Cobros de la terminal que se llevaron el dinero del cliente pero no quedaron en ninguna venta
// (se perdió la conexión, se cerró la pantalla o la terminal cobró otro monto).

const (
	orphanSyncs = 5 // pendientes que se consultan a Mercado Pago en cada petición
)

type orphanCharge struct {
	ID          string    `json:"id"`
	Status      string    `json:"status"` // approved | error (cobró un monto distinto) | review (pide confirmar en la terminal)
	AmountCents int       `json:"amount_cents"`
	Detail      string    `json:"detail,omitempty"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func (a *API) unconsumedCharges(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	branchID, ok := queryBranch(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	// created_at lo pone la base de datos, así que la antigüedad se mide con su reloj. Con menos de 5 minutos
	// la venta todavía puede estarse registrando.
	rows, err := a.DB.Query(ctx,
		`SELECT c.id, c.status, c.amount_cents, c.detail, COALESCE(u.name, ''), c.created_at
		 FROM mp_charges c LEFT JOIN users u ON u.id = c.created_by
		 WHERE c.business_id = $1 AND c.branch_id = $2 AND c.sale_id IS NULL AND c.refunded_at IS NULL
		   AND c.status IN ('open', 'approved', 'error', 'review')
		   AND c.created_at BETWEEN now() - interval '7 days' AND now() - interval '5 minutes'
		 ORDER BY c.created_at DESC`, p.BusinessID, branchID)
	if err != nil {
		serverErr(w)
		return
	}
	defer rows.Close()
	var found []orphanCharge
	for rows.Next() {
		var c orphanCharge
		if err := rows.Scan(&c.ID, &c.Status, &c.AmountCents, &c.Detail, &c.CreatedBy, &c.CreatedAt); err != nil {
			serverErr(w)
			return
		}
		found = append(found, c)
	}
	if rows.Err() != nil {
		serverErr(w)
		return
	}
	rows.Close()

	out := []orphanCharge{}
	syncs := 0
	for _, c := range found {
		// un pendiente pudo pagarse después de que la pantalla dejó de esperar
		if c.Status == "open" && syncs < orphanSyncs {
			syncs++
			now, err := a.syncCharge(ctx, p.BusinessID, chargeOut{ID: c.ID, Status: c.Status, AmountCents: c.AmountCents})
			if err != nil {
				log.Printf("revisar cobro %s: %v", c.ID, err)
			} else {
				c.Status, c.Detail = now.Status, now.Detail
			}
		}
		if c.Status == "approved" || c.Status == "error" || c.Status == "review" {
			out = append(out, c)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// refundUnconsumedCharge devuelve al cliente un cobro sin venta. Los que tienen venta se devuelven cancelándola.
func (a *API) refundUnconsumedCharge(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	ctx := r.Context()
	id := r.PathValue("id")
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		serverErr(w)
		return
	}
	defer tx.Rollback(ctx)
	var status string
	var amount int
	var sale *int64
	var refunded bool
	// la fila queda bloqueada para que una venta no use el cobro mientras se devuelve
	err = tx.QueryRow(ctx,
		`SELECT status, amount_cents, sale_id, refunded_at IS NOT NULL FROM mp_charges WHERE id = $1 AND business_id = $2 FOR UPDATE`,
		id, p.BusinessID).Scan(&status, &amount, &sale, &refunded)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "cobro no encontrado")
		return
	}
	if err != nil {
		serverErr(w)
		return
	}
	switch {
	case sale != nil:
		writeErr(w, http.StatusConflict, "ese cobro ya está en una venta: cancela la venta para devolverlo")
		return
	case refunded:
		writeErr(w, http.StatusConflict, "ese cobro ya se reembolsó")
		return
	case status != "approved" && status != "error" && status != "review":
		writeErr(w, http.StatusConflict, "ese cobro no está aprobado, no hay nada que devolver")
		return
	}
	token, err := a.mpToken(ctx, p.BusinessID)
	if err == nil {
		err = a.refundOrder(ctx, token, id)
	}
	if err != nil {
		if !writeFail(w, err) {
			serverErr(w)
		}
		return
	}
	if _, err := tx.Exec(ctx, `UPDATE mp_charges SET refunded_at = now() WHERE id = $1`, id); err != nil {
		serverErr(w)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverErr(w)
		return
	}
	a.logActivity(ctx, p.UserID, p.BusinessID, "mp_charge_refunded", map[string]any{"charge": id, "amount_cents": amount})
	w.WriteHeader(http.StatusNoContent)
}
