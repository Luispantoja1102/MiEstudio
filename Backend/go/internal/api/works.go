package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"miestudio/backend-go/internal/auth"
)

// Fotos de trabajos: cada persona que atiende clientes (en agenda) puede tener hasta maxWorks. Las sube ella misma o el
// administrador. Se muestran en la página pública solo si el negocio enciende «Mostrar al equipo y sus trabajos».

const maxWorks = 5

// workTarget decide de quién son las fotos: la persona que inicia sesión o, si es administrador, la que indique.
func (a *API) workTarget(r *http.Request, p *auth.Principal, requested int64) (int64, error) {
	if !a.planOf(r.Context(), a.DB, p.BusinessID).Catalog {
		return 0, errPlanCatalog
	}
	target := requested
	if target == 0 {
		target = p.UserID
	}
	if target != p.UserID && p.Role != "admin" {
		return 0, fail(http.StatusForbidden, "solo puedes cambiar tus propias fotos")
	}
	var bookable bool
	err := a.DB.QueryRow(r.Context(), `SELECT bookable AND active FROM users WHERE id = $1 AND business_id = $2`, target, p.BusinessID).Scan(&bookable)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fail(http.StatusNotFound, "persona no encontrada")
	}
	if err != nil {
		return 0, err
	}
	if !bookable {
		return 0, fail(http.StatusForbidden, "solo quienes atienden clientes (en agenda) tienen fotos de trabajos")
	}
	return target, nil
}

func (a *API) writeWorkErr(w http.ResponseWriter, err error) {
	if !writeFail(w, err) {
		serverErr(w)
	}
}

func (a *API) listWorks(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	requested, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	target, err := a.workTarget(r, p, requested)
	if err != nil {
		a.writeWorkErr(w, err)
		return
	}
	rows, err := a.DB.Query(r.Context(), `SELECT id FROM media WHERE business_id = $1 AND kind = 'work' AND owner_id = $2 ORDER BY created_at, id`, p.BusinessID, target)
	if err != nil {
		serverErr(w)
		return
	}
	defer rows.Close()
	works := []map[string]any{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			serverErr(w)
			return
		}
		works = append(works, map[string]any{"id": id})
	}
	writeJSON(w, http.StatusOK, map[string]any{"works": works, "max": maxWorks})
}

func (a *API) addWork(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	if !a.planOf(r.Context(), a.DB, p.BusinessID).Catalog {
		writeFail(w, errPlanCatalog)
		return
	}
	data, ctype, ok := readPhoto(w, r)
	if !ok {
		return
	}
	requested, _ := strconv.ParseInt(r.FormValue("user_id"), 10, 64)
	target, err := a.workTarget(r, p, requested)
	if err != nil {
		a.writeWorkErr(w, err)
		return
	}
	ctx := r.Context()
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		serverErr(w)
		return
	}
	defer tx.Rollback(ctx)
	// la fila de la persona se bloquea para que dos subidas a la vez no pasen del límite
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, target); err != nil {
		serverErr(w)
		return
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM media WHERE business_id = $1 AND kind = 'work' AND owner_id = $2`, p.BusinessID, target).Scan(&n); err != nil {
		serverErr(w)
		return
	}
	if n >= maxWorks {
		writeErr(w, http.StatusConflict, "ya hay "+strconv.Itoa(maxWorks)+" fotos de trabajos: quita una para subir otra")
		return
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO media (business_id, kind, owner_id, content_type, data) VALUES ($1, 'work', $2, $3, $4) RETURNING id`,
		p.BusinessID, target, ctype, data).Scan(&id); err != nil {
		serverErr(w)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *API) deleteWork(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if !a.planOf(r.Context(), a.DB, p.BusinessID).Catalog {
		writeFail(w, errPlanCatalog)
		return
	}
	var owner int64
	err := a.DB.QueryRow(r.Context(), `SELECT owner_id FROM media WHERE id = $1 AND business_id = $2 AND kind = 'work'`, id, p.BusinessID).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		serverErr(w)
		return
	}
	if owner != p.UserID && p.Role != "admin" {
		writeErr(w, http.StatusForbidden, "solo puedes quitar tus propias fotos")
		return
	}
	if _, err := a.DB.Exec(r.Context(), `DELETE FROM media WHERE id = $1 AND business_id = $2`, id, p.BusinessID); err != nil {
		serverErr(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
