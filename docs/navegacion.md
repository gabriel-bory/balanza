# Mapa de navegación, rutas y permisos por rol

## Estructura de la SPA (27 vistas, anclas hash)

```mermaid
flowchart LR
    subgraph Operar
        PANEL["#panel<br/>KPIs, períodos, últimos"]
        COMPROBANTES["#comprobantes<br/>filtro fecha/tipo/estado"]
        NUEVO["#nuevo<br/>editor con cuadre en vivo"]
    end
    subgraph "Vender y cobrar"
        FACTURAS["#facturas<br/>cartera con saldos y bandas"]
        NUEVAFAC["#nuevafactura<br/>asiento automático previsto"]
        COBROS["#cobros<br/>tesorería enlazada"]
        FINANZAS["#finanzas<br/>antigüedad + cuadre + flujo"]
    end
    subgraph Analizar
        CUENTAS["#cuentas<br/>PUC firmado por clases"]
        MAYOR["#mayor/cuenta<br/>submayor con saldo"]
        INFORMES["#informes<br/>NCIF · CSV · impresión"]
    end
    subgraph "Ciclo contable"
        ACTIVOS["#activos<br/>submayor AFT solo anexión"]
        NUEVOAF["#nuevoactivo<br/>alta con asiento previsto"]
        ACTIVO["#activo/:id<br/>historia + traslado + baja"]
        INVENTARIO["#inventario<br/>kardex a costo promedio"]
        ARTICULO["#articulo/:codigo<br/>ficha con saldos valorizados"]
        NOMINA["#nomina[/:mes]<br/>por rol: totales o detalle"]
        CIERRE["#cierre<br/>stepper guiado 5 pasos"]
        TASAS["#tasas<br/>historial vigente RN-06"]
        SYNC["#sync<br/>paquetes Ed25519"]
        RESPALDO["#respaldo<br/>AES-256-GCM + re-siembra"]
    end
    subgraph "Sesión (v0.2.0)"
        LOGIN["#login<br/>acceso con sesión firmada"]
        CLAVE["#cambioclave<br/>cambio obligatorio inicial"]
    end
    subgraph Supervisar
        BITACORA["#bitacora<br/>cadena SHA-256"]
        VALIDADOR["#validador<br/>errores canónicos en vivo"]
        AYUDA["#ayuda<br/>recorrido + auditoría N&N"]
    end

    PANEL --> COMPROBANTES --> NUEVO
    PANEL --> FACTURAS
    FACTURAS --> NUEVAFAC
    FACTURAS --> DETALLE_F["#factura/:id<br/>documento imprimible"]
    COMPROBANTES --> DETALLE_C["#detalle/:id<br/>asiento + contrapartida"]
    DETALLE_F --> COBROS
    DETALLE_F --> DETALLE_C
    PANEL --> FINANZAS
    FINANZAS --> MAYOR
    CUENTAS --> MAYOR
    INFORMES --> INFORMES
```

En móvil (≤900px) la barra lateral se convierte en **drawer deslizante** con
botón ☰, velo táctil y cierre con Esc o al navegar.

## Estados de la aplicación

| Estado | Dónde se ve | Respuesta del sistema |
| --- | --- | --- |
| Carga | todas las vistas | esqueleto animado (#cargando) + aria-busy |
| Vacío | listas con filtros sin resultados | fila «Sin resultados» + guía |
| Error 404 | detalle inexistente | bloque con título, código, ayuda y 2 salidas de rescate |
| Error de red | Core detenido | portada «¿Está el Core corriendo?» con instrucción |
| Validación | editores | botón deshabilitado + diagnóstico INV-* en vivo |
| Éxito | acciones | toast + re-render con sello/etiqueta |

## Permisos por rol (seguridad.feature)

```mermaid
flowchart TB
    subgraph Roles
        CONTADOR["Contador"]
        TESORERO["Tesorero"]
        ADMIN["Administrador"]
        AUDITOR["Auditor"]
        SINCSVC["Sincronización (servicio)"]
    end

    REG["registrar comprobantes<br/>y facturas"]
    CERRAR["cerrar mes · cancelación<br/>· estados · congelar"]
    REABRIR["reabrir período cerrado<br/>(motivo auditable)"]
    LEER["consultar todo<br/>(solo lectura)"]
    IMPORTAR["importar paquetes firmados"]

    CONTADOR --> REG
    CONTADOR --> CERRAR
    TESORERO --> REG
    ADMIN --> REG
    ADMIN --> CERRAR
    ADMIN --> REABRIR
    AUDITOR --> LEER
    SINCSVC --> IMPORTAR
    SINCSVC --> REG

    style AUDITOR fill:#F9E8E6,stroke:#B3261E
    style ADMIN fill:#E6F2E7,stroke:#2E7D32
    style CONTADOR fill:#E3EFED,stroke:#0E5E56
    style TESORERO fill:#E3EFED,stroke:#0E5E56
    style SINCSVC fill:#F7EBDD,stroke:#C77D2E
```

| Acción | Contador | Tesorero | Administrador | Auditor |
| --- | :-: | :-: | :-: | :-: |
| Registrar comprobantes / facturas / cobros | ✓ | ✓ | ✓ | **403** |
| Cerrar mes, cancelación, estados, congelar | ✓ | — | ✓ | **403** |
| Reabrir período cerrado | — | — | ✓ | **403** |
| Leer todo (mayor, informes, bitácora) | ✓ | ✓ | ✓ | ✓ |

Cada denegación queda **auditada en bitácora** (usuario, acción, momento).
