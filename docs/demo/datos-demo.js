// ═══════════════════════════════════════════════════════════════════════════
// Balanza · Datos del demo estático (docs/demo/datos-demo.js) — v0.2.2.
//
// Instantánea REAL de la API del Core v0.2.2, capturada con el binario de
// producción sobre el escenario «Cafetería El Faro» (semilla idempotente,
// ejercicio 2026). No hay cifras inventadas: cada bloque proviene del
// endpoint indicado. Los comprobantes se recortan a los 14 más recientes
// (sin movimientos anidados; el detalle viaja aparte) y la bitácora a sus
// 10 últimas entradas. El demo no llama a la red: todo está aquí.
//
// Captura: scripts/capturar_snapshot_v022.sh · scripts/instanciar_demo_rrhh.sh
// Ensamblado: scripts/ensamblar_datos_demo.py
// ═══════════════════════════════════════════════════════════════════════════
"use strict";

const DATOS = {
  "version": "0.2.2",
  "panel": {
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
  "cierre": {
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
  "comprobantes": [
    {
      "id": "01a29f18-25ac-73be-9012-672cdaab522c",
      "etiqueta": "AP-2026-0001",
      "tipo": "apertura",
      "numero_secuencial": 1,
      "fecha": "2026-01-01",
      "estado": "registrado",
      "descripcion": "Apertura del ejercicio 2026 (saldos de arrastre)",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "35046c223cc5c17ca690486b096809356e0277ce497b735314764b5a00760132",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11100000",
          "nombre_cuenta": "Caja en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "5000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "5000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "11500000",
          "nombre_cuenta": "Banco BPA · cuenta en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "220000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "220000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 3,
          "cuenta": "12100000",
          "nombre_cuenta": "Mercancías para la venta",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "12000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "12000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 4,
          "cuenta": "12200000",
          "nombre_cuenta": "Materias primas y materiales",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "8000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "8000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 5,
          "cuenta": "21100000",
          "nombre_cuenta": "Edificaciones y obras",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "60000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "60000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 6,
          "cuenta": "21200000",
          "nombre_cuenta": "Equipos de cocina",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "20000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "20000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 7,
          "cuenta": "21300000",
          "nombre_cuenta": "Mobiliario y otros equipos",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "6000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "6000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 8,
          "cuenta": "21400000",
          "nombre_cuenta": "Equipos de cómputo",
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
          "linea": 9,
          "cuenta": "22100000",
          "nombre_cuenta": "Dep. acumulada de edificaciones",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "4500.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "4500.00"
        },
        {
          "linea": 10,
          "cuenta": "22200000",
          "nombre_cuenta": "Dep. acumulada de equipos",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "3000.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "3000.00"
        },
        {
          "linea": 11,
          "cuenta": "22300000",
          "nombre_cuenta": "Dep. acumulada de mobiliario",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "1000.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "1000.00"
        },
        {
          "linea": 12,
          "cuenta": "22400000",
          "nombre_cuenta": "Dep. acumulada de cómputo",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "1500.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "1500.00"
        },
        {
          "linea": 13,
          "cuenta": "31100000",
          "nombre_cuenta": "Capital social",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "325000.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "325000.00"
        }
      ],
      "total_debe_cup": 335000.0,
      "total_haber_cup": "335000.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 13
    },
    {
      "id": "01a29f18-25ad-787f-abc8-e7602b46add4",
      "etiqueta": "CB-2026-0001",
      "tipo": "operaciones",
      "numero_secuencial": 1,
      "fecha": "2026-01-02",
      "estado": "registrado",
      "descripcion": "Factura C01-2026-0000 · P-0071 · Insumos de diciembre 2025 (saldo de arranque)",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "048c7636d742a2138135b7022b90fcf17a57e427725e21ff59dd6f0776baa693",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "12200000",
          "nombre_cuenta": "Materias primas y materiales",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "25000.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "25000.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "41100000",
          "nombre_cuenta": "Proveedores nacionales",
          "tercero": "P-0071",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "25000.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "25000.00"
        }
      ],
      "total_debe_cup": 25000.0,
      "total_haber_cup": "25000.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25ad-7fc6-a2fc-54004b892caf",
      "etiqueta": "CB-2026-0002",
      "tipo": "operaciones",
      "numero_secuencial": 2,
      "fecha": "2026-01-04",
      "estado": "registrado",
      "descripcion": "Ventas de servicios gastronómicos (contado) · día 4",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "7ec95199201e5057fca913963740453d03c705c9faa40c1ccd9ec96fd3239f1d",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11100000",
          "nombre_cuenta": "Caja en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "4850.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "4850.00",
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
          "credito": "4850.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "4850.00"
        }
      ],
      "total_debe_cup": 4850.0,
      "total_haber_cup": "4850.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25ae-7d01-8c63-617314ba1844",
      "etiqueta": "CB-2026-0003",
      "tipo": "operaciones",
      "numero_secuencial": 3,
      "fecha": "2026-01-10",
      "estado": "registrado",
      "descripcion": "Ventas de servicios gastronómicos (contado) · día 10",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "d7073e883c0c7abcf49668043478d0e269f96b6ae238ffc436f406cac6a2965c",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11100000",
          "nombre_cuenta": "Caja en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "5320.50",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "5320.50",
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
          "credito": "5320.50",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "5320.50"
        }
      ],
      "total_debe_cup": 5320.5,
      "total_haber_cup": "5320.50",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25b2-7a8e-90d2-cb721727a005",
      "etiqueta": "CB-2026-0011",
      "tipo": "operaciones",
      "numero_secuencial": 11,
      "fecha": "2026-01-12",
      "estado": "registrado",
      "descripcion": "Factura C01-2026-0000 · P-0071 · Insumos de la semana",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "495eba0cb913f3d91c566a7161c78410f875bc09c7a50a8e5a5657dc2da80f43",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "12100000",
          "nombre_cuenta": "Mercancías para la venta",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "2600.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "2600.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "41100000",
          "nombre_cuenta": "Proveedores nacionales",
          "tercero": "P-0071",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "2600.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "2600.00"
        }
      ],
      "total_debe_cup": 2600.0,
      "total_haber_cup": "2600.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25b2-7d6b-908b-4ae81332779a",
      "etiqueta": "CB-2026-0012",
      "tipo": "operaciones",
      "numero_secuencial": 12,
      "fecha": "2026-01-13",
      "estado": "registrado",
      "descripcion": "Pago de C01-2026-0002 · P-0071",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "c488e5ac2a2a2a8306ef12044dd8e797939f21fcc90fdf4ae1ebf19580028e35",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "41100000",
          "nombre_cuenta": "Proveedores nacionales",
          "tercero": "P-0071",
          "centro": "",
          "moneda": "CUP",
          "debito": "2600.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "2600.00",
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
          "credito": "2600.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "2600.00"
        }
      ],
      "total_debe_cup": 2600.0,
      "total_haber_cup": "2600.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25b1-70c1-803a-d37fc1856084",
      "etiqueta": "CB-2026-0010",
      "tipo": "operaciones",
      "numero_secuencial": 10,
      "fecha": "2026-01-15",
      "estado": "registrado",
      "descripcion": "Electricidad y gas licuado",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "5b469ead72c157a015dc3ef7aa3cff8f2c96ba2196b9aa727e3bc612d8990c61",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "61300000",
          "nombre_cuenta": "Gastos de combustible",
          "tercero": "",
          "centro": "COC",
          "moneda": "CUP",
          "debito": "1400.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "1400.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "61400000",
          "nombre_cuenta": "Gastos de electricidad y agua",
          "tercero": "",
          "centro": "ADM",
          "moneda": "CUP",
          "debito": "1850.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "1850.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 3,
          "cuenta": "11500000",
          "nombre_cuenta": "Banco BPA · cuenta en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "3250.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "3250.00"
        }
      ],
      "total_debe_cup": 3250.0,
      "total_haber_cup": "3250.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 3
    },
    {
      "id": "01a29f18-25ae-7122-9058-c449f26cae95",
      "etiqueta": "CB-2026-0004",
      "tipo": "operaciones",
      "numero_secuencial": 4,
      "fecha": "2026-01-16",
      "estado": "registrado",
      "descripcion": "Ventas de servicios gastronómicos (contado) · día 16",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "5c766d86c1597d8a598a4ffc0e115ca25d0873cb220fed554278d20fc964dbd6",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11100000",
          "nombre_cuenta": "Caja en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "6100.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "6100.00",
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
          "credito": "6100.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "6100.00"
        }
      ],
      "total_debe_cup": 6100.0,
      "total_haber_cup": "6100.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25af-7d60-a611-eb626cd2305d",
      "etiqueta": "CB-2026-0006",
      "tipo": "operaciones",
      "numero_secuencial": 6,
      "fecha": "2026-01-20",
      "estado": "registrado",
      "descripcion": "Factura A01-2026-0000 · C-0142 · Almuerzos del convenio · mes 1",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "92c9b3cb8a53c9b079573519af24796e6e8d2c72619361a92422e5d98b4439dd",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11301000",
          "nombre_cuenta": "Clientes nacionales",
          "tercero": "C-0142",
          "centro": "",
          "moneda": "CUP",
          "debito": "3200.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "3200.00",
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
          "credito": "3200.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "3200.00"
        }
      ],
      "total_debe_cup": 3200.0,
      "total_haber_cup": "3200.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25ae-70b6-bb0f-d128ea597b28",
      "etiqueta": "CB-2026-0005",
      "tipo": "operaciones",
      "numero_secuencial": 5,
      "fecha": "2026-01-22",
      "estado": "registrado",
      "descripcion": "Ventas de servicios gastronómicos (contado) · día 22",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "47b542247b0333fa875470e9e5513cd2423f657e834eca4cedf61bf63384ad3a",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11100000",
          "nombre_cuenta": "Caja en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "5740.25",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "5740.25",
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
          "credito": "5740.25",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "5740.25"
        }
      ],
      "total_debe_cup": 5740.25,
      "total_haber_cup": "5740.25",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25af-7353-adf1-108be0b07bee",
      "etiqueta": "CB-2026-0007",
      "tipo": "operaciones",
      "numero_secuencial": 7,
      "fecha": "2026-01-26",
      "estado": "registrado",
      "descripcion": "Cobro de A01-2026-0001 · C-0142",
      "moneda": "CUP",
      "usuario": "dania",
      "contraparte_de": "",
      "sello": "7eb960919e1c065a595d96f191edf6f00f6f897f01846a96feb6608971e1641d",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "11500000",
          "nombre_cuenta": "Banco BPA · cuenta en CUP",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "3200.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "3200.00",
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
          "credito": "3200.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "3200.00"
        }
      ],
      "total_debe_cup": 3200.0,
      "total_haber_cup": "3200.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 2
    },
    {
      "id": "01a29f18-25b0-7b50-9cd2-d3bc0d64be53",
      "etiqueta": "CB-2026-0008",
      "tipo": "operaciones",
      "numero_secuencial": 8,
      "fecha": "2026-01-28",
      "estado": "registrado",
      "descripcion": "Consumo de mercancías y materias primas del mes",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "cffcea98d0ea9dd0a80f512975fc14b41ab259477190ccbd087e77c5c66b954f",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "61100000",
          "nombre_cuenta": "Costo de mercancías y materias primas",
          "tercero": "",
          "centro": "COC",
          "moneda": "CUP",
          "debito": "5200.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "5200.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "12100000",
          "nombre_cuenta": "Mercancías para la venta",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "3100.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "3100.00"
        },
        {
          "linea": 3,
          "cuenta": "12200000",
          "nombre_cuenta": "Materias primas y materiales",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "2100.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "2100.00"
        }
      ],
      "total_debe_cup": 5200.0,
      "total_haber_cup": "5200.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 3
    },
    {
      "id": "01a29f18-25b1-7fee-b5ad-80bbd8262d0a",
      "etiqueta": "CB-2026-0009",
      "tipo": "operaciones",
      "numero_secuencial": 9,
      "fecha": "2026-01-28",
      "estado": "registrado",
      "descripcion": "Nómina de Enero 2026 · 3 trabajadores · devengado 9100.00 · neto 7735.00",
      "moneda": "CUP",
      "usuario": "rrhh",
      "contraparte_de": "",
      "sello": "725ab60a09534f4e00ae7379966d7de190947850501a93ad3e8e9397b3b3eb1a",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "61200000",
          "nombre_cuenta": "Gastos de salario",
          "tercero": "",
          "centro": "ADM",
          "moneda": "CUP",
          "debito": "1800.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "1800.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "61200000",
          "nombre_cuenta": "Gastos de salario",
          "tercero": "",
          "centro": "COC",
          "moneda": "CUP",
          "debito": "4200.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "4200.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 3,
          "cuenta": "61200000",
          "nombre_cuenta": "Gastos de salario",
          "tercero": "",
          "centro": "SAL",
          "moneda": "CUP",
          "debito": "3100.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "3100.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 4,
          "cuenta": "41300000",
          "nombre_cuenta": "Obligaciones con la ONAT",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "910.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "910.00"
        },
        {
          "linea": 5,
          "cuenta": "41400000",
          "nombre_cuenta": "Obligaciones con el presupuesto",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "455.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "455.00"
        },
        {
          "linea": 6,
          "cuenta": "41500000",
          "nombre_cuenta": "Nóminas por pagar",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "7735.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "7735.00"
        }
      ],
      "total_debe_cup": 9100.0,
      "total_haber_cup": "9100.00",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 6
    },
    {
      "id": "01a29f18-25b3-7e9b-85b9-3b2a3b7cdc30",
      "etiqueta": "CI-2026-0001",
      "tipo": "cierre",
      "numero_secuencial": 1,
      "fecha": "2026-01-31",
      "estado": "registrado",
      "descripcion": "Depreciación mensual · mes 1 · 2026",
      "moneda": "CUP",
      "usuario": "ernesto",
      "contraparte_de": "",
      "sello": "bffe3d9fa5d1967208c579afcfbc9a2deb11461ca233a27e57666377578663e7",
      "creado_en": "2026-12-22T18:51:29Z",
      "movimientos": [
        {
          "linea": 1,
          "cuenta": "61500000",
          "nombre_cuenta": "Gastos por depreciación",
          "tercero": "",
          "centro": "ADM",
          "moneda": "CUP",
          "debito": "125.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "125.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 2,
          "cuenta": "22100000",
          "nombre_cuenta": "Dep. acumulada de edificaciones",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "125.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "125.00"
        },
        {
          "linea": 3,
          "cuenta": "61500000",
          "nombre_cuenta": "Gastos por depreciación",
          "tercero": "",
          "centro": "COC",
          "moneda": "CUP",
          "debito": "333.33",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "333.33",
          "credito_cup": "0.00"
        },
        {
          "linea": 4,
          "cuenta": "22200000",
          "nombre_cuenta": "Dep. acumulada de equipos",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "333.33",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "333.33"
        },
        {
          "linea": 5,
          "cuenta": "61500000",
          "nombre_cuenta": "Gastos por depreciación",
          "tercero": "",
          "centro": "SAL",
          "moneda": "CUP",
          "debito": "50.00",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "50.00",
          "credito_cup": "0.00"
        },
        {
          "linea": 6,
          "cuenta": "22300000",
          "nombre_cuenta": "Dep. acumulada de mobiliario",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "50.00",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "50.00"
        },
        {
          "linea": 7,
          "cuenta": "61500000",
          "nombre_cuenta": "Gastos por depreciación",
          "tercero": "",
          "centro": "ADM",
          "moneda": "CUP",
          "debito": "83.33",
          "credito": "0.00",
          "tasa": "1.00",
          "debito_cup": "83.33",
          "credito_cup": "0.00"
        },
        {
          "linea": 8,
          "cuenta": "22400000",
          "nombre_cuenta": "Dep. acumulada de cómputo",
          "tercero": "",
          "centro": "",
          "moneda": "CUP",
          "debito": "0.00",
          "credito": "83.33",
          "tasa": "1.00",
          "debito_cup": "0.00",
          "credito_cup": "83.33"
        }
      ],
      "total_debe_cup": 591.66,
      "total_haber_cup": "591.66",
      "ejercicio_id": "e2026000-0000-7000-8000-000000000001",
      "periodo_id": "p202601-0000-7000-8000-000000000001",
      "lineas": 8
    }
  ],
  "facturas": {
    "facturas": [
      {
        "id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
        "etiqueta": "A01-2026-0020",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-12-15",
        "vence": "2027-01-14",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "parcial",
        "total": 912000,
        "total_cup": 912000,
        "cobrado": 400000,
        "cobrado_cup": 400000,
        "saldo": 512000,
        "dias": 7,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fe-765f-b0cc-00b0330433a9",
        "descripcion": "Catering de la clausura anual"
      },
      {
        "id": "01a29f18-25fe-791a-bf77-4589dfd3628e",
        "etiqueta": "A01-2026-0019",
        "tipo": "venta",
        "tercero": "C-0157",
        "nombre_tercero": "Oficina de Información Turística",
        "fecha": "2026-12-12",
        "vence": "2027-01-11",
        "moneda": "USD",
        "condicion": "credito",
        "estado": "emitida",
        "total": 26000,
        "total_cup": 24440000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 26000,
        "dias": 10,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fe-7420-b679-b18c65e0f766",
        "descripcion": "Tour gastronómico del fin de semana"
      },
      {
        "id": "01a29f18-25fc-7a55-b344-ffa5ae756595",
        "etiqueta": "A01-2026-0018",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-12-10",
        "vence": "2027-01-09",
        "moneda": "MLC",
        "condicion": "credito",
        "estado": "pagada",
        "total": 8000,
        "total_cup": 7520000,
        "cobrado": 8000,
        "cobrado_cup": 7520000,
        "saldo": 0,
        "dias": 12,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fc-7cc4-adb5-88bd1c30312c",
        "descripcion": "Almuerzos Convenio Malecón SRL · cobro en MLC"
      },
      {
        "id": "01a29f18-2602-757f-b7f6-810ad48c3578",
        "etiqueta": "C01-2026-0014",
        "tipo": "compra",
        "tercero": "P-0031",
        "nombre_tercero": "Importadora del Golfo SA",
        "fecha": "2026-12-09",
        "vence": "2027-01-08",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "emitida",
        "total": 85000,
        "total_cup": 85000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 85000,
        "dias": 13,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-2602-7548-8d8a-c3d21fdc1582",
        "descripcion": "Compra de utensilios a Importadora del Golfo (corregida)"
      },
      {
        "id": "01a29f18-25fb-7ba4-b3b5-dbf588cfb8fd",
        "etiqueta": "C01-2026-0013",
        "tipo": "compra",
        "tercero": "P-0031",
        "nombre_tercero": "Importadora del Golfo SA",
        "fecha": "2026-12-08",
        "vence": "2027-01-07",
        "moneda": "USD",
        "condicion": "credito",
        "estado": "emitida",
        "total": 10000,
        "total_cup": 9400000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 10000,
        "dias": 14,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fb-74c2-b39a-a33d91dce3f9",
        "descripcion": "Café importado para la temporada"
      },
      {
        "id": "01a29f18-25fb-7347-8927-a97f80421407",
        "etiqueta": "A01-2026-0017",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-12-05",
        "vence": "2027-01-04",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "emitida",
        "total": 365000,
        "total_cup": 365000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 365000,
        "dias": 17,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fb-7825-880b-5c1f61be1a4c",
        "descripcion": "Almuerzos de la semana del convenio"
      },
      {
        "id": "01a29f18-25fa-74fe-880a-9404c3657b71",
        "etiqueta": "A01-2026-0016",
        "tipo": "venta",
        "tercero": "C-0157",
        "nombre_tercero": "Oficina de Información Turística",
        "fecha": "2026-12-03",
        "vence": "2026-12-03",
        "moneda": "USD",
        "condicion": "contado",
        "estado": "emitida",
        "total": 12000,
        "total_cup": 11280000,
        "cobrado": 12000,
        "cobrado_cup": 11280000,
        "saldo": 0,
        "dias": 19,
        "banda": "0-30",
        "vencida": false,
        "comprobante_id": "01a29f18-25fa-7914-be4c-859df7632b21",
        "descripcion": "Catering a turistas · pago en efectivo USD"
      },
      {
        "id": "01a29f18-25f5-7a00-a15c-6757e2068b6b",
        "etiqueta": "A01-2026-0015",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-11-20",
        "vence": "2026-12-20",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 32,
        "banda": "31-60",
        "vencida": false,
        "comprobante_id": "01a29f18-25f5-7fe5-a720-9a2ee5d0687c",
        "descripcion": "Almuerzos del convenio · mes 11"
      },
      {
        "id": "01a29f18-25f8-7872-9ac5-0b22a2eb5222",
        "etiqueta": "C01-2026-0012",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-11-12",
        "vence": "2026-12-12",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 40,
        "banda": "31-60",
        "vencida": false,
        "comprobante_id": "01a29f18-25f8-7f2f-ab03-4ebf1e780503",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25f2-7f18-8e7d-4492194c49b5",
        "etiqueta": "A01-2026-0014",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-11-10",
        "vence": "2026-12-10",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "anulada",
        "total": 150000,
        "total_cup": 150000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 0,
        "dias": 42,
        "banda": "31-60",
        "vencida": false,
        "comprobante_id": "01a29f18-25f2-7d69-be77-e2f00a31907f",
        "descripcion": "Encargo cancelado por el cliente"
      },
      {
        "id": "01a29f18-25f1-75b8-b345-30d41c3da693",
        "etiqueta": "A01-2026-0013",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-11-03",
        "vence": "2026-12-03",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "parcial",
        "total": 500000,
        "total_cup": 500000,
        "cobrado": 300000,
        "cobrado_cup": 300000,
        "saldo": 200000,
        "dias": 49,
        "banda": "31-60",
        "vencida": true,
        "comprobante_id": "01a29f18-25f1-7445-8a8e-7563380f6fd4",
        "descripcion": "Catering del evento del Malecón"
      },
      {
        "id": "01a29f18-25eb-76c0-bd83-0ab81b1de5cb",
        "etiqueta": "A01-2026-0012",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-10-20",
        "vence": "2026-11-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 63,
        "banda": "61-90",
        "vencida": false,
        "comprobante_id": "01a29f18-25eb-752a-b1c4-7f7b1f072d10",
        "descripcion": "Almuerzos del convenio · mes 10"
      },
      {
        "id": "01a29f18-25e9-70df-9530-82f88beacd8f",
        "etiqueta": "A01-2026-0011",
        "tipo": "venta",
        "tercero": "C-0157",
        "nombre_tercero": "Oficina de Información Turística",
        "fecha": "2026-10-15",
        "vence": "2026-11-14",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "emitida",
        "total": 420000,
        "total_cup": 420000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 420000,
        "dias": 68,
        "banda": "61-90",
        "vencida": true,
        "comprobante_id": "01a29f18-25e9-7c05-bf11-0ce59268bab0",
        "descripcion": "Almuerzos de la brigada de mantenimiento"
      },
      {
        "id": "01a29f18-25ee-76f9-9752-02b8f2b297d7",
        "etiqueta": "C01-2026-0011",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-10-12",
        "vence": "2026-11-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 71,
        "banda": "61-90",
        "vencida": false,
        "comprobante_id": "01a29f18-25ef-7cd4-85fe-948abd34084b",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25e4-7ed5-8202-e8211f365b1c",
        "etiqueta": "A01-2026-0010",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-09-20",
        "vence": "2026-10-20",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 93,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25e4-7538-93bb-5d692b5ddc1b",
        "descripcion": "Almuerzos del convenio · mes 9"
      },
      {
        "id": "01a29f18-25e2-701d-8322-3813dd5ccc0d",
        "etiqueta": "A01-2026-0009",
        "tipo": "venta",
        "tercero": "C-0157",
        "nombre_tercero": "Oficina de Información Turística",
        "fecha": "2026-09-18",
        "vence": "2026-10-18",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "emitida",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 0,
        "cobrado_cup": 0,
        "saldo": 260000,
        "dias": 95,
        "banda": "+90",
        "vencida": true,
        "comprobante_id": "01a29f18-25e2-7320-a0cc-4e88216a77ad",
        "descripcion": "Desayunos a la Oficina de Información Turística"
      },
      {
        "id": "01a29f18-25e7-7aaf-bc0f-e4199364a895",
        "etiqueta": "C01-2026-0010",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-09-12",
        "vence": "2026-10-12",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 101,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25e7-7c2f-8634-d4cf5aae830f",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25dd-725f-a2b2-bfe9d33d2990",
        "etiqueta": "A01-2026-0008",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-08-20",
        "vence": "2026-09-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 124,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25dd-7a10-87f7-606545b8317b",
        "descripcion": "Almuerzos del convenio · mes 8"
      },
      {
        "id": "01a29f18-25e0-7aeb-aa9f-bcac084a510c",
        "etiqueta": "C01-2026-0009",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-08-12",
        "vence": "2026-09-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 132,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25e0-752f-ac36-6f055868de2d",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25d6-7a17-8f0b-63ab4ef1336f",
        "etiqueta": "A01-2026-0007",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-07-20",
        "vence": "2026-08-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 155,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25d6-7b83-9877-fec7b223bd36",
        "descripcion": "Almuerzos del convenio · mes 7"
      },
      {
        "id": "01a29f18-25d9-7876-b4f4-7fe25ce6d4de",
        "etiqueta": "C01-2026-0008",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-07-12",
        "vence": "2026-08-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 163,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25d9-7181-b706-f0f87ac24e6a",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25d0-7d64-b0a8-1cc74d806566",
        "etiqueta": "A01-2026-0006",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-06-20",
        "vence": "2026-07-20",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 185,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25d0-72e9-9e91-1588185d7186",
        "descripcion": "Almuerzos del convenio · mes 6"
      },
      {
        "id": "01a29f18-25d3-7020-bb32-78a1870d0f2f",
        "etiqueta": "C01-2026-0007",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-06-12",
        "vence": "2026-07-12",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 193,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25d3-7fde-b63a-3349e11c28f8",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25c9-7466-8b15-e48d0ab4f86a",
        "etiqueta": "A01-2026-0005",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-05-20",
        "vence": "2026-06-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 216,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25c9-7309-99c9-54ffcb022698",
        "descripcion": "Almuerzos del convenio · mes 5"
      },
      {
        "id": "01a29f18-25cc-7005-b93b-63af03021b8a",
        "etiqueta": "C01-2026-0006",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-05-12",
        "vence": "2026-06-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 224,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25cc-7ea5-8fe8-865fbbf34542",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25c2-7209-887d-375c0e9decd1",
        "etiqueta": "A01-2026-0004",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-04-20",
        "vence": "2026-05-20",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 246,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25c2-701e-aa3d-281d73ccb76e",
        "descripcion": "Almuerzos del convenio · mes 4"
      },
      {
        "id": "01a29f18-25c5-75c3-bd3f-b8c4b533edea",
        "etiqueta": "C01-2026-0005",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-04-12",
        "vence": "2026-05-12",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 254,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25c5-75ab-8f22-22c8bf43c387",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25bb-7667-9d06-5d620ac41509",
        "etiqueta": "A01-2026-0003",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-03-20",
        "vence": "2026-04-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 277,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25bc-7ccb-b666-b0c18c5e7b5d",
        "descripcion": "Almuerzos del convenio · mes 3"
      },
      {
        "id": "01a29f18-25be-7208-b4a7-32b38e6df805",
        "etiqueta": "C01-2026-0004",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-03-12",
        "vence": "2026-04-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 285,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25bf-717e-b6d7-8b527ff3baa4",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25b5-7141-aefa-e8deef5972d6",
        "etiqueta": "A01-2026-0002",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-02-20",
        "vence": "2026-03-22",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 305,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25b5-74f8-90c0-c23402e17740",
        "descripcion": "Almuerzos del convenio · mes 2"
      },
      {
        "id": "01a29f18-25b8-7466-b24c-b0ff3126916f",
        "etiqueta": "C01-2026-0003",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-02-12",
        "vence": "2026-03-14",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 313,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25b8-7d3d-9f65-4f4abe150ac4",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25af-7474-be55-ce5dc32b8a51",
        "etiqueta": "A01-2026-0001",
        "tipo": "venta",
        "tercero": "C-0142",
        "nombre_tercero": "Convenio Malecón SRL",
        "fecha": "2026-01-20",
        "vence": "2026-02-19",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 320000,
        "total_cup": 320000,
        "cobrado": 320000,
        "cobrado_cup": 320000,
        "saldo": 0,
        "dias": 336,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25af-7d60-a611-eb626cd2305d",
        "descripcion": "Almuerzos del convenio · mes 1"
      },
      {
        "id": "01a29f18-25b2-745b-b706-094817c85d17",
        "etiqueta": "C01-2026-0002",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-01-12",
        "vence": "2026-02-11",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "pagada",
        "total": 260000,
        "total_cup": 260000,
        "cobrado": 260000,
        "cobrado_cup": 260000,
        "saldo": 0,
        "dias": 344,
        "banda": "+90",
        "vencida": false,
        "comprobante_id": "01a29f18-25b2-7a8e-90d2-cb721727a005",
        "descripcion": "Insumos de la semana"
      },
      {
        "id": "01a29f18-25ad-7794-a43a-ccc0d35cf6c7",
        "etiqueta": "C01-2026-0001",
        "tipo": "compra",
        "tercero": "P-0071",
        "nombre_tercero": "La Cuevita SRL (insumos)",
        "fecha": "2026-01-02",
        "vence": "2026-02-01",
        "moneda": "CUP",
        "condicion": "credito",
        "estado": "parcial",
        "total": 2500000,
        "total_cup": 2500000,
        "cobrado": 1500000,
        "cobrado_cup": 1500000,
        "saldo": 1000000,
        "dias": 354,
        "banda": "+90",
        "vencida": true,
        "comprobante_id": "01a29f18-25ad-787f-abc8-e7602b46add4",
        "descripcion": "Insumos de diciembre 2025 (saldo de arranque)"
      }
    ]
  },
  "facturaDetalles": {
    "01a29f18-25ad-7794-a43a-ccc0d35cf6c7": {
      "comprobante_etiqueta": "CB-2026-0001",
      "cobros": [
        {
          "id": "01a29f18-2601-74ea-8587-dbac2261e7b1",
          "factura_id": "01a29f18-25ad-7794-a43a-ccc0d35cf6c7",
          "etiqueta": "C01-2026-0001",
          "tipo_factura": "compra",
          "tercero": "P-0071",
          "nombre_tercero": "La Cuevita SRL (insumos)",
          "fecha": "2026-12-11",
          "importe": 1500000,
          "moneda": "CUP",
          "medio": "banco_cup",
          "importe_cup": 1500000,
          "comprobante_id": "01a29f18-2601-72cd-91d9-33f99a1f7fee",
          "usuario": "dania"
        }
      ],
      "lineas": [
        {
          "id": "01a29f18-25ad-787a-82be-d0e69ed9154b",
          "factura_id": "01a29f18-25ad-7794-a43a-ccc0d35cf6c7",
          "linea": 1,
          "producto": "ARR-01",
          "descripcion": "Insumos de diciembre 2025 (arranque)",
          "cantidad": 10,
          "precio": 250000,
          "importe": 2500000
        }
      ]
    },
    "01a29f18-25e2-701d-8322-3813dd5ccc0d": {
      "comprobante_etiqueta": "CB-2026-0097",
      "cobros": [],
      "lineas": [
        {
          "id": "01a29f18-25e2-7352-8fed-d4797d09d7f2",
          "factura_id": "01a29f18-25e2-701d-8322-3813dd5ccc0d",
          "linea": 1,
          "producto": "MEN-01",
          "descripcion": "Menú del día",
          "cantidad": 1,
          "precio": 160000,
          "importe": 160000
        },
        {
          "id": "01a29f18-25e2-7a43-af42-9fd0d7524890",
          "factura_id": "01a29f18-25e2-701d-8322-3813dd5ccc0d",
          "linea": 2,
          "producto": "ALM-01",
          "descripcion": "Almuerzo ejecutivo",
          "cantidad": 1,
          "precio": 85000,
          "importe": 85000
        },
        {
          "id": "01a29f18-25e2-73b9-b085-a43560646eeb",
          "factura_id": "01a29f18-25e2-701d-8322-3813dd5ccc0d",
          "linea": 3,
          "producto": "AGU-01",
          "descripcion": "Agua embotellada",
          "cantidad": 1,
          "precio": 15000,
          "importe": 15000
        }
      ]
    },
    "01a29f18-25f1-75b8-b345-30d41c3da693": {
      "comprobante_etiqueta": "CB-2026-0123",
      "cobros": [
        {
          "id": "01a29f18-25f2-79e7-a5dd-7f755d216618",
          "factura_id": "01a29f18-25f1-75b8-b345-30d41c3da693",
          "etiqueta": "A01-2026-0013",
          "tipo_factura": "venta",
          "tercero": "C-0142",
          "nombre_tercero": "Convenio Malecón SRL",
          "fecha": "2026-11-20",
          "importe": 300000,
          "moneda": "CUP",
          "medio": "banco_cup",
          "importe_cup": 300000,
          "comprobante_id": "01a29f18-25f2-71fb-bb78-0f1697b7056d",
          "usuario": "dania"
        }
      ],
      "lineas": [
        {
          "id": "01a29f18-25f1-71eb-814f-474335cb6d0b",
          "factura_id": "01a29f18-25f1-75b8-b345-30d41c3da693",
          "linea": 1,
          "producto": "MEN-01",
          "descripcion": "Menú del día",
          "cantidad": 2,
          "precio": 160000,
          "importe": 320000
        },
        {
          "id": "01a29f18-25f1-7e2a-a306-0e73cc738a85",
          "factura_id": "01a29f18-25f1-75b8-b345-30d41c3da693",
          "linea": 2,
          "producto": "DES-01",
          "descripcion": "Desayuno continental",
          "cantidad": 2,
          "precio": 45000,
          "importe": 90000
        },
        {
          "id": "01a29f18-25f1-7dcf-8ed5-e5cb34eef461",
          "factura_id": "01a29f18-25f1-75b8-b345-30d41c3da693",
          "linea": 3,
          "producto": "CAF-01",
          "descripcion": "Café espresso",
          "cantidad": 5,
          "precio": 12000,
          "importe": 60000
        },
        {
          "id": "01a29f18-25f1-78b9-8ebd-a6346cbb591f",
          "factura_id": "01a29f18-25f1-75b8-b345-30d41c3da693",
          "linea": 4,
          "producto": "AGU-01",
          "descripcion": "Agua embotellada",
          "cantidad": 2,
          "precio": 15000,
          "importe": 30000
        }
      ]
    },
    "01a29f18-25fc-7a55-b344-ffa5ae756595": {
      "comprobante_etiqueta": "CB-2026-0141",
      "cobros": [
        {
          "id": "01a29f18-25fd-7df5-bda4-163bab1a446b",
          "factura_id": "01a29f18-25fc-7a55-b344-ffa5ae756595",
          "etiqueta": "A01-2026-0018",
          "tipo_factura": "venta",
          "tercero": "C-0142",
          "nombre_tercero": "Convenio Malecón SRL",
          "fecha": "2026-12-12",
          "importe": 8000,
          "moneda": "MLC",
          "medio": "banco_mlc",
          "importe_cup": 7520000,
          "comprobante_id": "01a29f18-25fd-758f-b13d-bfb24b905236",
          "usuario": "dania"
        }
      ],
      "lineas": [
        {
          "id": "01a29f18-25fc-77d7-8d25-8cbc997bf40c",
          "factura_id": "01a29f18-25fc-7a55-b344-ffa5ae756595",
          "linea": 1,
          "producto": "CAT-02",
          "descripcion": "Almuerzo institucional",
          "cantidad": 2,
          "precio": 4000,
          "importe": 8000
        }
      ]
    },
    "01a29f18-25fe-791a-bf77-4589dfd3628e": {
      "comprobante_etiqueta": "CB-2026-0143",
      "cobros": [],
      "lineas": [
        {
          "id": "01a29f18-25fd-7d03-813d-196e33d62957",
          "factura_id": "01a29f18-25fe-791a-bf77-4589dfd3628e",
          "linea": 1,
          "producto": "CAT-01",
          "descripcion": "Catering turístico",
          "cantidad": 2,
          "precio": 6000,
          "importe": 12000
        },
        {
          "id": "01a29f18-25fe-754e-80a0-265bcde2845d",
          "factura_id": "01a29f18-25fe-791a-bf77-4589dfd3628e",
          "linea": 2,
          "producto": "CAT-03",
          "descripcion": "Tour gastronómico vespertino",
          "cantidad": 1,
          "precio": 14000,
          "importe": 14000
        }
      ]
    },
    "01a29f18-25fe-7169-a0f7-6612fd47ce11": {
      "comprobante_etiqueta": "CB-2026-0144",
      "cobros": [
        {
          "id": "01a29f18-25ff-7297-b46d-3735244af750",
          "factura_id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
          "etiqueta": "A01-2026-0020",
          "tipo_factura": "venta",
          "tercero": "C-0142",
          "nombre_tercero": "Convenio Malecón SRL",
          "fecha": "2026-12-17",
          "importe": 400000,
          "moneda": "CUP",
          "medio": "banco_cup",
          "importe_cup": 400000,
          "comprobante_id": "01a29f18-25ff-75ac-912e-c3c35a3f6bce",
          "usuario": "dania"
        }
      ],
      "lineas": [
        {
          "id": "01a29f18-25fe-78d9-a22d-4c15bc78bc00",
          "factura_id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
          "linea": 1,
          "producto": "MEN-01",
          "descripcion": "Menú del día",
          "cantidad": 4,
          "precio": 160000,
          "importe": 640000
        },
        {
          "id": "01a29f18-25fe-7d32-ba6d-e2bfec60e97a",
          "factura_id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
          "linea": 2,
          "producto": "ALM-01",
          "descripcion": "Almuerzo ejecutivo",
          "cantidad": 2,
          "precio": 85000,
          "importe": 170000
        },
        {
          "id": "01a29f18-25fe-7913-9967-669b8e6f5467",
          "factura_id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
          "linea": 3,
          "producto": "JUG-01",
          "descripcion": "Jugo natural",
          "cantidad": 5,
          "precio": 18000,
          "importe": 90000
        },
        {
          "id": "01a29f18-25fe-74d3-b033-cbc1d11b014e",
          "factura_id": "01a29f18-25fe-7169-a0f7-6612fd47ce11",
          "linea": 4,
          "producto": "CAF-01",
          "descripcion": "Café espresso",
          "cantidad": 1,
          "precio": 12000,
          "importe": 12000
        }
      ]
    }
  },
  "sumas": {
    "ejercicio": 2026,
    "desde": "",
    "hasta": "2026-12-31",
    "filas": [
      {
        "cuenta": "11100000",
        "nombre": "Caja en CUP",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 26610875,
        "haber": 0,
        "saldo_final_d": 26610875,
        "saldo_final_a": 0
      },
      {
        "cuenta": "11200000",
        "nombre": "Caja en divisas (USD)",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 11280000,
        "haber": 0,
        "saldo_final_d": 11280000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "11301000",
        "nombre": "Clientes nacionales",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 6127000,
        "haber": 4370000,
        "saldo_final_d": 1757000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "11302000",
        "nombre": "Clientes por ventas en divisas",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 31960000,
        "haber": 7520000,
        "saldo_final_d": 24440000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "11500000",
        "nombre": "Banco BPA · cuenta en CUP",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 26220000,
        "haber": 15670000,
        "saldo_final_d": 10550000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "11600000",
        "nombre": "Banco BPA · cuenta en MLC",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 7520000,
        "haber": 0,
        "saldo_final_d": 7520000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "12100000",
        "nombre": "Mercancías para la venta",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 4060000,
        "haber": 3410000,
        "saldo_final_d": 650000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "12200000",
        "nombre": "Materias primas y materiales",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 12700000,
        "haber": 2310000,
        "saldo_final_d": 10390000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "12500000",
        "nombre": "Útiles y herramientas en uso",
        "naturaleza": "deudora",
        "clase": 1,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 170000,
        "haber": 85000,
        "saldo_final_d": 85000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "21100000",
        "nombre": "Edificaciones y obras",
        "naturaleza": "deudora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 6000000,
        "haber": 0,
        "saldo_final_d": 6000000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "21200000",
        "nombre": "Equipos de cocina",
        "naturaleza": "deudora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 2000000,
        "haber": 0,
        "saldo_final_d": 2000000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "21300000",
        "nombre": "Mobiliario y otros equipos",
        "naturaleza": "deudora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 600000,
        "haber": 0,
        "saldo_final_d": 600000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "21400000",
        "nombre": "Equipos de cómputo",
        "naturaleza": "deudora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 400000,
        "haber": 0,
        "saldo_final_d": 400000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "22100000",
        "nombre": "Dep. acumulada de edificaciones",
        "naturaleza": "acreedora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 587500,
        "saldo_final_d": 0,
        "saldo_final_a": 587500
      },
      {
        "cuenta": "22200000",
        "nombre": "Dep. acumulada de equipos",
        "naturaleza": "acreedora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 666663,
        "saldo_final_d": 0,
        "saldo_final_a": 666663
      },
      {
        "cuenta": "22300000",
        "nombre": "Dep. acumulada de mobiliario",
        "naturaleza": "acreedora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 155000,
        "saldo_final_d": 0,
        "saldo_final_a": 155000
      },
      {
        "cuenta": "22400000",
        "nombre": "Dep. acumulada de cómputo",
        "naturaleza": "acreedora",
        "clase": 2,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 241663,
        "saldo_final_d": 0,
        "saldo_final_a": 241663
      },
      {
        "cuenta": "31100000",
        "nombre": "Capital social",
        "naturaleza": "acreedora",
        "clase": 3,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 32500000,
        "saldo_final_d": 0,
        "saldo_final_a": 32500000
      },
      {
        "cuenta": "41100000",
        "nombre": "Proveedores nacionales",
        "naturaleza": "acreedora",
        "clase": 4,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 4445000,
        "haber": 5530000,
        "saldo_final_d": 0,
        "saldo_final_a": 1085000
      },
      {
        "cuenta": "41200000",
        "nombre": "Proveedores en divisas",
        "naturaleza": "acreedora",
        "clase": 4,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 9400000,
        "saldo_final_d": 0,
        "saldo_final_a": 9400000
      },
      {
        "cuenta": "41300000",
        "nombre": "Obligaciones con la ONAT",
        "naturaleza": "acreedora",
        "clase": 4,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 1001000,
        "saldo_final_d": 0,
        "saldo_final_a": 1001000
      },
      {
        "cuenta": "41400000",
        "nombre": "Obligaciones con el presupuesto",
        "naturaleza": "acreedora",
        "clase": 4,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 500500,
        "saldo_final_d": 0,
        "saldo_final_a": 500500
      },
      {
        "cuenta": "41500000",
        "nombre": "Nóminas por pagar",
        "naturaleza": "acreedora",
        "clase": 4,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 7735000,
        "haber": 8508500,
        "saldo_final_d": 0,
        "saldo_final_a": 773500
      },
      {
        "cuenta": "51100000",
        "nombre": "Ingresos por servicios gastronómicos",
        "naturaleza": "acreedora",
        "clase": 5,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 150000,
        "haber": 75417875,
        "saldo_final_d": 0,
        "saldo_final_a": 75267875
      },
      {
        "cuenta": "51200000",
        "nombre": "Ingresos por ventas de mercancías",
        "naturaleza": "acreedora",
        "clase": 5,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 0,
        "haber": 60000,
        "saldo_final_d": 0,
        "saldo_final_a": 60000
      },
      {
        "cuenta": "61100000",
        "nombre": "Costo de mercancías y materias primas",
        "naturaleza": "deudora",
        "clase": 6,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 5720000,
        "haber": 0,
        "saldo_final_d": 5720000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "61200000",
        "nombre": "Gastos de salario",
        "naturaleza": "deudora",
        "clase": 6,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 10010000,
        "haber": 0,
        "saldo_final_d": 10010000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "61300000",
        "nombre": "Gastos de combustible",
        "naturaleza": "deudora",
        "clase": 6,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 1540000,
        "haber": 0,
        "saldo_final_d": 1540000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "61400000",
        "nombre": "Gastos de electricidad y agua",
        "naturaleza": "deudora",
        "clase": 6,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 2035000,
        "haber": 0,
        "saldo_final_d": 2035000,
        "saldo_final_a": 0
      },
      {
        "cuenta": "61500000",
        "nombre": "Gastos por depreciación",
        "naturaleza": "deudora",
        "clase": 6,
        "saldo_inicial_d": 0,
        "saldo_inicial_a": 0,
        "debe": 650826,
        "haber": 0,
        "saldo_final_d": 650826,
        "saldo_final_a": 0
      }
    ],
    "total_debe": 167933701,
    "total_haber": 167933701,
    "cuadra": true
  },
  "resultados": {
    "ejercicio": 2026,
    "desde": "",
    "hasta": "2026-12-31",
    "ingresos": [
      {
        "cuenta": "51100000",
        "nombre": "Ingresos por servicios gastronómicos",
        "importe": 75267875
      },
      {
        "cuenta": "51200000",
        "nombre": "Ingresos por ventas de mercancías",
        "importe": 60000
      }
    ],
    "gastos": [
      {
        "cuenta": "61100000",
        "nombre": "Costo de mercancías y materias primas",
        "importe": 5720000
      },
      {
        "cuenta": "61200000",
        "nombre": "Gastos de salario",
        "importe": 10010000
      },
      {
        "cuenta": "61300000",
        "nombre": "Gastos de combustible",
        "importe": 1540000
      },
      {
        "cuenta": "61400000",
        "nombre": "Gastos de electricidad y agua",
        "importe": 2035000
      },
      {
        "cuenta": "61500000",
        "nombre": "Gastos por depreciación",
        "importe": 650826
      }
    ],
    "total_ingresos": 75327875,
    "total_gastos": 19955826,
    "utilidad": 55372049
  },
  "balance": {
    "ejercicio": 2026,
    "hasta": "2026-12-31",
    "activo": [
      {
        "cuenta": "11100000",
        "nombre": "Caja en CUP",
        "importe": 26610875
      },
      {
        "cuenta": "11200000",
        "nombre": "Caja en divisas (USD)",
        "importe": 11280000
      },
      {
        "cuenta": "11301000",
        "nombre": "Clientes nacionales",
        "importe": 1757000
      },
      {
        "cuenta": "11302000",
        "nombre": "Clientes por ventas en divisas",
        "importe": 24440000
      },
      {
        "cuenta": "11500000",
        "nombre": "Banco BPA · cuenta en CUP",
        "importe": 10550000
      },
      {
        "cuenta": "11600000",
        "nombre": "Banco BPA · cuenta en MLC",
        "importe": 7520000
      },
      {
        "cuenta": "12100000",
        "nombre": "Mercancías para la venta",
        "importe": 650000
      },
      {
        "cuenta": "12200000",
        "nombre": "Materias primas y materiales",
        "importe": 10390000
      },
      {
        "cuenta": "12500000",
        "nombre": "Útiles y herramientas en uso",
        "importe": 85000
      },
      {
        "cuenta": "21100000",
        "nombre": "Edificaciones y obras",
        "importe": 6000000
      },
      {
        "cuenta": "21200000",
        "nombre": "Equipos de cocina",
        "importe": 2000000
      },
      {
        "cuenta": "21300000",
        "nombre": "Mobiliario y otros equipos",
        "importe": 600000
      },
      {
        "cuenta": "21400000",
        "nombre": "Equipos de cómputo",
        "importe": 400000
      },
      {
        "cuenta": "22100000",
        "nombre": "Dep. acumulada de edificaciones",
        "importe": -587500
      },
      {
        "cuenta": "22200000",
        "nombre": "Dep. acumulada de equipos",
        "importe": -666663
      },
      {
        "cuenta": "22300000",
        "nombre": "Dep. acumulada de mobiliario",
        "importe": -155000
      },
      {
        "cuenta": "22400000",
        "nombre": "Dep. acumulada de cómputo",
        "importe": -241663
      }
    ],
    "pasivo": [
      {
        "cuenta": "41100000",
        "nombre": "Proveedores nacionales",
        "importe": 1085000
      },
      {
        "cuenta": "41200000",
        "nombre": "Proveedores en divisas",
        "importe": 9400000
      },
      {
        "cuenta": "41300000",
        "nombre": "Obligaciones con la ONAT",
        "importe": 1001000
      },
      {
        "cuenta": "41400000",
        "nombre": "Obligaciones con el presupuesto",
        "importe": 500500
      },
      {
        "cuenta": "41500000",
        "nombre": "Nóminas por pagar",
        "importe": 773500
      }
    ],
    "patrimonio": [
      {
        "cuenta": "31100000",
        "nombre": "Capital social",
        "importe": 32500000
      },
      {
        "cuenta": "33100000",
        "nombre": "Utilidad del ejercicio (en curso)",
        "importe": 55372049
      }
    ],
    "total_activo": 100632049,
    "total_pasivo": 12760000,
    "total_patrimonio": 87872049,
    "cuadra": true
  },
  "flujoCaja": {
    "filas": [
      {
        "mes": 1,
        "entradas": 2521075,
        "salidas": 585000,
        "neto": 1936075,
        "acumulado": 1936075
      },
      {
        "mes": 2,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 3098650
      },
      {
        "mes": 3,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 4261225
      },
      {
        "mes": 4,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 5423800
      },
      {
        "mes": 5,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 6586375
      },
      {
        "mes": 6,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 7748950
      },
      {
        "mes": 7,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 8911525
      },
      {
        "mes": 8,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 10074100
      },
      {
        "mes": 9,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 11236675
      },
      {
        "mes": 10,
        "entradas": 2521075,
        "salidas": 1358500,
        "neto": 1162575,
        "acumulado": 12399250
      },
      {
        "mes": 11,
        "entradas": 2821075,
        "salidas": 1358500,
        "neto": 1462575,
        "acumulado": 13861825
      },
      {
        "mes": 12,
        "entradas": 21099050,
        "salidas": 1500000,
        "neto": 19599050,
        "acumulado": 33460875
      }
    ],
    "neto": "334608.75",
    "saldo_inicial": "225000.00",
    "total_entradas": "491308.75",
    "total_salidas": "156700.00"
  },
  "tesoreria": {
    "posiciones": [
      {
        "cuenta": "11100000",
        "nombre": "Caja en CUP",
        "medio": "caja_cup",
        "moneda": "CUP",
        "saldo": 26610875,
        "saldo_cup": 26610875
      },
      {
        "cuenta": "11200000",
        "nombre": "Caja en divisas (USD)",
        "medio": "caja_usd",
        "moneda": "USD",
        "saldo": 12000,
        "saldo_cup": 11280000
      },
      {
        "cuenta": "11500000",
        "nombre": "Banco BPA · cuenta en CUP",
        "medio": "banco_cup",
        "moneda": "CUP",
        "saldo": 10550000,
        "saldo_cup": 10550000
      },
      {
        "cuenta": "11600000",
        "nombre": "Banco BPA · cuenta en MLC",
        "medio": "banco_mlc",
        "moneda": "MLC",
        "saldo": 8000,
        "saldo_cup": 7520000
      }
    ]
  },
  "antiguedad": {
    "hasta": "2026-12-22",
    "filas": [
      {
        "tercero": "C-0157",
        "nombre": "Oficina de Información Turística",
        "moneda": "CUP",
        "b0": 0,
        "b31": 0,
        "b61": 420000,
        "b91": 260000,
        "total": 680000
      },
      {
        "tercero": "C-0142",
        "nombre": "Convenio Malecón SRL",
        "moneda": "CUP",
        "b0": 877000,
        "b31": 200000,
        "b61": 0,
        "b91": 0,
        "total": 1077000
      },
      {
        "tercero": "C-0157",
        "nombre": "Oficina de Información Turística",
        "moneda": "USD",
        "b0": 26000,
        "b31": 0,
        "b61": 0,
        "b91": 0,
        "total": 26000
      }
    ],
    "cuadres": [
      {
        "moneda": "CUP",
        "cuenta": "11301000",
        "facturas": 1757000,
        "submayor": 1757000,
        "cuadra": true
      },
      {
        "moneda": "MLC",
        "cuenta": "11302000",
        "facturas": 0,
        "submayor": 0,
        "cuadra": true
      },
      {
        "moneda": "USD",
        "cuenta": "11302000",
        "facturas": 26000,
        "submayor": 26000,
        "cuadra": true
      },
      {
        "moneda": "CUP",
        "cuenta": "41100000",
        "facturas": 1085000,
        "submayor": 1085000,
        "cuadra": true
      },
      {
        "moneda": "USD",
        "cuenta": "41200000",
        "facturas": 10000,
        "submayor": 10000,
        "cuadra": true
      }
    ]
  },
  "inventario": {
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
  "kardex": {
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
  "nomina": {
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
  "nominaRRHH": {
    "id": "01a29f18-25f6-7ef3-9fb5-aa00c5acd389",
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
    "comprobante_id": "01a29f18-25f7-714b-a608-a0186942127f"
  },
  "trabajadores": {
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
  "conceptos": {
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
  "centros": {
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
  "activos": {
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
  "minfp": {
    "firma": "9b764cb2e0344237858c892d24ab2228b664d5615aa1d444c0d4b9aceb977895",
    "grupos": [
      {
        "Codigo": "100",
        "Nombre": "Activo",
        "Nivel": 1,
        "Verificado": true
      },
      {
        "Codigo": "200",
        "Nombre": "Pasivo",
        "Nivel": 1,
        "Verificado": true
      },
      {
        "Codigo": "300",
        "Nombre": "Patrimonio",
        "Nivel": 1,
        "Verificado": true
      },
      {
        "Codigo": "400",
        "Nombre": "Ingresos",
        "Nivel": 1,
        "Verificado": true
      },
      {
        "Codigo": "500",
        "Nombre": "Gastos",
        "Nivel": 1,
        "Verificado": true
      },
      {
        "Codigo": "600",
        "Nombre": "Determinaciones presupuestarias",
        "Nivel": 1,
        "Verificado": false
      },
      {
        "Codigo": "700",
        "Nombre": "Sector cooperativo",
        "Nivel": 1,
        "Verificado": false
      },
      {
        "Codigo": "800",
        "Nombre": "Tratamiento especial y reservado",
        "Nivel": 1,
        "Verificado": false
      },
      {
        "Codigo": "900",
        "Nombre": "Cuentas de orden",
        "Nivel": 1,
        "Verificado": true
      }
    ],
    "id": "minfp001-0000-7000-8000-000000000001",
    "nota": "Clasificador de Cuentas del MINFP (RES-494/16, NCIF Sección IV); los grupos marcados verificado=false penden de la publicación oficial completa del Anexo 1",
    "version": "RES-494-16",
    "vigente_desde": "2017-01-01",
    "vigente_hasta": ""
  },
  "terceros": {
    "terceros": [
      {
        "codigo": "BPA-115",
        "nombre": "Banco Popular de Ahorro",
        "tipo": "organismo"
      },
      {
        "codigo": "C-0142",
        "nombre": "Convenio Malecón SRL",
        "tipo": "cliente"
      },
      {
        "codigo": "P-0031",
        "nombre": "Importadora del Golfo SA",
        "tipo": "proveedor"
      },
      {
        "codigo": "P-0071",
        "nombre": "La Cuevita SRL (insumos)",
        "tipo": "proveedor"
      },
      {
        "codigo": "ONAT-01",
        "nombre": "ONAT Centro Habana",
        "tipo": "organismo"
      },
      {
        "codigo": "C-0157",
        "nombre": "Oficina de Información Turística",
        "tipo": "cliente"
      }
    ]
  },
  "bitacora": {
    "total": 189,
    "entradas": [
      {
        "entrada": 189,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "ernesto",
        "accion": "BorradorGuardado",
        "agregado": "comprobante",
        "hash_previo": "e3926bf52d5e4d9b…",
        "hash": "…"
      },
      {
        "entrada": 188,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "ernesto",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "1ace79b5c45ec209…",
        "hash": "…"
      },
      {
        "entrada": 187,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "ernesto",
        "accion": "ContrapartidaEmitida",
        "agregado": "comprobante",
        "hash_previo": "bd5b88dcecee6c15…",
        "hash": "…"
      },
      {
        "entrada": 186,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "ernesto",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "22b36b733d1860b6…",
        "hash": "…"
      },
      {
        "entrada": 185,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "ernesto",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "835c573937cfa1c6…",
        "hash": "…"
      },
      {
        "entrada": 184,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "dania",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "57365190db9caef3…",
        "hash": "…"
      },
      {
        "entrada": 183,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "dania",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "02bcff520e3ce874…",
        "hash": "…"
      },
      {
        "entrada": 182,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "dania",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "4a7204a12f8930f7…",
        "hash": "…"
      },
      {
        "entrada": 181,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "dania",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "c14b320050429c60…",
        "hash": "…"
      },
      {
        "entrada": 180,
        "momento": "2026-12-22T18:51:29Z",
        "usuario": "dania",
        "accion": "ComprobanteRegistrado",
        "agregado": "comprobante",
        "hash_previo": "3f9c8b70d66827bd…",
        "hash": "…"
      }
    ]
  }
};

// Congelación deliberada: el objeto es de solo lectura para el demo
// (evita mutaciones accidentales desde la consola del navegador).
Object.freeze(DATOS);
Object.freeze(DATOS.version);
Object.freeze(DATOS.panel);
Object.freeze(DATOS.cierre);
Object.freeze(DATOS.comprobantes);
Object.freeze(DATOS.facturas);
Object.freeze(DATOS.facturaDetalles);
Object.freeze(DATOS.sumas);
Object.freeze(DATOS.resultados);
Object.freeze(DATOS.balance);
Object.freeze(DATOS.flujoCaja);
Object.freeze(DATOS.tesoreria);
Object.freeze(DATOS.antiguedad);
Object.freeze(DATOS.inventario);
Object.freeze(DATOS.kardex);
Object.freeze(DATOS.nomina);
Object.freeze(DATOS.nominaRRHH);
Object.freeze(DATOS.trabajadores);
Object.freeze(DATOS.conceptos);
Object.freeze(DATOS.centros);
Object.freeze(DATOS.activos);
Object.freeze(DATOS.minfp);
Object.freeze(DATOS.terceros);
Object.freeze(DATOS.bitacora);
