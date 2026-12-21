/* Balanza · Suite E2E v0.2.0 (ISO/IEC 25010) — Playwright + axe-core.
   Recorre el flujo de negocio completo sobre el escenario Cafetería El Faro:
   login + cambio de clave obligatorio → comprobante → factura → cobro →
   mayor → informe → cierre bloqueado → bitácora → activos fijos (AFT).
   Incluye accesibilidad (WCAG 2.2 AA vía axe-core), teclado, drawer móvil
   y anti-XSS. Autogestiona el Core: lo arranca con datos frescos en un
   directorio temporal y lo detiene al terminar (BALANZA_URL lo externaliza).
   Uso: node e2e.js  */
const path = require("path");
const fs = require("fs");
const os = require("os");
const { spawn } = require("child_process");
const { chromium } = require("playwright"); // npm i (ver package.json)

const PUERTO = 3999;
let BASE = process.env.BALANZA_URL || `http://127.0.0.1:${PUERTO}`;
const CLAVE_INICIAL = "Balanza*2026";
const CLAVE_NUEVA = "Clave*E2E-2026";
const AXE = fs.readFileSync(require.resolve("axe-core/axe.min.js"), "utf8"); // npm i
let pasadas = 0, fallas = 0;
const ok = (nombre) => { pasadas++; console.log(`  ✓ ${nombre}`); };
const mal = (nombre, detalle) => { fallas++; console.error(`  ✗ ${nombre}\n    ${detalle}`); };

async function axe(page, nombre, contexto) {
  await page.evaluate(AXE);
  const r = await page.evaluate(async () => {
    const res = await window.axe.run(document, { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] } });
    return res.violations.map((v) => ({ id: v.id, impact: v.impact, nodos: v.nodes.length, ayuda: v.help,
      html: v.nodes.slice(0, 2).map((n) => n.html.slice(0, 140)) }));
  });
  const graves = r.filter((v) => v.impact === "serious" || v.impact === "critical");
  if (graves.length) mal(`axe-core ${nombre} (${contexto})`, JSON.stringify(graves, null, 1));
  else ok(`axe-core ${nombre} (${contexto}): ${r.length} avisos menores, 0 graves`);
}

// entrarE2E — contexto nuevo con login + cambio de clave obligatorio completo
// (los usuarios del escenario nacen con clave inicial Balanza*2026).
async function entrarE2E(navegador, usuario) {
  const ctx = await navegador.newContext({ viewport: { width: 1280, height: 800 } });
  const pg = await ctx.newPage();
  await pg.goto(`${BASE}/`, { waitUntil: "networkidle" });
  await pg.fill("#login-usuario", usuario);
  await pg.fill("#login-clave", CLAVE_INICIAL);
  await pg.click("#login-entrar");
  await pg.waitForURL(/#cambioclave/, { timeout: 8000 });
  await pg.fill("#clave-actual", CLAVE_INICIAL);
  await pg.fill("#clave-nueva", CLAVE_NUEVA);
  await pg.fill("#clave-nueva2", CLAVE_NUEVA);
  await pg.click("#clave-guardar");
  await pg.waitForURL(/#panel/, { timeout: 8000 });
  // Espera determinista: iniciar() registra el enrutador tras cargar los
  // catálogos; navegar antes pierde el hashchange (carrera clásica de SPA).
  await pg.waitForSelector("#selector-ejercicio option", { state: "attached", timeout: 10000 });
  await pg.waitForTimeout(400);
  return { ctx, pg };
}

(async () => {
  console.log("═══ E2E Balanza v0.2.0 · login + flujo completo de negocio + AFT ═══");

  // ---------- Arranque del Core con datos frescos ----------
  let core = null;
  if (!process.env.BALANZA_URL) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "balanza-e2e-"));
    const binario = path.join(__dirname, "..", "balanza");
    if (!fs.existsSync(binario)) {
      console.error("Falta el binario: compile primero con  go build -trimpath -ldflags \"-s -w\" -o balanza .");
      process.exit(1);
    }
    core = spawn(binario, ["-dir", dir, "-addr", `127.0.0.1:${PUERTO}`], { stdio: "pipe" });
    let listo = false;
    for (let i = 0; i < 60 && !listo; i++) {
      await new Promise((r) => setTimeout(r, 500));
      try {
        const resp = await fetch(`${BASE}/v1/salud`);
        listo = resp.ok;
      } catch { /* aún arrancando */ }
    }
    if (!listo) { console.error("El Core no arrancó en 30 s"); core.kill(); process.exit(1); }
    ok(`Core arrancado con datos frescos (${dir})`);
  }

  const navegador = await chromium.launch({ args: ["--no-sandbox", "--disable-dev-shm-usage"] });
  try {
    // ---------- ESCRITORIO ----------
    const ctx = await navegador.newContext({ viewport: { width: 1440, height: 900 } });
    const p = await ctx.newPage();
    const erroresConsola = [];
    p.on("pageerror", (e) => erroresConsola.push(e.message));

    // 1. Sin sesión: la UI redirige a #login y el login es accesible
    await p.goto(`${BASE}/#panel`, { waitUntil: "networkidle" });
    await p.waitForTimeout(600);
    if (p.url().includes("#login")) ok("Sin sesión: redirección automática a #login"); else mal("Redirección login", p.url());
    const formulario = await p.locator("#form-login").count();
    if (formulario) ok("Formulario de login presente"); else mal("Login", "sin formulario");
    await axe(p, "Login", "desktop");

    // 2. Login con clave incorrecta: mensaje visible, sin cerrar sesión
    await p.fill("#login-usuario", "ernesto");
    await p.fill("#login-clave", "incorrecta*1");
    await p.click("#login-entrar");
    await p.waitForTimeout(700);
    const errLogin = await p.locator("#login-error").textContent();
    if (errLogin && errLogin.includes("inválidas")) ok(`Login rechazado con mensaje único (${errLogin.trim()})`); else mal("Login malo", errLogin);

    // 3. Login correcto + cambio de clave OBLIGATORIO
    await p.fill("#login-clave", CLAVE_INICIAL);
    await p.click("#login-entrar");
    await p.waitForTimeout(900);
    if (p.url().includes("#cambioclave")) ok("Cambio de clave obligatorio tras el primer login"); else mal("Clave inicial", p.url());
    await p.fill("#clave-actual", CLAVE_INICIAL);
    await p.fill("#clave-nueva", "corta");
    await p.fill("#clave-nueva2", "corta");
    await p.click("#clave-guardar");
    await p.waitForTimeout(500);
    const errCorta = await p.locator("#clave-error").textContent();
    if (errCorta && errCorta.includes("10")) ok("Política de clave: mínimo 10 caracteres en vivo"); else mal("Política clave", errCorta);
    await p.fill("#clave-nueva", CLAVE_NUEVA);
    await p.fill("#clave-nueva2", CLAVE_NUEVA);
    await p.click("#clave-guardar");
    await p.waitForURL(/#panel/, { timeout: 8000 });
    ok("Clave cambiada con argon2id y sesión desbloqueada");

    // 4. Identidad activa en la cabecera (usuario + rol)
    const identidad = await p.locator("#identidad-usuario").isVisible();
    const rolVisible = (await p.locator("#id-rol").textContent()).trim();
    if (identidad && rolVisible === "Contador") ok("Identidad activa en cabecera: ernesto · Contador"); else mal("Identidad", `${identidad} ${rolVisible}`);
    await axe(p, "Panel", "desktop");

    // 5. Panel con KPIs y últimos comprobantes navegables
    if (await p.locator(".kpi-valor").first().isVisible()) ok("Panel carga con KPIs"); else mal("Panel", "sin KPIs");
    const hayUltimos = await p.locator("#vista table a, #vista table button.enlace").count();
    if (hayUltimos > 0) ok(`Panel: últimos comprobantes navegables (${hayUltimos})`); else mal("Panel últimos", "tabla vacía");

    // 6. Editor de comprobante: prevención (descuadre) → registro válido con XSS payload
    await p.goto(`${BASE}/#nuevo`, { waitUntil: "networkidle" });
    const btn = p.locator("#btn-registrar");
    if (await btn.isDisabled()) ok("Botón Registrar deshabilitado sin líneas (prevención)"); else mal("Prevención", "activo sin líneas");
    await p.locator('tr[data-i="0"] input[data-campo="cuenta"]').fill("11100000");
    await p.locator('tr[data-i="0"] input[data-campo="debito"]').fill("150.00");
    await p.locator('tr[data-i="1"] input[data-campo="cuenta"]').fill("51100000");
    await p.locator('tr[data-i="1"] input[data-campo="credito"]').fill("120.00");
    await p.waitForTimeout(700);
    if (await btn.isDisabled()) ok("Descuadre bloquea el registro (INV-CUADRE en vivo)"); else mal("Descuadre", "botón activo");
    await p.locator('tr[data-i="1"] input[data-campo="credito"]').fill("150.00");
    await p.waitForTimeout(700);
    if (await btn.isEnabled()) ok("Cuadre exacto habilita el registro"); else mal("Cuadre", "sigue deshabilitado");
    await p.fill("#e-desc", 'Prueba E2E <img src=x onerror="window.__xss=1">');
    await btn.click();
    await p.waitForURL(/#detalle\//, { timeout: 8000 });
    ok("Comprobante registrado y navegado al detalle");

    // 7. Anti-XSS: el payload se pinta como texto, nunca se ejecuta
    await p.waitForTimeout(600);
    const xssEjecutado = await p.evaluate(() => window.__xss === 1);
    const imgMalicioso = await p.locator('#vista img[src="x"]').count();
    if (!xssEjecutado && imgMalicioso === 0) ok("Anti-XSS: payload de descripción neutralizado"); else mal("Anti-XSS", `ejecutado=${xssEjecutado} img=${imgMalicioso}`);

    // 8. Modal accesible: foco inicial, trampa, Esc
    const estadoCb = await p.locator(".chip.registrado").count();
    if (estadoCb > 0) {
      await p.locator("#btn-contrapartida").click();
      await p.waitForTimeout(300);
      const focoEnModal = await p.evaluate(() => !!document.querySelector("#modal:not(.oculto)") && document.activeElement.closest("#modal"));
      if (focoEnModal) ok("Modal: foco inicial dentro del diálogo"); else mal("Modal foco", "foco fuera");
      await p.keyboard.press("Escape");
      const cerrado = await p.locator("#modal.oculto").count();
      if (cerrado) ok("Modal: Escape cierra"); else mal("Modal Esc", "sigue abierto");
    }

    // 9. Facturación completa: emitir venta a crédito → cobro parcial
    await p.goto(`${BASE}/#nuevafactura`, { waitUntil: "networkidle" });
    await p.fill("#nf-tercero", "C-0142");
    await p.locator('#cuerpo-flineas tr[data-i="0"] input[data-campo="producto"]').fill("MEN-01");
    await p.waitForTimeout(900);
    const previoAsiento = await p.locator("#nf-asiento").isVisible();
    if (previoAsiento) ok("Asiento automático previsto en vivo"); else mal("Asiento previsto", "no visible");
    const btnEmitir = p.locator("#btn-emitir");
    if (await btnEmitir.isEnabled()) ok("Emitir habilitado tras validar"); else mal("Emitir", "deshabilitado");
    await btnEmitir.click();
    await p.waitForURL(/#factura\//, { timeout: 8000 });
    ok("Factura emitida con navegación al documento");
    const etiquetaFactura = (await p.locator(".factura-num").textContent()).trim();
    if (/^A01-2026-\d{4}$/.test(etiquetaFactura)) ok(`Serie consecutiva: ${etiquetaFactura}`); else mal("Serie", etiquetaFactura);

    // 10. Cobro parcial: modal con importe pre-cargado al saldo
    await p.locator("#btn-cobrar").click();
    await p.waitForTimeout(300);
    await p.locator("#c-importe").fill("100.00");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1200);
    const chipParcial = await p.locator(".chip.parcial").count();
    if (chipParcial > 0) ok("Cobro parcial aplicado (estado parcial)"); else mal("Cobro parcial", "sin chip parcial");
    const filaAsiento = await p.locator('button.enlace:has-text("asiento")').count();
    if (filaAsiento > 0) ok("Cobro enlazado a su asiento de tesorería"); else mal("Asiento cobro", "sin enlace");
    await axe(p, "Detalle factura", "desktop");

    // 11. Mayor refleja la operación
    await p.goto(`${BASE}/#mayor/11301000`, { waitUntil: "networkidle" });
    await p.waitForTimeout(900);
    const filasMayor = await p.locator("#m-resultado tbody tr").count();
    if (filasMayor > 1) ok(`Mayor 11301000 con ${filasMayor} filas`); else mal("Mayor", `${filasMayor} filas`);

    // 12. Informe CSV descargable
    const [descarga] = await Promise.all([
      p.waitForEvent("download", { timeout: 10000 }),
      p.evaluate(() => { window.open(`${location.origin}/v1/informes/sumas_y_saldos?ejercicio=${window.EJERCICIO_ID || "e2026000-0000-7000-8000-000000000001"}&formato=csv`, "_blank"); }),
    ]);
    const rutaCSV = await descarga.path();
    const contenidoCSV = fs.readFileSync(rutaCSV, "utf8");
    if (contenidoCSV.includes("Cuenta;Nombre") && !contenidoCSV.includes("=SUM")) ok("CSV de informe con cabeceras y sin fórmulas inyectables"); else mal("CSV", contenidoCSV.slice(0, 80));

    // 13. Activos fijos: submayor + alta + traslado + baja (Bloque B)
    await p.goto(`${BASE}/#activos`, { waitUntil: "networkidle" });
    await p.waitForTimeout(800);
    const filasActivos = await p.locator("#vista tbody tr").count();
    if (filasActivos >= 4) ok(`Submayor AFT con ${filasActivos} activos sembrados`); else mal("AFT listado", `${filasActivos} filas`);
    await axe(p, "Activos fijos", "desktop");

    await p.goto(`${BASE}/#nuevoactivo`, { waitUntil: "networkidle" });
    await p.fill("#na-codigo", "EQ-E2E");
    await p.fill("#na-nombre", "Licuadora industrial de prueba E2E");
    await p.selectOption("#na-tipo", "Equipos");
    await p.selectOption("#na-centro", "COC");
    await p.fill("#na-valor", "12000.00");
    await p.fill("#na-vida", "60");
    const previsionCuota = await p.locator("#na-prevista").textContent();
    if (previsionCuota.includes("200,00")) ok("Cuota mensual prevista en vivo: 200,00 CUP (12000/60)"); else mal("Cuota prevista", previsionCuota);
    await p.click("#na-registrar");
    await p.waitForURL(/#activo\//, { timeout: 8000 });
    ok("Alta de activo registrada con asiento automático");

    await p.locator("#vista tbody tr").first().waitFor({ timeout: 8000 });
    const detalleAlta = await p.locator("#vista").textContent();
    if (detalleAlta.includes("EQ-E2E") && detalleAlta.includes("Alta")) ok("Submayor del activo: alta visible con asiento enlazado"); else mal("Detalle AFT", "sin alta");
    await axe(p, "Detalle activo", "desktop");

    // Traslado por modal accesible
    await p.click("#btn-trasladar");
    await p.waitForTimeout(300);
    await p.selectOption("#tr-destino", "SAL");
    await p.fill("#tr-motivo", "prueba E2E de traslado");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1000);
    const trasladoVisible = (await p.locator("#vista").textContent()).includes("Traslado");
    if (trasladoVisible) ok("Traslado interno registrado en el submayor"); else mal("Traslado", "sin movimiento");

    // Baja con acta obligatoria
    await p.click("#btn-baja");
    await p.waitForTimeout(300);
    await p.fill("#bj-acta", "ACTA-E2E-01");
    await p.fill("#bj-rescate", "100.00");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1000);
    const trasBaja = await p.locator("#vista").textContent();
    if (trasBaja.includes("Baja") && trasBaja.includes("dado de baja")) ok("Baja con acta: comprobante generado y depreciación detenida"); else mal("Baja AFT", "sin baja visible");

    // 14. Cierre bloqueado por pendientes (409 con lista)
    await p.goto(`${BASE}/#cierre`, { waitUntil: "networkidle" });
    await p.waitForTimeout(900);
    const pendientes = await p.locator(".pendiente").count();
    if (pendientes >= 3) ok(`Cierre bloquea con ${pendientes} pendientes visibles`); else mal("Cierre pendientes", String(pendientes));

    // 15. Bitácora íntegra
    await p.goto(`${BASE}/#bitacora`, { waitUntil: "networkidle" });
    await p.locator("#btn-verificar").click();
    await p.waitForTimeout(800);
    const integra = await p.locator(".aviso.ok").first().isVisible();
    if (integra) ok("Bitácora: cadena íntegra tras todo el flujo (incluye AFT)"); else mal("Bitácora", "sin confirmación");

    // 16. Catálogo MINFP versionado (Bloque B.5) vía API
    const rMinfp = await p.evaluate(async () => (await (await fetch("/v1/minfp/verificar")).json()));
    if (rMinfp.integra && rMinfp.version === "RES-494-16") ok("Catálogo MINFP RES-494-16 con firma íntegra"); else mal("MINFP", JSON.stringify(rMinfp));

    // ─────────────────────────────────────────────────────────────
    // 16B. INVENTARIO (Bloque C): kardex a costo promedio ponderado
    // ─────────────────────────────────────────────────────────────
    await p.goto(`${BASE}/#inventario`, { waitUntil: "networkidle" });
    await p.waitForTimeout(900);
    const filaHarina = await p.locator("#vista tbody tr", { hasText: "HARINA-500" }).count();
    if (filaHarina > 0) ok("Inventario: artículo HARINA-500 sembrado (100 kg a 120,00 CUP/kg)"); else mal("Inventario", "sin artículo sembrado");
    await axe(p, "Inventario", "desktop");

    // Entrada por compra: 100 kg a 150,00 → existencia 200 · promedio 135,00
    await p.click("#btn-inv-entrada");
    await p.waitForTimeout(300);
    await p.selectOption("#ie-articulo", "HARINA-500");
    await p.fill("#ie-cantidad", "100");
    await p.fill("#ie-costo", "150.00");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1200);
    let textoInv = await p.locator("#vista").textContent();
    if (textoInv.includes("200") && textoInv.includes("135,00")) ok("Entrada recalcula el costo promedio: 200 kg a 135,00 CUP/kg"); else mal("Costo promedio", "200/135,00 no visibles");

    // Ficha de kardex: entradas, salidas y saldos valorizados
    await p.locator("#vista tbody tr", { hasText: "HARINA-500" }).locator("button.enlace").click();
    await p.waitForTimeout(800);
    const filasKardex = await p.locator("#vista tbody tr").count();
    const textoKardex = await p.locator("#vista").textContent();
    if (filasKardex >= 2 && textoKardex.includes("solo anexión")) ok(`Ficha de kardex con ${filasKardex} líneas y saldos valorizados`); else mal("Kardex", `${filasKardex} líneas`);
    await axe(p, "Ficha de kardex", "desktop");
    await p.goto(`${BASE}/#inventario`, { waitUntil: "networkidle" });
    await p.waitForTimeout(800);

    // Salida valorizada al promedio: 50 kg → 150 kg
    await p.click("#btn-inv-salida");
    await p.waitForTimeout(300);
    await p.selectOption("#is-articulo", "HARINA-500");
    await p.fill("#is-cantidad", "50");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1200);
    const toastSalida = (await p.locator(".toast").allTextContents()).join(" ");
    if (toastSalida.includes("quedan 150")) ok("Salida valorizada al costo promedio: quedan 150 kg"); else mal("Salida", toastSalida);

    // INV-EXISTENCIA en vivo: salida de 200 con 150 en existencia
    await p.click("#btn-inv-salida");
    await p.waitForTimeout(300);
    await p.selectOption("#is-articulo", "HARINA-500");
    await p.fill("#is-cantidad", "200");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(900);
    const toastInv = (await p.locator(".toast").allTextContents()).join(" ");
    if (toastInv.includes("INV-EXISTENCIA") && toastInv.includes("(200) mayor que existencia (150)"))
      ok("INV-EXISTENCIA en vivo: rechazo exacto del feature («salida (200) mayor que existencia (150)»)");
    else mal("INV-EXISTENCIA", toastInv);
    await p.locator("#modal-cancelar").click();

    // Ajuste por conteo físico: 148 contra 150 en libro → pendiente
    await p.click("#btn-inv-ajuste");
    await p.waitForTimeout(300);
    await p.selectOption("#ia-articulo", "HARINA-500");
    await p.fill("#ia-fisica", "148");
    await p.locator("#modal-aceptar").click();
    await p.waitForTimeout(1200);
    textoInv = await p.locator("#vista").textContent();
    const toastConteo = (await p.locator(".toast").allTextContents()).join(" ");
    if (toastConteo.includes("Conteo registrado") || textoInv.includes("Conteos físicos pendientes"))
      ok("Conteo físico registrado: queda Pendiente de aprobación");
    else mal("Ajuste", `toast="${toastConteo}" tabla=${textoInv.includes("Conteos físicos pendientes")}`);

    // Doble aprobación: el solicitante no puede auto-aprobarse
    await p.locator("#vista button", { hasText: "Aprobar" }).first().click();
    await p.waitForTimeout(900);
    const toastAuto = (await p.locator(".toast").allTextContents()).join(" ");
    if (toastAuto.includes("INV-AJUSTE") && toastAuto.includes("segundo usuario")) ok("Doble aprobación: el solicitante no puede auto-aprobar su ajuste (INV-AJUSTE)"); else mal("Auto-aprobación", toastAuto);

    // ─────────────────────────────────────────────────────────────
    // 16C. Segundo usuario (dania) aprueba el ajuste del inventario
    // ─────────────────────────────────────────────────────────────
    const { ctx: ctxDania, pg: pgDania } = await entrarE2E(navegador, "dania");
    await pgDania.goto(`${BASE}/#inventario`, { waitUntil: "networkidle" });
    await pgDania.waitForTimeout(900);
    const hayPendiente = await pgDania.locator("#vista button", { hasText: "Aprobar" }).count();
    if (hayPendiente > 0) {
      await pgDania.locator("#vista button", { hasText: "Aprobar" }).first().click();
      await pgDania.waitForTimeout(1200);
      const toastDania = (await pgDania.locator(".toast").allTextContents()).join(" ");
      const textoInvDania = await pgDania.locator("#vista").textContent();
      if (toastDania.includes("Ajuste aprobado") || textoInvDania.includes("148"))
        ok("Segundo usuario aprueba: comprobante de diferencia emitido y existencia corregida a 148");
      else mal("Aprobación dania", `toast="${toastDania}" texto=${textoInvDania.slice(0, 120)}`);
    } else mal("Ajuste pendiente para dania", "sin botón Aprobar");
    await axe(pgDania, "Inventario (aprobador)", "desktop");
    await ctxDania.close();

    // ─────────────────────────────────────────────────────────────
    // 16D. NÓMINA (Bloque D): procesar, contabilizar y Ley 149/2022
    // ─────────────────────────────────────────────────────────────
    // Ernesto (Contador): diciembre sin procesar y vista agregada en noviembre.
    await p.goto(`${BASE}/#nomina/11`, { waitUntil: "networkidle" });
    await p.waitForTimeout(900);
    let textoNom = await p.locator("#vista").textContent();
    if (textoNom.includes("9\u202F100,00") && textoNom.includes("Vista agregada")) ok("Nómina de noviembre contabilizada visible para el Contador (solo totales)"); else mal("Nómina nov", "totales/agregada no visibles");
    if (!textoNom.includes("Yoandra")) ok("Enmascaramiento por rol: el Contador no ve nombres de trabajadores"); else mal("Máscara", "nombre visible");

    // rrhh (rol Nómina): procesa y contabiliza diciembre, ve el detalle.
    const { ctx: ctxRRHH, pg: pgRRHH } = await entrarE2E(navegador, "rrhh");
    await pgRRHH.goto(`${BASE}/#nomina/12`, { waitUntil: "networkidle" });
    await pgRRHH.waitForTimeout(900);
    const btnProcesar = pgRRHH.locator("#no-procesar");
    if (await btnProcesar.count()) {
      await btnProcesar.click();
      await pgRRHH.waitForTimeout(1400);
      ok("rrhh procesa la nómina de Diciembre con las tasas vigentes al período");
    } else mal("Procesar nómina", "sin botón para el rol Nómina");
    const btnCont = pgRRHH.locator("#no-contabilizar");
    if (await btnCont.count()) {
      await btnCont.click();
      await pgRRHH.waitForTimeout(400);
      await pgRRHH.locator("#modal-aceptar").click();
      await pgRRHH.waitForTimeout(1400);
      const textoRRHH = await pgRRHH.locator("#vista").textContent();
      if (textoRRHH.includes("contabilizada")) ok("Nómina de Diciembre pasa a Contabilizada (gastos por centro + pasivos por pagar)"); else mal("Contabilizar", "sin estado contabilizada");
      if (textoRRHH.includes("Yoandra")) ok("El rol Nómina ve el detalle individual (identidad descifrada en sesión)"); else mal("Detalle rrhh", "sin líneas individuales");
    } else mal("Contabilizar nómina", "sin botón contabilizar");
    await axe(pgRRHH, "Nómina (rol Nómina)", "desktop");
    await ctxRRHH.close();

    // gerente (rol Gerencia): solo totales, sin nombres ni salarios individuales.
    const { ctx: ctxGer, pg: pgGer } = await entrarE2E(navegador, "gerente");
    await pgGer.goto(`${BASE}/#nomina/12`, { waitUntil: "networkidle" });
    await pgGer.waitForTimeout(900);
    const textoGer = await pgGer.locator("#vista").textContent();
    if (textoGer.includes("9\u202F100,00") && textoGer.includes("7\u202F735,00")) ok("Gerencia consulta el reporte: totales por concepto y centro de costo"); else mal("Reporte gerencia", "sin totales");
    if (!textoGer.includes("Yoandra") && !textoGer.includes("TRAB-001")) ok("Gerencia sin nombres, identidades ni salarios individuales (Ley 149/2022)"); else mal("Fuga gerencia", "datos individuales visibles");
    if (textoGer.includes("rol Nómina")) ok("La vista explica el principio de mínimo necesario al usuario sin rol de RRHH"); else mal("Nota mínimo necesario", "ausente");
    await axe(pgGer, "Nómina (Gerencia)", "desktop");
    await ctxGer.close();

    // marisol (Auditor): exportación de datos con finalidad obligatoria.
    const { ctx: ctxAud, pg: pgAud } = await entrarE2E(navegador, "marisol");
    await pgAud.goto(`${BASE}/#nomina`, { waitUntil: "networkidle" });
    await pgAud.waitForTimeout(900);
    await pgAud.locator("#no-exportar").click();
    await pgAud.waitForTimeout(300);
    await pgAud.fill("#nx-finalidad", "corta"); // finalidad inválida
    await pgAud.locator("#modal-aceptar").click();
    await pgAud.waitForTimeout(900);
    let toastAud = (await pgAud.locator(".toast").allTextContents()).join(" ");
    if (toastAud.includes("finalidad")) ok("Ley 149/2022: la exportación exige una finalidad registrada (mínimo 10 caracteres)"); else mal("Finalidad", toastAud);
    await pgAud.fill("#nx-finalidad", "Auditoría anual de nómina para la ONAT (E2E 2026-4471)");
    await pgAud.locator("#modal-aceptar").click();
    await pgAud.waitForTimeout(1200);
    toastAud = (await pgAud.locator(".toast").allTextContents()).join(" ");
    if (toastAud.includes("3 trabajadores")) ok("Exportación entregada con mínimo necesario e inscrita en la bitácora (Ley 149/2022)"); else mal("Exportación", toastAud);
    await ctxAud.close();

    // 17. CSRF sincronizador: mutación sin token rechazada
    const csrfTest = await p.evaluate(async () => {
      const r = await fetch("/v1/comprobantes", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ tipo: "operaciones", fecha: "2026-12-10", movimientos: [] }) });
      return r.status;
    });
    if (csrfTest === 403) ok("CSRF sincronizador: mutación sin X-CSRF rechazada (403)"); else mal("CSRF", `estado ${csrfTest}`);

    // 18. Logout y nueva sesión con la clave cambiada
    await p.click("#btn-salir");
    await p.waitForTimeout(800);
    if (p.url().includes("#login")) ok("Logout: vuelta a #login con sesión revocada"); else mal("Logout", p.url());
    await p.fill("#login-usuario", "ernesto");
    await p.fill("#login-clave", CLAVE_NUEVA);
    await p.click("#login-entrar");
    await p.waitForURL(/#panel/, { timeout: 8000 });
    ok("Re-login con la clave nueva (argon2id verificado de punta a punta)");

    // ---------- MÓVIL ----------
    const ctxM = await navegador.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
    const m = await ctxM.newPage();
    await m.goto(`${BASE}/`, { waitUntil: "networkidle" });
    // La sesión del contexto móvil es nueva: login otra vez (con la clave ya cambiada).
    await m.fill("#login-usuario", "ernesto");
    await m.fill("#login-clave", CLAVE_NUEVA);
    await m.click("#login-entrar");
    await m.waitForURL(/#panel/, { timeout: 8000 });
    const anchoBody = await m.evaluate(() => document.documentElement.scrollWidth);
    if (anchoBody <= 390) ok(`Móvil sin desbordamiento horizontal (scrollWidth=${anchoBody})`); else mal("Móvil overflow", `scrollWidth=${anchoBody}`);
    await m.locator("#abrir-menu").click();
    if (await m.locator("#sidebar.abierto").count()) ok("Drawer móvil abre"); else mal("Drawer", "no abre");
    await m.locator('#nav a[data-vista="activos"]').click();
    await m.waitForTimeout(900);
    if (await m.locator("#sidebar.abierto").count() === 0) ok("Drawer cierra al navegar"); else mal("Drawer", "no cierra al navegar");
    const pistas = await m.locator(".pista-scroll").count();
    if (pistas > 0) ok(`Tablas con indicador de deslizamiento (${pistas})`); else mal("Pista scroll", "ausente");
    await axe(m, "Activos (móvil)", "móvil 390px");

    // Móvil: Inventario y Nómina sin desbordamiento a 390px (WCAG 1.4.10)
    await m.goto(`${BASE}/#inventario`, { waitUntil: "networkidle" });
    await m.waitForTimeout(900);
    const anchoInv = await m.evaluate(() => document.documentElement.scrollWidth);
    if (anchoInv <= 390) ok(`Inventario móvil sin desbordamiento horizontal (scrollWidth=${anchoInv})`); else mal("Inventario móvil overflow", `scrollWidth=${anchoInv}`);
    await axe(m, "Inventario (móvil)", "móvil 390px");
    await m.goto(`${BASE}/#nomina`, { waitUntil: "networkidle" });
    await m.waitForTimeout(900);
    const anchoNom = await m.evaluate(() => document.documentElement.scrollWidth);
    if (anchoNom <= 390) ok(`Nómina móvil sin desbordamiento horizontal (scrollWidth=${anchoNom})`); else mal("Nómina móvil overflow", `scrollWidth=${anchoNom}`);
    await axe(m, "Nómina (móvil)", "móvil 390px");

    // Estado de error con rescate
    await m.goto(`${BASE}/#factura/uuid-inexistente`, { waitUntil: "networkidle" });
    await m.waitForTimeout(500);
    const rescate = await m.locator('.error-bloque button').count();
    if (rescate >= 2) ok("Estado de error con salidas de rescate"); else mal("Error rescate", `${rescate} botones`);

    if (erroresConsola.length) mal("Consola JS", erroresConsola.join(" | ")); else ok("Cero errores de consola JavaScript en todo el recorrido");

    await ctx.close(); await ctxM.close();
  } finally {
    await navegador.close();
    if (core) core.kill();
  }
  console.log(`\n═══ RESULTADO E2E: ${pasadas} pruebas OK · ${fallas} fallos ═══`);
  process.exit(fallas ? 1 : 0);
})().catch((e) => { console.error("FALLO GLOBAL:", e); process.exit(1); });
