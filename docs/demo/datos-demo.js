// ═══════════════════════════════════════════════════════════════════════════
// Balanza · Datos del demo estático (docs/demo/datos-demo.js).
//
// Instantánea REAL de la API del Core v0.2.1, capturada con el binario de
// producción sobre el escenario de demostración «Cafetería El Faro» (semilla
// idempotente, ejercicio 2026). No hay cifras inventadas ni maquilladas: cada
// bloque proviene del endpoint indicado y se incrusta tal cual lo devolvió
// el servidor. El demo no llama a la red: todo está aquí.
//
// Capturas: scripts/instanciar_demo.sh · scripts/instanciar_demo_rrhh.sh
// ═══════════════════════════════════════════════════════════════════════════
"use strict";

const DATOS = {
  // Procedencia: GET /v1/panel?ejercicio=e2026…
  panel: {
    "bitacora_integra": true,
    "panel": {
      "ejercicio": "2026",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_actual": "Diciembre",
      "comprobantes_periodo": 15,
      "comprobantes_anio": 165,
      "total_debitos_cup": 167933701,
      "total_creditos_cup": 167933701,
      "descuadre": 0,
      "ingresos_anio": 75327875,
      "gastos_anio": 19955826,
      "utilidad_anio": 55372049,
      "caja_banco": 55960875,
      "cuentas_por_cobrar": 26197000,
      "cuentas_por_pagar": 12760000,
      "outbox_pendientes": 166,
      "bitacora_entradas": 189,
      "catalogo_version": "PUC-2026.2-demo",
      "saldo_por_mes": [
        {
          "mes": "01",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "02",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "03",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "04",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "05",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "06",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "07",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "08",
          "ingresos": 2521075,
          "gastos": 1814166
        },
        {
          "mes": "09",
          "ingresos": 2781075,
          "gastos": 1814166
        },
        {
          "mes": "10",
          "ingresos": 2941075,
          "gastos": 1814166
        },
        {
          "mes": "11",
          "ingresos": 3021075,
          "gastos": 1814166
        },
        {
          "mes": "12",
          "ingresos": 46416050,
          "gastos": 0
        }
      ],
      "ultimos": null,
      "ventas_mes": 46416050,
      "facturas_pendientes": 7,
      "por_cobrar_facturas": 26197000,
      "facturas_vencidas": 3,
      "importe_vencido": 880000
    },
    "ultimos": [
      {
        "id": "01a29eff-e595-7699-a453-bd2fc1497aec",
        "etiqueta": "CB-2026-0145",
        "tipo": "operaciones",
        "numero_secuencial": 145,
        "fecha": "2026-12-17",
        "estado": "registrado",
        "descripcion": "Cobro de A01-2026-0020 · C-0142",
        "moneda": "CUP",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "b1c780dd73974afec980b51e8f05cf7a36c26a5567038ada34ca855b69328eaa",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11500000",
            "nombre_cuenta": "Banco BPA · cuenta en CUP",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "4000.00",
            "credito": "0.00",
            "tasa": "1.00",
            "debito_cup": "4000.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "11301000",
            "nombre_cuenta": "Clientes nacionales",
            "tercero": "C-0142",
            "centro": "",
            "moneda": "CUP",
            "debito": "0.00",
            "credito": "4000.00",
            "tasa": "1.00",
            "debito_cup": "0.00",
            "credito_cup": "4000.00"
          }
        ],
        "total_debe_cup": "4000.00",
        "total_haber_cup": "4000.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e594-7ee9-953e-ce76ce5174f3",
        "etiqueta": "CB-2026-0144",
        "tipo": "operaciones",
        "numero_secuencial": 144,
        "fecha": "2026-12-15",
        "estado": "registrado",
        "descripcion": "Factura A01-2026-0000 · C-0142 · Catering de la clausura anual",
        "moneda": "CUP",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "423f6f7ef6d6bbe7da958e2de88528a48322fcd0efb1097ad4d200bdc1dc87a4",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11301000",
            "nombre_cuenta": "Clientes nacionales",
            "tercero": "C-0142",
            "centro": "",
            "moneda": "CUP",
            "debito": "9120.00",
            "credito": "0.00",
            "tasa": "1.00",
            "debito_cup": "9120.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "51100000",
            "nombre_cuenta": "Ingresos por servicios gastronómicos",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "0.00",
            "credito": "9120.00",
            "tasa": "1.00",
            "debito_cup": "0.00",
            "credito_cup": "9120.00"
          }
        ],
        "total_debe_cup": "9120.00",
        "total_haber_cup": "9120.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e596-754f-926e-dafb1fa34d7e",
        "etiqueta": "CB-2026-0148",
        "tipo": "operaciones",
        "numero_secuencial": 148,
        "fecha": "2026-12-12",
        "estado": "registrado",
        "descripcion": "Ventas de servicios gastronómicos (contado) · día 12",
        "moneda": "CUP",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "d6e7df77d927def7777e1bf76f7e399b38897a6ede226703d24d3418e90f968b",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11100000",
            "nombre_cuenta": "Caja en CUP",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "7300.00",
            "credito": "0.00",
            "tasa": "1.00",
            "debito_cup": "7300.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "51100000",
            "nombre_cuenta": "Ingresos por servicios gastronómicos",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "0.00",
            "credito": "7300.00",
            "tasa": "1.00",
            "debito_cup": "0.00",
            "credito_cup": "7300.00"
          }
        ],
        "total_debe_cup": "7300.00",
        "total_haber_cup": "7300.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e593-7062-adda-d3d7ab9b0c52",
        "etiqueta": "CB-2026-0143",
        "tipo": "operaciones",
        "numero_secuencial": 143,
        "fecha": "2026-12-12",
        "estado": "registrado",
        "descripcion": "Factura A01-2026-0000 · C-0157 · Tour gastronómico del fin de semana",
        "moneda": "USD",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "1a99997ae5bbf53c244d65ba1b2bd2093863f1d7523fb63dcb0c06a9dd67c113",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11302000",
            "nombre_cuenta": "Clientes por ventas en divisas",
            "tercero": "C-0157",
            "centro": "",
            "moneda": "USD",
            "debito": "260.00",
            "credito": "0.00",
            "tasa": "940.00",
            "debito_cup": "244400.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "51100000",
            "nombre_cuenta": "Ingresos por servicios gastronómicos",
            "tercero": "",
            "centro": "",
            "moneda": "USD",
            "debito": "0.00",
            "credito": "260.00",
            "tasa": "940.00",
            "debito_cup": "0.00",
            "credito_cup": "244400.00"
          }
        ],
        "total_debe_cup": "244400.00",
        "total_haber_cup": "244400.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e593-78da-9d63-6e438ca57df6",
        "etiqueta": "CB-2026-0142",
        "tipo": "operaciones",
        "numero_secuencial": 142,
        "fecha": "2026-12-12",
        "estado": "registrado",
        "descripcion": "Cobro de A01-2026-0018 · C-0142",
        "moneda": "MLC",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "fcdbc99fdccb0238ab5c523e47994eb98542706292991ffb44eea1a3cbb40e72",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11600000",
            "nombre_cuenta": "Banco BPA · cuenta en MLC",
            "tercero": "",
            "centro": "",
            "moneda": "MLC",
            "debito": "80.00",
            "credito": "0.00",
            "tasa": "940.00",
            "debito_cup": "75200.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "11302000",
            "nombre_cuenta": "Clientes por ventas en divisas",
            "tercero": "C-0142",
            "centro": "",
            "moneda": "MLC",
            "debito": "0.00",
            "credito": "80.00",
            "tasa": "940.00",
            "debito_cup": "0.00",
            "credito_cup": "75200.00"
          }
        ],
        "total_debe_cup": "75200.00",
        "total_haber_cup": "75200.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e596-74ad-bc28-b3d97d40b325",
        "etiqueta": "CB-2026-0149",
        "tipo": "operaciones",
        "numero_secuencial": 149,
        "fecha": "2026-12-11",
        "estado": "registrado",
        "descripcion": "Pago de C01-2026-0001 · P-0071",
        "moneda": "CUP",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "8d7212dabdab7110007cb7ad96b3d33d069ce68b687527c8546346411f9cf02a",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "41100000",
            "nombre_cuenta": "Proveedores nacionales",
            "tercero": "P-0071",
            "centro": "",
            "moneda": "CUP",
            "debito": "15000.00",
            "credito": "0.00",
            "tasa": "1.00",
            "debito_cup": "15000.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "11500000",
            "nombre_cuenta": "Banco BPA · cuenta en CUP",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "0.00",
            "credito": "15000.00",
            "tasa": "1.00",
            "debito_cup": "0.00",
            "credito_cup": "15000.00"
          }
        ],
        "total_debe_cup": "15000.00",
        "total_haber_cup": "15000.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e592-792c-9194-e90fb4a7bec8",
        "etiqueta": "CB-2026-0141",
        "tipo": "operaciones",
        "numero_secuencial": 141,
        "fecha": "2026-12-10",
        "estado": "registrado",
        "descripcion": "Factura A01-2026-0000 · C-0142 · Almuerzos Convenio Malecón SRL · cobro en MLC",
        "moneda": "MLC",
        "usuario": "dania",
        "contraparte_de": "",
        "sello": "107d2ee0fe10102eec1f3aa3395c80be8591646a976d5df79d674c8985775d43",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "11302000",
            "nombre_cuenta": "Clientes por ventas en divisas",
            "tercero": "C-0142",
            "centro": "",
            "moneda": "MLC",
            "debito": "80.00",
            "credito": "0.00",
            "tasa": "940.00",
            "debito_cup": "75200.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "51100000",
            "nombre_cuenta": "Ingresos por servicios gastronómicos",
            "tercero": "",
            "centro": "",
            "moneda": "MLC",
            "debito": "0.00",
            "credito": "80.00",
            "tasa": "940.00",
            "debito_cup": "0.00",
            "credito_cup": "75200.00"
          }
        ],
        "total_debe_cup": "75200.00",
        "total_haber_cup": "75200.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      },
      {
        "id": "01a29eff-e598-7c6a-acf3-2eb694dc69a0",
        "etiqueta": "CB-2026-0151",
        "tipo": "operaciones",
        "numero_secuencial": 151,
        "fecha": "2026-12-09",
        "estado": "registrado",
        "descripcion": "Factura C01-2026-0000 · P-0031 · Compra de utensilios a Importadora del Golfo (corregida)",
        "moneda": "CUP",
        "usuario": "ernesto",
        "contraparte_de": "",
        "sello": "e30f5360a06662530b9f67e34fb6a8a1fefef6b8af5df25494e3633c8d6ede85",
        "creado_en": "2026-12-22T18:25:00Z",
        "movimientos": [
          {
            "linea": 1,
            "cuenta": "12500000",
            "nombre_cuenta": "Útiles y herramientas en uso",
            "tercero": "",
            "centro": "",
            "moneda": "CUP",
            "debito": "850.00",
            "credito": "0.00",
            "tasa": "1.00",
            "debito_cup": "850.00",
            "credito_cup": "0.00"
          },
          {
            "linea": 2,
            "cuenta": "41100000",
            "nombre_cuenta": "Proveedores nacionales",
            "tercero": "P-0031",
            "centro": "",
            "moneda": "CUP",
            "debito": "0.00",
            "credito": "850.00",
            "tasa": "1.00",
            "debito_cup": "0.00",
            "credito_cup": "850.00"
          }
        ],
        "total_debe_cup": "850.00",
        "total_haber_cup": "850.00",
        "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
        "periodo_id": "p202612-0000-7000-8000-000000000001"
      }
    ]
  },

  // Procedencia: GET /v1/ejercicios/{id}/cierre
  cierre: {
    "ejercicio": {
      "anio": 2026,
      "estado": "abierto",
      "id": "e2026000-0000-7000-8000-000000000001",
      "sello": ""
    },
    "meses_cerrados": 11,
    "pasos": [
      {
        "estado": "pendiente",
        "nombre": "checklist",
        "titulo": "Lista de verificación"
      },
      {
        "estado": "pendiente",
        "nombre": "cerrar_mes",
        "titulo": "Cerrar los doce meses"
      },
      {
        "estado": "pendiente",
        "nombre": "cancelacion",
        "titulo": "Cancelación de resultados"
      },
      {
        "estado": "pendiente",
        "nombre": "estados",
        "titulo": "Estados financieros NCIF"
      },
      {
        "estado": "pendiente",
        "nombre": "congelar",
        "titulo": "Congelar el ejercicio"
      }
    ],
    "pendientes": [
      {
        "tipo": "borrador",
        "ref": "01a29eff-e598-7076-9e27-a7206ec12f6c",
        "detalle": "Comprobante en borrador (Ajuste de inventario fin de año (borrador en revisión)) del 2026-12-14",
        "mes": 12
      },
      {
        "tipo": "conciliacion",
        "ref": "cp000001-0000-7000-8000-000000000001",
        "detalle": "Conciliación bancaria sin clasificar: Cargo bancario del 12-12 no identificado (BPA) (1567.40 CUP)",
        "mes": 12
      },
      {
        "tipo": "conciliacion",
        "ref": "cp000001-0000-7000-8000-000000000002",
        "detalle": "Conciliación bancaria sin clasificar: Depósito en tránsito del 14-12 (venta del fin de semana) (9800.00 CUP)",
        "mes": 12
      }
    ],
    "periodos": [
      {
        "estado": "cerrado",
        "id": "p202601-0000-7000-8000-000000000001",
        "mes": 1
      },
      {
        "estado": "cerrado",
        "id": "p202602-0000-7000-8000-000000000001",
        "mes": 2
      },
      {
        "estado": "cerrado",
        "id": "p202603-0000-7000-8000-000000000001",
        "mes": 3
      },
      {
        "estado": "cerrado",
        "id": "p202604-0000-7000-8000-000000000001",
        "mes": 4
      },
      {
        "estado": "cerrado",
        "id": "p202605-0000-7000-8000-000000000001",
        "mes": 5
      },
      {
        "estado": "cerrado",
        "id": "p202606-0000-7000-8000-000000000001",
        "mes": 6
      },
      {
        "estado": "cerrado",
        "id": "p202607-0000-7000-8000-000000000001",
        "mes": 7
      },
      {
        "estado": "cerrado",
        "id": "p202608-0000-7000-8000-000000000001",
        "mes": 8
      },
      {
        "estado": "cerrado",
        "id": "p202609-0000-7000-8000-000000000001",
        "mes": 9
      },
      {
        "estado": "cerrado",
        "id": "p202610-0000-7000-8000-000000000001",
        "mes": 10
      },
      {
        "estado": "cerrado",
        "id": "p202611-0000-7000-8000-000000000001",
        "mes": 11
      },
      {
        "estado": "abierto",
        "id": "p202612-0000-7000-8000-000000000001",
        "mes": 12
      }
    ]
  },

  // Procedencia: GET /v1/inventario
  inventario: {
    "ajustes_pendientes": [],
    "almacenes": [
      {
        "codigo": "PRI",
        "nombre": "Principal"
      }
    ],
    "articulos": [
      {
        "codigo": "HARINA-500",
        "nombre": "Harina de trigo (saco 500 g)",
        "unidad": "kg",
        "almacen": "PRI",
        "cuenta_inventario": "12100000",
        "cuenta_gasto": "61100000",
        "centro": "COC",
        "existencia": 100,
        "costo_promedio": "120.00",
        "valor_inventario": "12000.00"
      }
    ],
    "total_articulos": 1,
    "valor_total": "12000.00"
  },

  // Procedencia: GET /v1/inventario/kardex/HARINA-500
  kardex: {
    "articulo": {
      "codigo": "HARINA-500",
      "nombre": "Harina de trigo (saco 500 g)",
      "unidad": "kg",
      "almacen": "PRI",
      "cuenta_inventario": "12100000",
      "cuenta_gasto": "61100000",
      "centro": "COC",
      "existencia": 100,
      "costo_promedio": "120.00",
      "valor_inventario": "12000.00"
    },
    "movimientos": [
      {
        "aprobado_por": "",
        "cantidad": 100,
        "comprobante_id": "",
        "costo_prom_despues": "120.00",
        "costo_unitario": "120.00",
        "detalle": "inventario inicial del ejercicio (apertura)",
        "existencia_despues": 100,
        "fecha": "2026-01-01",
        "id": "ik000001-0000-7000-8000-000000000001",
        "importe": "12000.00",
        "tipo": "entrada",
        "usuario": "ernesto"
      }
    ]
  },

  // Procedencia: GET /v1/activos
  activos: {
    "activos": [
      {
        "id": "af000001-0000-7000-8000-000000000001",
        "codigo": "EQ-001",
        "nombre": "Local del Malecón (edificación)",
        "tipo": "Edificaciones",
        "cuenta_activo": "21100000",
        "cuenta_dep_acumulada": "22100000",
        "cuenta_gasto": "61500000",
        "centro": "ADM",
        "valor_inicial": "600000.00",
        "depreciacion_mensual": "125.00",
        "dep_acumulada": "1375.00",
        "valor_en_libros": "598625.00",
        "vida_util_meses": 480,
        "alta_fecha": "2018-05-01",
        "estado": "vigente",
        "fecha_baja": ""
      },
      {
        "id": "af000001-0000-7000-8000-000000000002",
        "codigo": "EQ-002",
        "nombre": "Equipos de cocina",
        "tipo": "Equipos",
        "cuenta_activo": "21200000",
        "cuenta_dep_acumulada": "22200000",
        "cuenta_gasto": "61500000",
        "centro": "COC",
        "valor_inicial": "200000.00",
        "depreciacion_mensual": "333.33",
        "dep_acumulada": "3666.63",
        "valor_en_libros": "196333.37",
        "vida_util_meses": 60,
        "alta_fecha": "2022-02-01",
        "estado": "vigente",
        "fecha_baja": ""
      },
      {
        "id": "af000001-0000-7000-8000-000000000003",
        "codigo": "EQ-003",
        "nombre": "Mobiliario del salón",
        "tipo": "Mobiliario",
        "cuenta_activo": "21300000",
        "cuenta_dep_acumulada": "22300000",
        "cuenta_gasto": "61500000",
        "centro": "SAL",
        "valor_inicial": "60000.00",
        "depreciacion_mensual": "50.00",
        "dep_acumulada": "550.00",
        "valor_en_libros": "59450.00",
        "vida_util_meses": 120,
        "alta_fecha": "2021-08-01",
        "estado": "vigente",
        "fecha_baja": ""
      },
      {
        "id": "af000001-0000-7000-8000-000000000004",
        "codigo": "EQ-004",
        "nombre": "Equipo de cómputo (caja)",
        "tipo": "Equipos de cómputo",
        "cuenta_activo": "21400000",
        "cuenta_dep_acumulada": "22400000",
        "cuenta_gasto": "61500000",
        "centro": "ADM",
        "valor_inicial": "40000.00",
        "depreciacion_mensual": "83.33",
        "dep_acumulada": "916.63",
        "valor_en_libros": "39083.37",
        "vida_util_meses": 48,
        "alta_fecha": "2024-01-15",
        "estado": "vigente",
        "fecha_baja": ""
      }
    ],
    "dep_acumulada": "6508.26",
    "total": 4,
    "valor_en_libros": "893491.74"
  },

  // Procedencia: GET /v1/nomina/reporte?anio=2026&mes=11 (rol Administrador)
  nomina: {
    "id": "01a29eff-e58b-7b52-8349-1da0f87db6d6",
    "anio": 2026,
    "mes": 11,
    "estado": "contabilizada",
    "total_devengado": "9100.00",
    "total_retenciones": "1365.00",
    "total_neto": "7735.00",
    "por_concepto": [
      {
        "codigo": "DEV-SB",
        "nombre": "Salario básico",
        "tipo": "devengo",
        "importe": "9100.00"
      },
      {
        "codigo": "RET-ITP",
        "nombre": "Impuesto sobre ingresos personales (anticipo)",
        "tipo": "retencion",
        "importe": "910.00"
      },
      {
        "codigo": "RET-SS",
        "nombre": "Seguridad social del trabajador",
        "tipo": "retencion",
        "importe": "455.00"
      }
    ],
    "por_centro": [
      {
        "centro": "ADM",
        "devengado": "1800.00"
      },
      {
        "centro": "COC",
        "devengado": "4200.00"
      },
      {
        "centro": "SAL",
        "devengado": "3100.00"
      }
    ],
    "lineas": [],
    "detalle_individual": false,
    "comprobante_id": "01a29eff-e58c-7ebf-8dcb-773703238461"
  },

  // Procedencia: GET /v1/nomina/reporte?anio=2026&mes=11 (rol Nómina)
  nominaRRHH: {
    "id": "01a29eff-e58b-7b52-8349-1da0f87db6d6",
    "anio": 2026,
    "mes": 11,
    "estado": "contabilizada",
    "total_devengado": "9100.00",
    "total_retenciones": "1365.00",
    "total_neto": "7735.00",
    "por_concepto": [
      {
        "codigo": "DEV-SB",
        "nombre": "Salario básico",
        "tipo": "devengo",
        "importe": "9100.00"
      },
      {
        "codigo": "RET-ITP",
        "nombre": "Impuesto sobre ingresos personales (anticipo)",
        "tipo": "retencion",
        "importe": "910.00"
      },
      {
        "codigo": "RET-SS",
        "nombre": "Seguridad social del trabajador",
        "tipo": "retencion",
        "importe": "455.00"
      }
    ],
    "por_centro": [
      {
        "centro": "ADM",
        "devengado": "1800.00"
      },
      {
        "centro": "COC",
        "devengado": "4200.00"
      },
      {
        "centro": "SAL",
        "devengado": "3100.00"
      }
    ],
    "lineas": [
      {
        "trabajador": "nt010001-0000-7000-8000-000000000001",
        "codigo": "TRAB-001",
        "nombre": "Yoandra Pérez Reyes",
        "centro": "COC",
        "devengado": "4200.00",
        "retenciones": "630.00",
        "neto": "3570.00",
        "conceptos": "DEV-SB=4200.00;RET-ITP=420.00;RET-SS=210.00"
      },
      {
        "trabajador": "nt010001-0000-7000-8000-000000000002",
        "codigo": "TRAB-002",
        "nombre": "Luis Alberto Gómez",
        "centro": "SAL",
        "devengado": "3100.00",
        "retenciones": "465.00",
        "neto": "2635.00",
        "conceptos": "DEV-SB=3100.00;RET-ITP=310.00;RET-SS=155.00"
      },
      {
        "trabajador": "nt010001-0000-7000-8000-000000000003",
        "codigo": "TRAB-003",
        "nombre": "Marta Elena Díaz",
        "centro": "ADM",
        "devengado": "1800.00",
        "retenciones": "270.00",
        "neto": "1530.00",
        "conceptos": "DEV-SB=1800.00;RET-ITP=180.00;RET-SS=90.00"
      }
    ],
    "detalle_individual": true,
    "comprobante_id": "01a29eff-e58c-7ebf-8dcb-773703238461"
  },

  // Procedencia: GET /v1/nomina/trabajadores (rol Nómina · identidad descifrada)
  trabajadores: {
    "total": 3,
    "trabajadores": [
      {
        "id": "nt010001-0000-7000-8000-000000000001",
        "codigo": "TRAB-001",
        "nombre": "Yoandra Pérez Reyes",
        "ci": "91021545112",
        "cargo": "Cocinera principal",
        "centro": "COC",
        "salario_basico": "4200.00",
        "estado": "activo"
      },
      {
        "id": "nt010001-0000-7000-8000-000000000002",
        "codigo": "TRAB-002",
        "nombre": "Luis Alberto Gómez",
        "ci": "88031277654",
        "cargo": "Camarero",
        "centro": "SAL",
        "salario_basico": "3100.00",
        "estado": "activo"
      },
      {
        "id": "nt010001-0000-7000-8000-000000000003",
        "codigo": "TRAB-003",
        "nombre": "Marta Elena Díaz",
        "ci": "85060798321",
        "cargo": "Administrativa",
        "centro": "ADM",
        "salario_basico": "1800.00",
        "estado": "activo"
      }
    ]
  },

  // Procedencia: GET /v1/nomina/conceptos?fecha=2026-12-23
  conceptos: {
    "conceptos": [
      {
        "codigo": "DEV-SB",
        "cuenta_gasto": "61200000",
        "cuenta_pasivo": "",
        "firma": "bf38b03a9e17f0f3…",
        "nombre": "Salario básico",
        "tasa_vigente": "100.00%",
        "tipo": "devengo"
      },
      {
        "codigo": "RET-ITP",
        "cuenta_gasto": "",
        "cuenta_pasivo": "41300000",
        "firma": "0cb5d0ec9fb113f4…",
        "nombre": "Impuesto sobre ingresos personales (anticipo)",
        "tasa_vigente": "10.00%",
        "tipo": "retencion"
      },
      {
        "codigo": "RET-SS",
        "cuenta_gasto": "",
        "cuenta_pasivo": "41400000",
        "firma": "5c06e1bdb48dc6f4…",
        "nombre": "Seguridad social del trabajador",
        "tasa_vigente": "5.00%",
        "tipo": "retencion"
      }
    ],
    "total": 3
  },

  // Procedencia: GET /v1/centros
  centros: {
    "centros": [
      {
        "codigo": "ADM",
        "nombre": "Administración"
      },
      {
        "codigo": "COC",
        "nombre": "Cocina"
      },
      {
        "codigo": "SAL",
        "nombre": "Salón"
      }
    ]
  },


};

// Congelación deliberada: el objeto es de solo lectura para el demo
// (evita mutaciones accidentales desde la consola del navegador).
Object.freeze(DATOS);
Object.freeze(DATOS.panel);
Object.freeze(DATOS.nomina);
Object.freeze(DATOS.nominaRRHH);
