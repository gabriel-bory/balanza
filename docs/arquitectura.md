# Arquitectura de Balanza (ADR-008: hexágono · v0.2.0)

```mermaid
graph TB
    subgraph Adaptadores["ADAPTADORES (infrastructure)"]
        HTTP["httpapi · REST /v1 + UI embebida<br/>middleware blindar(): CSP, CSRF, rate limit<br/>compresión gzip de respuestas textuales"]
        SQLITE["sqlite · WAL + migraciones 0001-0006<br/>proyecciones CQRS-lite"]
        SEG["seg · claves Ed25519 · sesiones HMAC<br/>CifradorDatos AES-256-GCM (Ley 149)"]
    end

    subgraph Núcleo["NÚCLEO (interior, sin dependencias)"]
        subgraph Servicios["Servicios (capa de aplicación)"]
            REG["Registro · asientos, borradores,<br/>contrapartidas, mayor"]
            FACT["Facturación · emitir/cobrar/anular,<br/>antigüedad, tesorería, flujo"]
            INF["Informes + Cierre · sumas y saldos,<br/>balance, cancelación, congelar"]
            SYNC["Sync + Respaldo + Tasas · paquetes<br/>firmados, AES-256-GCM, RN-06"]
            AFTS["AFT · altas/traslados/bajas +<br/>motor de depreciación (RN-09)"]
            INV["Inventario · kardex a costo<br/>promedio ponderado (RN-10)"]
            NOM["Nómina · conceptos y tasas con<br/>vigencia · Ley 149/2022"]
        end
        subgraph Dominio["Dominio (puro)"]
            AGG["Comprobante · agregado raíz<br/>invariantes INV-*"]
            FACTD["Factura · Cobro · series<br/>bandas de antigüedad"]
            BIT["Bitácora encadenada SHA-256<br/>sellos de comprobante"]
            DIN["Dinero: centavos enteros<br/>multimoneda CUP/USD/MLC"]
            AFTD["AFT · cuota congelada, tope,<br/>resultado de baja"]
            INVD["Kardex · promedio ponderado<br/>INV-EXISTENCIA/INV-STOCK"]
            NOMD["Nómina · AplicarTasa pb,<br/>enmascaramiento Ley 149"]
        end
        PUERTOS["Puertos · Almacen / AlmacenTx<br/>(interfaces del hexágono)"]
    end

    HTTP -->|"puertos.Almacen"| PUERTOS
    SQLITE -->|"implementa"| PUERTOS
    SEG -->|"inyecta clave privada"| SYNC
    SEG -->|"puertos.Cifrador (AES-256-GCM)"| NOM
    Servicios -->|"usan"| Dominio
    Servicios -->|"dependen de"| PUERTOS
    REG -.->|"misma ruta de verdad"| FACT
    FACT -.->|"asiento automático"| REG

    classDef adaptador fill:#F7EBDD,stroke:#C77D2E,color:#1C2B28
    classDef nucleo fill:#E3EFED,stroke:#0E5E56,color:#1C2B28
    classDef dominio fill:#E6F2E7,stroke:#2E7D32,color:#1C2B28
    class HTTP,SQLITE,SEG adaptador
    class REG,FACT,INF,SYNC,AFTS,INV,NOM,PUERTOS nucleo
    class AGG,FACTD,BIT,DIN,AFTD,INVD,NOMD dominio
```

## Regla de oro del hexágono

Las dependencias apuntan **siempre hacia adentro**: los adaptadores conocen los
puertos y el dominio; el dominio no conoce SQLite ni HTTP. La facturación
**nunca** escribe en el libro por su cuenta: construye su asiento automático y
lo registra por el mismo camino del comprobante manual (INV-* o nada).

## Ciclo de vida del comprobante (libro de solo anexión, ADR-004)

```mermaid
stateDiagram-v2
    [*] --> Borrador: editor con validación en vivo
    Borrador --> Registrado: Registrar (consume correlativo + sello)
    Borrador --> [*]: Descartar (única salida sin rastro)
    Registrado --> Contrapartido: Emitir contrapartida (inversión)
    Contrapartido --> [*]
    note right of Registrado
        INV-INMUT: no se edita ni borra.
        El sello SHA-256 cubre fecha, usuario
        y todos los movimientos con tasas.
    end note
```

## Ciclo de vida de la factura

```mermaid
stateDiagram-v2
    [*] --> Emitida: numeración consecutiva (RN-05)
    Emitida --> Parcial: cobro/pago parcial
    Parcial --> Parcial: más cobros (INV-COBRO protege el saldo)
    Parcial --> Cobrada: venta saldada
    Parcial --> Pagada: compra saldada
    Emitida --> Cobrada: cobro total
    Emitida --> Pagada: pago total
    Emitida --> Anulada: contrapartida (sin cobros)
    Parcial --> Anulada: bloqueado si hay cobros (INV-FACTURA)
    Anulada --> [*]: el número no se reutiliza
```


## Hardening y módulos v0.2.0 (iteración 1 de producción)

- **Adaptador `seg`**: argon2id PHC (`HashClave`/`VerificarClave`), gestor de
  sesiones con tokens firmados HMAC-SHA256 (cookie `HttpOnly;
  SameSite=Strict`), bloqueo anti-fuerza-bruta y generación de certificado
  X.509 autofirmado (ECDSA P-256) para `-tls-auto`.
- **Puerto `AlmacenSesiones`**: persistencia de credenciales y sesiones;
  implementado por el mismo adaptador SQLite sin que el núcleo conozca HTTP.
- **Servicio `AFT`** (`internal/nucleo/servicios/aft.go`): agregado de
  activos fijos con altas/traslados/bajas; cada operación compone
  `Registro.PrepararParaRegistro` + `Registro.RegistrarEnTx` para escribir
  libro + submayor + bitácora en UNA transacción (hexágono intacto: el
  dominio no conoce SQLite ni HTTP).
- **Motor `DepreciarMes`**: función pura del listado de activos (regla del
  mes siguiente al alta y tope INV-AFT); el cierre la invoca dentro de su
  transacción mensual.
- **Catálogo MINFP**: versión firmada (RES-494/16, NCIF Sección IV) con
  grupos 100–900 y vigencia temporal; `GET /v1/minfp[/verificar]`.
- **Respaldo BLZ2**: AES-256-GCM con KDF argon2id y sal en cabecera;
  lectura retrocompatible BLZ1 (v0.1.0).
