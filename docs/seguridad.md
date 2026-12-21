# Seguridad e integridad (FASE 2 · OWASP Top 10 / ASVS)

## Superficie y modelo de amenaza

Balanza es un **binario local** que sirve API y UI en el navegador del propio
equipo (ADR-002). La red a considerar es la del establecimiento; el atacante
más realista es un script malicioso en otra pestaña del navegador o un usuario
sin permisos que intenta escribir.

## Blindaje implementado (middleware `blindar`)

| Control | OWASP | Implementación | Prueba |
| --- | --- | --- | --- |
| Cabeceras de seguridad | A05 | CSP (`script-src 'self'`, sin `unsafe-inline` de scripts), `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, `Cache-Control: no-store` en `/v1/` | `TestSeguridadCabeceras` |
| Anti-CSRF | A01 | Mutaciones con `Origin` ajeno al Host → **403 ORIGEN**; uso local sin Origin permitido | `TestSeguridadCSRFOrigenCruzado` |
| Content-Type estricto | A01 | POST/PUT/PATCH/DELETE con cuerpo exige `application/json` → **415 TIPO** | `TestSeguridadContentType` |
| Rate limiting | A04/A07 | Cubo de fichas por IP (ráfaga 120, recarga 12/s) → **429 LIMITE** + `Retry-After` | `TestSeguridadLimiteTasa` |
| Inyección SQL | A03 | 100 % consultas con placeholders `?`; SQL dinámico solo por filtros fijos auditados (G201/G202 revisadas) | `TestSeguridadInyeccionSQL` |
| XSS | A03 | API siempre `application/json`; la UI escapa TODO render (`esc()`); CSP sin scripts inline | `TestSeguridadXSSPersistido` + E2E |
| CSV injection | A03 | `csvCampo()`: entrecomillado RFC 4180 + neutralización de `= + @` y `-` no numérico | E2E (CSV sin `=SUM`) |
| Cuerpos deformes | A04 | JSON inválido/vacío/tipo incorrecto → **400** con envoltura canónica; límite 4 MiB | `TestSeguridadCuerposDeformes` |
| Fuga de información | A09 | 404 canónico en JSON para rutas `/v1/` desconocidas; el error 500 nunca expone SQL | `TestSeguridadRutasInexistentes` |
| Dependencias | A06 | `govulncheck` en el pipeline: **0 vulnerabilidades** (Go 1.26.12) | certificación |

## Integridad contable (no es «seguridad de red», es la del libro)

| Garantía | Mecanismo |
| --- | --- |
| Solo anexión | No existe UPDATE/DELETE de comprobantes registrados; corrección = contrapartida |
| Inmutabilidad verificable | Sello SHA-256 por comprobante (fecha, usuario, movimientos con tasas) |
| Auditoría irrefutable | Bitácora encadenada `hash_actual = SHA256(entrada + hash_previo + …)`; la UI verifica la cadena completa y reporta la primera entrada rota |
| Autoría | Cada acción lleva usuario; las denegaciones también se auditan |
| Paquetes de sincronización | Firma Ed25519 verificada antes de aplicar; rechazo íntegro si la firma no cuadra; idempotencia por UUID |
| Respaldo | AES-256-GCM con nonce aleatorio por cifrado + SHA-256 del volcado; restauración verifica ANTES de tocar la base viva |

## Hardening de producción v0.2.0 (Bloque A — implementado)

Los tres límites anteriores quedaron resueltos en la iteración 1 de la
transición a producción:

| Control | Implementación v0.2.0 | Prueba |
| --- | --- | --- |
| Autenticación | `POST /v1/auth/login/logout/cambiar-clave`; claves **argon2id PHC** (t=2, m=19 456 KiB, p=1, sal 16 B, OWASP); sesión firmada **HMAC-SHA256** en cookie `HttpOnly; SameSite=Strict` con expiración `-sesion-horas` (1–24 h); cambio obligatorio de clave inicial (`403 CLAVE_INICIAL` hasta completarlo); bloqueo 5 intentos → 15 min; mensaje único anti-enumeración; `X-Usuario` retirada | `TestSeguridadLoginArgon2` |
| Expiración/revocación | Expiración validada en cada petición; logout revoca en servidor (cookie muerta de inmediato) | `TestSeguridadSesionExpirada` |
| CSRF sincronizador | Mutaciones exigen `X-Csrf` = token de la sesión (capa 2 sobre Origin de `blindar`) | `TestSeguridadCSRFSincronizador` |
| KDF del respaldo | **argon2id** (t=2, m=64 MiB) con sal de 16 B en cabecera BLZ2; lectura retrocompatible BLZ1 v0.1.0 | `TestRespaldoArgon2id` |
| TLS local | `-tls-auto`: X.509 autofirmado ECDSA P-256 (SAN localhost + hostname + IPs de LAN, 825 días, claves 0600); `-tls-cert/-tls-key` para par propio; HSTS al activar | arranque + smoke |

La identidad de la sesión se relee en cada petición (rol y bloqueo siempre
vigentes) y el intento de login fallido se audita en la bitácora encadenada
(sin la clave, nunca).

## Límites honestos actuales (iteración 2)

- **Sesiones**: no hay límite global de sesiones concurrentes por usuario ni
  lista de sesiones activas administrable (propio de la iteración 2).
- **TLS**: el certificado autofirmado exige aceptar la excepción una vez por
  equipo de la LAN (sin PKI interna en el alcance).
- **Auditoría de datos sensibles**: el enmascaramiento por rol y el cifrado
  en reposo de datos personales llegan con la nómina (Ley 149/2022,
  iteración 2).

## Protección de datos personales (v0.2.0 · Ley 149/2022 · Bloque D)

| Control | Implementación | Prueba |
| --- | --- | --- |
| Cifrado en reposo de la identidad | Nombre y CI de los trabajadores se sellan con **AES-256-GCM** (nonce aleatorio por registro, tag autenticado) ANTES de persistir; el almacén solo ve BLOB opacos | `TestNominaAntecedentes` |
| Custodia de la clave | 32 bytes CSPRNG en `datos/clave-datos.key` (permisos 0600), fuera de la base; se genera en el primer arranque y sobrevive rearranques | smoke test `-resembrar` |
| Enmascaramiento por rol | Solo el rol **Nómina** ve nombres, identidades y salarios individuales; los demás roles reciben totales agregados (`VeNominaIndividual`) | `TestNominaGerenciaSoloVeTotales` |
| Principio de mínimo necesario | La exportación entrega identidad enmascarada (`Yoandra P. R.` / `91********2`) y NINGÚN salario individual | `TestNominaLey149ExportacionDatos` |
| Finalidad obligatoria | Toda exportación exige registrar la finalidad (≥ 10 caracteres) y queda en `nom_acceso_datos` + bitácora encadenada | ídem + E2E |
| Roles con competencia | Exportan solo Auditor y Administrador; Nómina administra; Gerencia consulta totales; el resto no accede | `TestNominaAPIMascaraPorRol` |
