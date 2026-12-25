# Sesión 2026-11-28 (pruebas)

- **Qué se pidió:** arreglar `TestHoldExpiresAndMovesWithTheVisitor`, `TestMPOAuthCallback` y `TestArcoRequestFlow`.
- **Qué se hizo:** las tres fallaban por la prueba, no por el producto. Dos mezclaban el reloj fijo (`a.now()`) con el real o el de PostgreSQL; ARCO formateaba la fecha en la zona del equipo y no en UTC. Cambiaron solo los tres `_test.go` (commit `6fc0a8f`, hecho fuera de la sesión que los editó).
- **Cómo se probó:** `go vet`, `go build` y `go test ./... -count=1` pasan con PostgreSQL 18 temporal. En una copia con el producto roto a propósito, las tres pruebas fallan.
- **Pendiente / dudas:** en pruebas, mover el reloj con `a.now()` y comparar fechas en UTC.
