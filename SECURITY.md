# Política de seguridad

## Credenciales del escenario de demostración

La semilla (solo base vacía, primer arranque) crea la cuenta `admin` con la
clave documentada `Admin1234!` **sin** cambio obligatorio — existe para poder
operar la demostración pública de un solo paso — y 6 usuarios por rol con
clave inicial `Balanza*2026` **con** cambio obligatorio (Bloque A.1).

**En una instalación real**: cambie la clave de `admin` en el primer uso
(botón «Clave» o `POST /v1/auth/cambiar-clave`) y no exponga el puerto del
Core a redes no confiables (ADR-002: escuche en localhost o use `-tls-auto`
en la LAN de la MIPYME). El demo estático de GitHub Pages/Netlify no contiene
ningún dato real: es una instantánea del escenario ficticio «Cafetería El
Faro» y su autenticación es local al navegador.

## Versiones con soporte

| Versión | Estado |
| ------- | ------ |
| 0.2.x   | soportada (rama `main`) |
| < 0.2   | sin soporte (migrar: respaldo cifrado BLZ2 retrocompatible con BLZ1) |

## Reportar una vulnerabilidad

1. **NO abras un issue público** si el hallazgo puede explotarse.
2. Usa la pestaña **Security → Report a vulnerability** del repositorio
   (private vulnerability reporting de GitHub). Si no te es posible,
   abre un issue titulado «Hallazgo de seguridad — detalles por privado»
   y espera el canal privado.
3. Incluye: componente (`httpapi`, `sqlite`, `seg`, SPA), pasos o PoC,
   impacto estimado (confidencialidad / integridad / disponibilidad) y
   versión afectada.
4. Respuesta objetivo: **72 horas** para acuse; corrección según
   severidad (críticas ≤ 7 días).

## Superficie protegida (resumen)

- **Autenticación**: argon2id (PHC, t=2, m=19 MiB), sesiones firmadas
  HMAC-SHA256 en cookie `HttpOnly; SameSite=Strict`, bloqueo anti
  fuerza bruta (5 intentos → 15 min), cambio de clave obligatorio.
- **Mutaciones**: CSRF sincronizador (`X-Csrf`) + verificación de Origin.
- **Datos personales** (Ley 149/2022): AES-256-GCM con clave propia de
  la unidad; enmascaramiento por rol; exportaciones con finalidad
  registrada en bitácora.
- **Respaldo**: AES-256-GCM con KDF argon2id (formato BLZ2).
- **Transporte**: TLS local autofirmado (`-tls-auto`) + HSTS.
- **Cabeceras**: CSP estricta, nosniff, frame-deny, Referrer-Policy,
  Permissions-Policy, rate limiting con 429 + Retry-After.

Ver el detalle y los **límites honestos** en `docs/seguridad.md`.

## Alcance del análisis

El proyecto se audita con `govulncheck` (base de datos de Go) y pruebas
E2E de seguridad en `internal/pruebas/api_seguridad_test.go`. No se ha
sometido a una auditoría externa de código: cualquier afirmación de
seguridad se limita a lo documentado en `audit-docs/`.
