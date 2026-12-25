package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"miestudio/backend-go/internal/auth"
)

// Fotos del negocio. Se guardan en la base de datos (pocas, y el navegador las reduce antes de subirlas) y se sirven por id:
// cada foto nueva tiene id nuevo, así que el navegador puede guardarla para siempre.

const maxPhotoBytes = 1400 << 10 // 1.4 MB, ya reducida en el navegador

// readPhoto lee la foto del campo «file» y comprueba que sea una imagen JPG, PNG o WebP del tamaño permitido.
func readPhoto(w http.ResponseWriter, r *http.Request) (data []byte, ctype string, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "la foto pesa demasiado o no se pudo leer")
		return nil, "", false
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "adjunta la foto")
		return nil, "", false
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, maxPhotoBytes+1))
	if err != nil || len(data) == 0 {
		writeErr(w, http.StatusBadRequest, "no se pudo leer la foto")
		return nil, "", false
	}
	if len(data) > maxPhotoBytes {
		writeErr(w, http.StatusRequestEntityTooLarge, "la foto pesa más de 1.4 MB")
		return nil, "", false
	}
	switch ctype = http.DetectContentType(data); ctype {
	case "image/jpeg", "image/png", "image/webp":
		return data, ctype, true
	}
	writeErr(w, http.StatusUnsupportedMediaType, "usa una foto JPG, PNG o WebP")
	return nil, "", false
}

// setProductPhoto sube (o reemplaza) la foto de un producto: la nueva entra y la anterior se borra.
func (a *API) setProductPhoto(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	data, ctype, ok := readPhoto(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		serverErr(w)
		return
	}
	defer tx.Rollback(ctx)
	var old *int64
	err = tx.QueryRow(ctx, `SELECT photo_id FROM products WHERE id = $1 AND business_id = $2 FOR UPDATE`, id, p.BusinessID).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		serverErr(w)
		return
	}
	var photo int64
	if err := tx.QueryRow(ctx, `INSERT INTO media (business_id, kind, owner_id, content_type, data) VALUES ($1, 'product', $2, $3, $4) RETURNING id`,
		p.BusinessID, id, ctype, data).Scan(&photo); err != nil {
		serverErr(w)
		return
	}
	if _, err := tx.Exec(ctx, `UPDATE products SET photo_id = $2 WHERE id = $1`, id, photo); err != nil {
		serverErr(w)
		return
	}
	if old != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = $1 AND business_id = $2`, *old, p.BusinessID); err != nil {
			serverErr(w)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"photo_id": photo})
}

// deleteProductPhoto quita la foto de un producto. Si no tenía, no es un error.
func (a *API) deleteProductPhoto(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		serverErr(w)
		return
	}
	defer tx.Rollback(ctx)
	var old *int64
	err = tx.QueryRow(ctx, `SELECT photo_id FROM products WHERE id = $1 AND business_id = $2 FOR UPDATE`, id, p.BusinessID).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		serverErr(w)
		return
	}
	if old != nil {
		if _, err := tx.Exec(ctx, `UPDATE products SET photo_id = NULL WHERE id = $1`, id); err != nil {
			serverErr(w)
			return
		}
		if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = $1 AND business_id = $2`, *old, p.BusinessID); err != nil {
			serverErr(w)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		serverErr(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// serveMedia entrega una foto del propio negocio.
func (a *API) serveMedia(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var ctype string
	var data []byte
	err := a.DB.QueryRow(r.Context(), `SELECT content_type, data FROM media WHERE id = $1 AND business_id = $2`, id, p.BusinessID).Scan(&ctype, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		serverErr(w)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Write(data)
}
