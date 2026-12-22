/* Balanza · Generador de capturas de la interfaz (Playwright).
   Arranca el Core con datos frescos, recorre las vistas clave de la SPA y
   guarda PNG en docs/img/. Se usa para documentar el repositorio y el sitio
   público (GitHub Pages / Netlify); las capturas siempre corresponden al
   escenario demo real "Cafetería El Faro", sin retoques.

   Uso:  node scripts/capturas.js            (requiere npm i una vez)
   Salida: docs/img/{login,panel,nuevo,nuevafactura,inventario,nomina,
                     activos,cierre,ayuda,movil}.png                     */
const path = require("path");
const fs = require("fs");
const os = require("os");
const { spawn } = require("child_process");
const { chromium } = require("playwright");

const PUERTO = 3996;
const BASE = `http://127.0.0.1:${PUERTO}`;
const CLAVE_INICIAL = "Balanza*2026";
const CLAVE_NUEVA = "Clave*Cap-2026";
const SALIDA = path.join(__dirname, "..", "docs", "img");

// Espera a que el Core responda: el primer arranque siembra el escenario.
async function esperarCore(msTotal = 30000) {
  const fin = Date.now() + msTotal;
  while (Date.now() < fin) {
    try {
      const r = await fetch(`${BASE}/`);
      if (r.ok) return;
    } catch { /* aún no escucha: reintentar */ }
    await new Promise((r) => setTimeout(r, 300));
  }
  throw new Error("el Core no respondió a tiempo");
}

(async () => {
  fs.mkdirSync(SALIDA, { recursive: true });
  const dirDatos = fs.mkdtempSync(path.join(os.tmpdir(), "balanza-cap-"));

  // Binario de producción recién compilado (ver Makefile · `make build`).
  const core = spawn(path.join(__dirname, "..", "balanza"),
    ["-dir", dirDatos, "-addr", `127.0.0.1:${PUERTO}`], { stdio: "pipe" });
  process.on("exit", () => { try { core.kill("SIGTERM"); } catch { } });
  await esperarCore();

  const navegador = await chromium.launch();
  const ctx = await navegador.newContext({ viewport: { width: 1280, height: 800 } });
  const pg = await ctx.newPage();

  // Login con cambio de clave obligatorio (flujo real de primer arranque).
  await pg.goto(`${BASE}/`, { waitUntil: "networkidle" });
  await pg.fill("#login-usuario", "ernesto");
  await pg.fill("#login-clave", CLAVE_INICIAL);
  await pg.click("#login-entrar");
  await pg.waitForURL(/#cambioclave/, { timeout: 8000 });
  await pg.fill("#clave-actual", CLAVE_INICIAL);
  await pg.fill("#clave-nueva", CLAVE_NUEVA);
  await pg.fill("#clave-nueva2", CLAVE_NUEVA);
  await pg.click("#clave-guardar");
  await pg.waitForURL(/#panel/, { timeout: 8000 });
  await pg.waitForSelector("#selector-ejercicio option", { state: "attached", timeout: 10000 });
  await pg.waitForTimeout(600);

  // captura(vista, archivo, selVisible) — navega por hash, espera al contenido
  // y congela la vista completa en PNG (fullscreen para capturar el scroll).
  const captura = async (vista, archivo, selVisible = "main, #contenido, #app") => {
    await pg.evaluate((v) => { location.hash = v; }, vista);
    await pg.waitForSelector(selVisible, { timeout: 10000 }).catch(() => { });
    await pg.waitForTimeout(900); // esqueleto → datos + gráficos ligeros
    await pg.screenshot({ path: path.join(SALIDA, archivo), fullPage: true });
    console.log(`  ✓ ${archivo} (#${vista})`);
  };

  // La vista de login se captura ANTES de autenticar: contexto nuevo.
  const ctxLogin = await navegador.newContext({ viewport: { width: 1280, height: 800 } });
  const pgLogin = await ctxLogin.newPage();
  await pgLogin.goto(`${BASE}/`, { waitUntil: "networkidle" });
  await pgLogin.waitForTimeout(500);
  await pgLogin.screenshot({ path: path.join(SALIDA, "login.png") });
  console.log("  ✓ login.png");
  await ctxLogin.close();

  await captura("panel", "panel.png");
  await captura("nuevo", "nuevo.png");            // editor de comprobantes en vivo
  await captura("nuevafactura", "nuevafactura.png"); // factura con asiento previsto
  await captura("inventario", "inventario.png");  // Kardex a costo promedio
  await captura("nomina", "nomina.png");          // nómina con máscaras por rol
  await captura("activos", "activos.png");        // AFT + depreciación
  await captura("cierre", "cierre.png");          // ciclo de cierre guiado
  await captura("ayuda", "ayuda.png");            // recorrido guiado dentro de la app

  // Móvil (390 px): drawer de navegación abierto — WCAG 2.2 AA en pequeño.
  const ctxMovil = await navegador.newContext({ viewport: { width: 390, height: 844 } });
  const pgMovil = await ctxMovil.newPage();
  await pgMovil.goto(`${BASE}/`, { waitUntil: "networkidle" });
  await pgMovil.fill("#login-usuario", "ernesto");
  await pgMovil.fill("#login-clave", CLAVE_NUEVA);
  await pgMovil.click("#login-entrar");
  await pgMovil.waitForURL(/#panel/, { timeout: 8000 });
  await pgMovil.waitForSelector("#selector-ejercicio option", { state: "attached", timeout: 10000 });
  await pgMovil.waitForTimeout(600);
  const boton = await pgMovil.$("#abrir-menu, [aria-label='Abrir menú'], .menu-boton, button.hamburguesa");
  if (boton) { await boton.click(); await pgMovil.waitForTimeout(450); }
  await pgMovil.screenshot({ path: path.join(SALIDA, "movil.png") });
  console.log("  ✓ movil.png (390 px, drawer abierto)");
  await ctxMovil.close();

  await navegador.close();
  core.kill("SIGTERM");
  fs.rmSync(dirDatos, { recursive: true, force: true });
  console.log(`═══ Capturas listas en ${SALIDA} ═══`);
})().catch((e) => { console.error("FALLO:", e); process.exit(1); });
