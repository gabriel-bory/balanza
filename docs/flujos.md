# Flujos de negocio de extremo a extremo

## Flujo comercial completo: facturación → contabilidad → finanzas

```mermaid
flowchart TB
    INI([ El contador abre Balanza ]) --> P{Panel:<br/>¿cartera vencida?}
    P -->|sí| CAR[Finanzas: matriz de antigüedad<br/>y cuadre con submayor]
    P -->|no| EMIS

    subgraph EMISIÓN["1 · Facturación (facturacion.feature)"]
        EMIS[Nueva factura<br/>cliente + líneas + condición] --> VALID[Validación en vivo contra el Core<br/>INV-SERIE · INV-FACTURA · INV-TASA]
        VALID -->|contado| ASIENTO_C[Asiento: Caja/Banco · Ingresos]
        VALID -->|crédito| ASIENTO_R[Asiento: CxC 11301000/11302000 · Ingresos]
        ASIENTO_C & ASIENTO_R --> SELLADO[Correlativo A01-2026-XXXX<br/>sello SHA-256 · bitácora]
    end

    SELLADO --> COBRO

    subgraph TESORERÍA["2 · Cobros y pagos"]
        COBRO[Registrar cobro<br/>medio limitado a la moneda] --> INV2{INV-COBRO:<br/>importe ≤ saldo}
        INV2 -->|parcial| PARC[Estado: parcial<br/>asiento CxC → Caja/Banco]
        INV2 -->|total| SALD[Estado: cobrada/pagada]
    end

    COBRO --> LIBRO

    subgraph CONTABILIDAD["3 · Contabilidad"]
        LIBRO[Comprobantes y mayor<br/>libro de solo anexión] --> MAYOR[Mayor 11301000:<br/>cada factura y cobro con saldo]
        MAYOR --> INFORMES[Informes NCIF<br/>sumas y saldos · balance · resultados]
        LIBRO -->|error| CTP[Contrapartida<br/>invierte el asiento original]
    end

    INFORMES --> FIN

    subgraph FINANZAS["4 · Finanzas"]
        FIN[Antigüedad 0-30/31-60/61-90/+90<br/>por cliente × moneda] --> CUADRE{¿facturas = submayor?<br/>cuentas 113/411}
        CUADRE --> CIERRE_MES
    end

    subgraph CIERRE["5 · Ciclo contable"]
        CIERRE_MES[Cierre guiado<br/>checklist → depreciación → cancelación] --> ESTADOS[Estados NCIF sellados] --> CONGELAR[Congelar ejercicio<br/>sello final + apertura 2027]
    end

    CONGELAR --> SYNC

    subgraph DISTRIBUCIÓN["6 · Distribución y resguardo"]
        SYNC[Paquete firmado Ed25519<br/>por USB/correo diferido] --> IMPORTAR[Servidor: revalida INV-*<br/>idempotente por UUID]
        BAK[Respaldo AES-256-GCM<br/>VACUUM INTO + verificación] --> REST[Restauración verifica<br/>ANTES de tocar la base viva]
    end
```

## Corrección de errores: contrapartida (ADR-004)

```mermaid
sequenceDiagram
    actor U as Contador
    participant UI as Editor/UI
    participant N as Núcleo (Registro)
    participant L as Libro (solo anexión)
    participant B as Bitácora

    U->>UI: detecta error en CB-2026-0451
    UI->>UI: intenta editar → INV-INMUT (el libro no se edita)
    U->>UI: «Emitir contrapartida» + motivo
    UI->>N: POST contrapartida(motivo)
    N->>N: invierte débitos/créditos
    N->>L: inserta comprobante tipo contrapartida
    N->>L: marca original como contrapartido
    N->>B: entrada encadenada (usuario, motivo, hash)
    N-->>UI: CB-2026-0452 enlazado al 0451
    Note over L: El histórico queda intacto y auditable.
```

## Sincronización store-and-forward (ADR-005)

```mermaid
sequenceDiagram
    participant S as Sucursal (offline)
    participant P as Paquete JSON
    participant C as Cafetería El Faro

    S->>P: exporta comprobantes + eventos + firma Ed25519
    Note over P: viaje físico: USB / correo diferido
    P->>C: POST /v1/sync/paquetes
    C->>C: verifica firma (400 SYNC-FIRMA si falsificada)
    C->>C: UUID ¿ya aplicado? → 200 idempotente sin cambios
    C->>C: revalida INV-* contra el contexto LOCAL
    alt tasa divergente
        C->>C: registra + NotaDiferencia (no bloquea)
    else invariante violada
        C->>C: rechaza ese comprobante (todo-o-nada)
    end
    C-->>P: aplicados / omitidos / notas de diferencia
```


## Flujo AFT (v0.2.0 · activos_fijos.feature)

```mermaid
sequenceDiagram
    participant U as Contador
    participant A as Servicio AFT
    participant R as Registro (núcleo)
    participant S as SQLite (AlmacenTx)
    U->>A: DarAlta (EQ-100, 12000.00, 60 meses, compra)
    A->>R: PrepararParaRegistro (asiento D activo / C banco)
    R-->>A: comprobante validado (INV ya verificadas)
    A->>S: Tx { InsertarActivoFijo + RegistrarEnTx + InsertarMovimientoAFT }
    S-->>U: alta atómica: libro + submayor + bitácora
    Note over S: CerrarMes(mes N): DepreciarMes filtra<br/>(mes siguiente al alta, tope valor original)<br/>y acumula dep_acumulada + movimientos en la misma Tx
    U->>A: DarBaja (acta obligatoria)
    A->>A: CalcularBaja (acumulada, VEL, pérdida/ganancia)
    A->>S: Tx { comprobante de baja + estado=baja + movimientos }
```

## Flujo de sesión (v0.2.0 · Bloque A)

```mermaid
sequenceDiagram
    participant N as Navegador
    participant H as httpapi (blindar → proteger)
    participant G as GestorSesiones (seg)
    participant S as SQLite
    N->>H: POST /v1/auth/login {usuario, clave}
    H->>G: Login(ctx, …)
    G->>S: CredencialesPorNombre → argon2id verify
    G->>S: CrearSesion (hash token + CSRF + expira)
    G-->>N: cookie HttpOnly + {csrf, rol, debe_cambiar_clave}
    N->>H: POST /v1/comprobantes (cookie + X-Csrf)
    H->>G: Validar(ctx, cookie) → firma HMAC + expiración
    H->>H: X-Csrf == CSRF de sesión → handler con identidad
```

## Flujo de inventarios (v0.2.0 · Bloque C · inventario.feature)

```mermaid
flowchart TB
    E["Entrada por compra<br/>cantidad × costo unitario"] --> P["Recalcular promedio móvil<br/>(existencia·prom + entrada·costo) / total"]
    S["Salida / consumo"] --> V["Valorizar al promedio VIGENTE<br/>INV-EXISTENCIA si cantidad > existencia"]
    P --> K["Kardex (solo anexión)<br/>congela existencia y promedio"]
    V --> K
    K --> CB["Comprobante en UNA transacción<br/>D inventario / C proveedor o medio"]
    F["Conteo físico<br/>(148 vs 150 en libro)"] --> AJ["Ajuste: Pendiente de aprobación"]
    AJ -->|"segundo usuario distinto"| AJP["Aprobado: comprobante de diferencia<br/>2 kg × 135,00 = 270,00 CUP"]
    AJ -->|"mismo solicitante"| RECH["INV-AJUSTE rechazado"]
    AJP --> BIT["Bitácora encadenada<br/>con AMBOS usuarios"]
```

## Flujo de nómina (v0.2.0 · Bloque D · nomina.feature · Ley 149/2022)

```mermaid
flowchart TB
    TR["Trabajadores activos<br/>identidad AES-256-GCM"] --> PR["Procesar (rol Nómina)<br/>tasas vigentes al período"]
    CT["Catálogo firmado<br/>conceptos + tasas con vigencia"] --> PR
    PR --> LN["Líneas por trabajador<br/>devengo − retenciones = neto"]
    LN --> CO["Contabilizar: comprobante<br/>gastos por centro + pasivos"]
    CO --> EST["Estado: Contabilizada<br/>(noviembre intacta ante cambios de tasa)"]
    RP["Reporte por rol"] -->|"Nómina"| DET["Detalle individual descifrado"]
    RP -->|"Gerencia / resto"| TOT["Solo totales por concepto y centro"]
    EX["Exportación (Auditor)"] --> FI["Finalidad obligatoria"] --> MIN["Mínimo necesario: identidad<br/>enmascarada, sin salarios"] --> BIT2["Bitácora + registro de accesos"]
```
