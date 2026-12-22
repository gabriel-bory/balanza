/* ═══════════════════════════════════════════════════════════════════════════
   Balanza · Lógica del demo estático (docs/demo/demo.js) — v0.2.2.
   Réplica del comportamiento de la UI real (web/app.js) reducida al alcance
   del demo público: autenticación local de la cuenta documentada
   (admin / Admin1234!, README §Escenario), enrutador por hash, OCHO vistas
   alimentadas por la instantánea real de datos-demo.js (panel, comprobantes
   con detalle interactivo, facturas con cartera y documento, informes con
   pestañas, inventario, nómina, activos y cierre), FLUJO DE TRABAJO GUIADO
   (tareas con progreso), toasts accesibles y cierre de sesión. Sin red, sin
   dependencias, sin marcos: el mismo JavaScript artesanal del Core (ADR-001,
   stack congelado). Accesibilidad WCAG 2.2 AA en cada componente.
   ═══════════════════════════════════════════════════════════════════════════ */
"use strict";

// ── Utilerías (idénticas a web/app.js: mismo formato, mismo escapado) ──────
const $ = (sel, raiz = document) => raiz.querySelector(sel);
const $$ = (sel, raiz = document) => [...raiz.querySelectorAll(sel)];

function fmt(importe) {
  if (importe === null || importe === undefined || importe === "") return "—";
  const [ent, dec] = String(importe).split(".");
  const conSep = ent.replace(/\B(?=(\d{3})+(?!\d))/g, "\u202F");
  return dec !== undefined ? `${conSep},${dec}` : conSep;
}
function fmtFecha(iso) {
  if (!iso || iso.length !== 10) return iso || "—";
  const [a, m, d] = iso.split("-");
  return `${d}/${m}/${a}`;
}
function esc(s) {
  return String(s ?? "").replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}
// fmtC: centavos (entero que llega del Core) → texto con 2 decimales.
function fmtC(cent) { return fmt((cent / 100).toFixed(2)); }

const MESES = ["", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
  "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"];

// ── Constantes del demo ────────────────────────────────────────────────────
// Cuenta de demostración sembrada por el Core v0.2.2 (semilla idempotente).
// En el binario real esta cuenta entra igual (sin cambio obligatorio) pero
// con sesión firmada HMAC, cookie HttpOnly y CSRF; aquí se comprueba en
// local porque no hay servidor (el demo es estático por definición).
const CUENTA_DEMO = { usuario: "admin", clave: "Admin1234!", rol: "Administrador" };
const CLAVE_SESION = "balanza-demo-sesion";       // sessionStorage: muere con la pestaña
const CLAVE_TAREAS = "balanza-demo-tareas";       // progreso del flujo guiado

// ── Toasts: visibilidad del estado del sistema (heurística N1) ─────────────
function toast(mensaje, tipo = "", detalle = "") {
  const el = document.createElement("div");
  el.className = `toast ${tipo}`;
  el.innerHTML = esc(mensaje) + (detalle ? `<span class="inv">${esc(detalle)}</span>` : "");
  $("#toasts").appendChild(el);
  setTimeout(() => el.remove(), detalle ? 7000 : 4200);
}

// ── Menú móvil (velo): réplica del Core ────────────────────────────────────
function abrirMenu() {
  $("#sidebar").classList.add("abierto");
  $("#velo").hidden = false;
  document.body.classList.add("menu-abierto");
  $("#abrir-menu").setAttribute("aria-expanded", "true");
  $("#cerrar-menu").focus();
}
function cerrarMenu() {
  $("#sidebar").classList.remove("abierto");
  $("#velo").hidden = true;
  document.body.classList.remove("menu-abierto");
  $("#abrir-menu").setAttribute("aria-expanded", "false");
}
$("#abrir-menu").onclick = abrirMenu;
$("#cerrar-menu").onclick = cerrarMenu;
$("#velo").onclick = cerrarMenu;
$$("#nav a[href^='#']").forEach((a) => a.addEventListener("click", cerrarMenu));

// indicarScroll — WCAG 2.1.1 (scrollable-region-focusable): las regiones que
// deslizan entran al orden de tabulación con nombre accesible; las que no
// deslizan se retiran del orden (misma regla que web/app.js).
function indicarScroll() {
  $$(".tabla-envoltura, .grafico-envoltura").forEach((el) => {
    if (el.scrollWidth <= el.clientWidth + 4) {
      el.removeAttribute("tabindex");
      el.removeAttribute("role");
      el.removeAttribute("aria-label");
      return;
    }
    el.tabIndex = 0;
    el.setAttribute("role", "region");
    const nombre = el.querySelector("caption")?.textContent?.trim()
      || el.querySelector("svg")?.getAttribute("aria-label")
      || "tabla desplazable";
    el.setAttribute("aria-label", nombre + " (desliza con las flechas)");
  });
}

// ── Sesión del demo ────────────────────────────────────────────────────────
function sesionActiva() {
  return sessionStorage.getItem(CLAVE_SESION) === CUENTA_DEMO.usuario;
}
function pintarIdentidad() {
  const activa = sesionActiva();
  $("#identidad-usuario").hidden = !activa;
  if (activa) {
    $("#id-nombre").textContent = CUENTA_DEMO.usuario;
    $("#id-rol").textContent = CUENTA_DEMO.rol;
  }
}
function salir() {
  sessionStorage.removeItem(CLAVE_SESION);
  sessionStorage.removeItem(CLAVE_TAREAS);
  pintarIdentidad();
  toast("Sesión de la demo cerrada", "ok");
  location.hash = "#login";
}
$("#btn-salir").onclick = salir;

// ═══════════════════════════════════════════════════════════════════════════
// FLUJO DE TRABAJO GUIADO · ocho tareas que recorren el ciclo contable
// ═══════════════════════════════════════════════════════════════════════════
// El progreso vive en sessionStorage (muere con la pestaña, como la sesión).
// Cada tarea se marca sola al visitar su vista; el botón flotante muestra el
// avance con un anillo de progreso y se celebra al completar el recorrido.
const TAREAS = [
  { id: "panel",       titulo: "Revisar el panel del ejercicio",   detalle: "KPIs reales del 2026, ingresos vs gastos y estado del sistema." },
  { id: "comprobantes", titulo: "Explorar el libro diario",        detalle: "Abra un comprobante y examine sus movimientos y sello encadenado." },
  { id: "facturas",    titulo: "Seguir la cartera de facturas",    detalle: "Bandas de antigüedad, cobros aplicados y el documento imprimible." },
  { id: "informes",    titulo: "Leer los estados financieros",     detalle: "Sumas y saldos, resultados, balance general y flujo de caja." },
  { id: "nomina",      titulo: "Nómina bajo la Ley 149/2022",      detalle: "Devengos, retenciones y el enmascaramiento por rol en acción." },
  { id: "inventario",  titulo: "Inventario a costo promedio",      detalle: "Existencias valorizadas y kardex de solo anexión." },
  { id: "activos",     titulo: "Activos fijos y depreciación",     detalle: "Submayor AFT con cuota mensual y valor en libros." },
  { id: "cierre",      titulo: "Preparar el cierre del ejercicio", detalle: "Pasos, pendientes reales y bitácora encadenada." },
];
let tareaCelebrada = false;

function tareasHechas() {
  try { return JSON.parse(sessionStorage.getItem(CLAVE_TAREAS) || "[]"); }
  catch { return []; }
}
function marcarTarea(id) {
  const t = TAREAS.find((x) => x.id === id);
  if (!t) return;
  const hechas = tareasHechas();
  if (hechas.includes(id)) return;
  hechas.push(id);
  sessionStorage.setItem(CLAVE_TAREAS, JSON.stringify(hechas));
  toast(`Tarea completada: ${t.titulo}`, "ok", `${hechas.length}/${TAREAS.length} del flujo guiado`);
  pintarBotonTareas();
  if (hechas.length === TAREAS.length && !tareaCelebrada) {
    tareaCelebrada = true;
    setTimeout(() => {
      toast("¡Recorrido completo! Usted acaba de ver el ciclo contable entero: operar → vender y cobrar → analizar → cerrar.", "ok", "Demo de Balanza v0.2.2");
      pintarBotonTareas();
    }, 900);
  }
}
function anilloProgreso(hechas, total) {
  // SVG mínimo: anillo de progreso accesible (decorativo, aria-hidden).
  const r = 15.5, c = 2 * Math.PI * r, off = c * (1 - hechas / total);
  return `<svg width="38" height="38" viewBox="0 0 38 38" aria-hidden="true" focusable="false">
    <circle cx="19" cy="19" r="${r}" fill="none" stroke="rgba(255,255,255,.28)" stroke-width="3.4"/>
    <circle cx="19" cy="19" r="${r}" fill="none" stroke="#7CC97F" stroke-width="3.4"
      stroke-linecap="round" stroke-dasharray="${c.toFixed(1)}" stroke-dashoffset="${off.toFixed(1)}"
      transform="rotate(-90 19 19)" style="transition: stroke-dashoffset .4s ease"/>
    <text x="19" y="20" dy="4" text-anchor="middle" font-size="11.5" font-weight="700" fill="#fff">${hechas}</text>
  </svg>`;
}
function pintarBotonTareas() {
  const hechas = tareasHechas();
  const terminado = hechas.length === TAREAS.length;
  $("#btn-tareas").innerHTML = `
    ${anilloProgreso(hechas.length, TAREAS.length)}
    <span class="btn-tareas-texto">Flujo guiado</span>`;
  $("#btn-tareas").classList.toggle("terminado", terminado);
  $("#btn-tareas").setAttribute("aria-label",
    `Flujo de trabajo guiado: ${hechas.length} de ${TAREAS.length} tareas completadas. Abrir la lista de tareas`);
}
function pintarPanelTareas() {
  const hechas = tareasHechas();
  const terminado = hechas.length === TAREAS.length;
  const items = TAREAS.map((t, i) => {
    const hecha = hechas.includes(t.id);
    return `<li class="tarea ${hecha ? "hecha" : ""}">
      <span class="tarea-num" aria-hidden="true">${hecha ? "✓" : i + 1}</span>
      <span class="tarea-cuerpo">
        <span class="tarea-titulo">${esc(t.titulo)}</span>
        <span class="tarea-detalle">${esc(t.detalle)}</span></span>
      <button class="btn-tarea-ir ${hecha ? "revisar" : ""}" data-ir="${t.id}"
        aria-label="${hecha ? "Revisar" : "Ir a"}: ${esc(t.titulo)}" title="${hecha ? "Revisar" : "Ir"}: ${esc(t.titulo)}">→</button>
    </li>`;
  }).join("");
  $("#panel-tareas-cuerpo").innerHTML = `
    <p class="tareas-progreso-texto" role="status">${terminado
      ? "Recorrido completo: las ocho piezas del ciclo contable."
      : `${hechas.length} de ${TAREAS.length} tareas · cada vista que visita se marca sola.`}</p>
    <ol class="tareas-lista">${items}</ol>
    <div class="tareas-acciones">
      <button class="btn mini secundario" id="tareas-reiniciar">Reiniciar el flujo</button>
      <button class="btn mini secundario" id="tareas-cerrar">Cerrar</button>
    </div>`;
  $("#tareas-reiniciar").onclick = () => {
    sessionStorage.removeItem(CLAVE_TAREAS);
    tareaCelebrada = false;
    pintarPanelTareas();
    pintarBotonTareas();
    toast("Flujo guiado reiniciado.");
  };
  $("#tareas-cerrar").onclick = cerrarPanelTareas;
  $("#tareas-cerrar-x").onclick = cerrarPanelTareas;
  $$("#panel-tareas-cuerpo [data-ir]").forEach((b) =>
    b.addEventListener("click", cerrarPanelTareas));
}
function abrirPanelTareas() {
  pintarPanelTareas();
  $("#velo-tareas").hidden = false;
  $("#panel-tareas").hidden = false;
  $("#btn-tareas").setAttribute("aria-expanded", "true");
  // Foco SIN desplazar el scroll: el botón del pie arrastraba la lista al
  // fondo (bug real detectado en la verificación visual v0.2.2).
  requestAnimationFrame(() => {
    $("#panel-tareas-cuerpo").scrollTop = 0;
    $("#tareas-cerrar-x").focus({ preventScroll: true });
  });
}
function cerrarPanelTareas() {
  $("#velo-tareas").hidden = true;
  $("#panel-tareas").hidden = true;
  $("#btn-tareas").setAttribute("aria-expanded", "false");
  $("#btn-tareas").focus();
}
$("#btn-tareas").onclick = abrirPanelTareas;
$("#velo-tareas").onclick = cerrarPanelTareas;
document.addEventListener("keydown", (ev) => {
  if (ev.key === "Escape" && !$("#panel-tareas").hidden) cerrarPanelTareas();
});

// ── Enrutador por hash (mismo contrato que el Core) ────────────────────────
const TITULOS = {
  login: "Iniciar sesión", panel: "Panel", comprobantes: "Comprobantes",
  facturas: "Facturas y cartera", informes: "Informes financieros",
  inventario: "Inventario", nomina: "Nómina · Ley 149/2022", activos: "Activos fijos",
  cierre: "Cierre del ejercicio",
};
const VISTAS = {};

function enrutador() {
  const vista = (location.hash || "#login").slice(1).split("?")[0] || "login";
  // Guardas: sin sesión solo se ve el login; con sesión el login redirige.
  if (!sesionActiva() && vista !== "login") { location.hash = "#login"; return; }
  if (sesionActiva() && vista === "login") { location.hash = "#panel"; return; }
  // v0.2.2 · escena de vidrio: el login ocupa la pantalla completa.
  document.body.classList.toggle("en-login", vista === "login");
  $("#btn-tareas").hidden = vista === "login";
  const fn = VISTAS[vista] || VISTAS.login;
  $("#titulo-vista").textContent = TITULOS[vista] || "Balanza";
  $$("#nav a[data-vista]").forEach((a) =>
    a.classList.toggle("activo", a.dataset.vista === vista));
  fn();
  indicarScroll();
  if (sesionActiva()) marcarTarea(vista);
}
window.addEventListener("hashchange", enrutador);

// ═══════════════ VISTA: Login (capa Vidrio v0.2.2 · credenciales demo) ═════
VISTAS.login = () => {
  $("#vista").innerHTML = `
    <div class="login-escena" aria-hidden="true">
      <div class="login-fondo"></div>
      <div class="login-veladura"></div>
      <div class="login-orbe o1"></div>
      <div class="login-orbe o2"></div>
      <div class="login-orbe o3"></div>
    </div>
    <div class="login-envoltura">
      <div class="login-columna">
        <div class="login-tarjeta">
          <div class="login-marca-fila">
            <div class="login-marca" aria-hidden="true">⚖</div>
            <div>
              <div class="titulo">Balanza</div>
              <div class="subtitulo">núcleo contable offline de la unidad</div>
            </div>
          </div>
          <h2>Iniciar sesión</h2>
          <p class="login-lema">Demo interactiva con la instantánea real de una
            cafetería: el libro, la cartera, la nómina y el cierre de 2026.</p>
          <form id="form-login" novalidate>
            <label class="campo">
              <span>Usuario</span>
              <input id="login-usuario" name="usuario" autocomplete="username" required
                     autocapitalize="none" spellcheck="false" inputmode="text" placeholder="admin">
            </label>
            <label class="campo">
              <span>Clave</span>
              <span class="clave-envoltura">
                <input id="login-clave" name="clave" type="password" autocomplete="current-password" required placeholder="••••••••••">
                <button class="btn-ver-clave" type="button" id="ver-clave" aria-label="Mostrar la clave"
                        aria-pressed="false" title="Mostrar u ocultar la clave">👁</button>
              </span>
            </label>
            <p class="login-error" id="login-error" role="alert" aria-live="polite"></p>
            <button class="btn btn-block" type="submit" id="login-entrar">Entrar</button>
          </form>
          <p class="login-pista">Cuenta del demo: <b>admin</b> · clave: <b>Admin1234!</b></p>
          <p class="login-nota">Demo estática sin servidor. El binario real añade 6 usuarios por rol
            (clave inicial Balanza*2026 con cambio obligatorio), sesiones firmadas, CSRF y
            bloqueo anti fuerza bruta.</p>
        </div>
        <p class="login-pie">Instantánea del Core v${esc(DATOS.version)} · escenario Cafetería El Faro ·
          <a href="https://github.com/gabriel-bory/balanza" target="_blank" rel="noopener">código y binarios en GitHub</a></p>
      </div>
    </div>`;
  const $err = $("#login-error");
  setTimeout(() => $("#login-usuario").focus(), 50);
  $("#ver-clave").onclick = () => {
    const $c = $("#login-clave"), $b = $("#ver-clave");
    const visible = $c.type === "password";
    $c.type = visible ? "text" : "password";
    $b.setAttribute("aria-pressed", String(visible));
    $b.setAttribute("aria-label", visible ? "Ocultar la clave" : "Mostrar la clave");
    $c.focus();
  };
  $("#form-login").onsubmit = (ev) => {
    ev.preventDefault();
    $err.textContent = "";
    const usuario = $("#login-usuario").value.trim();
    const clave = $("#login-clave").value;
    if (!usuario || !clave) { $err.textContent = "Indique usuario y clave."; return; }
    $("#login-entrar").disabled = true;
    // Autenticación local del demo: misma cuenta que siembra el Core v0.2.2.
    // Mensaje único sin enumerar usuarios (paridad con el 401 LOGIN real).
    if (usuario !== CUENTA_DEMO.usuario || clave !== CUENTA_DEMO.clave) {
      $err.textContent = "Usuario o clave incorrectos.";
      $("#login-clave").value = "";
      $("#login-clave").focus();
      $("#login-entrar").disabled = false;
      return;
    }
    sessionStorage.setItem(CLAVE_SESION, CUENTA_DEMO.usuario);
    pintarIdentidad();
    toast(`Bienvenido, ${CUENTA_DEMO.usuario} (${CUENTA_DEMO.rol})`, "ok", "siga el Flujo guiado del botón verde");
    location.hash = "#panel";
  };
};

// ═══════════════ VISTA: Panel (instantánea real · GET /v1/panel) ═══════════
VISTAS.panel = () => {
  const p = DATOS.panel.panel;          // KPIs reales del ejercicio 2026
  const ultimos = DATOS.panel.ultimos;  // últimos comprobantes con sello
  const per = DATOS.cierre;             // períodos y pasos del cierre

  // Barras ingresos/gastos (mismo SVG del Core; datos: p.saldo_por_mes).
  const maxMes = Math.max(...p.saldo_por_mes.map((m) => Math.max(m.ingresos, m.gastos)), 1);
  const barras = p.saldo_por_mes.map((m) => {
    const hI = Math.round((m.ingresos / maxMes) * 150);
    const hG = Math.round((m.gastos / maxMes) * 150);
    const x = (parseInt(m.mes, 10) - 1) * 46 + 14;
    const mes = MESES[parseInt(m.mes, 10)] || m.mes;
    return `<g><title>${mes}: ingresos ${fmtC(m.ingresos)} · gastos ${fmtC(m.gastos)} CUP</title>
      <rect x="${x}" y="${160 - hI}" width="14" height="${Math.max(hI, 1)}" rx="3" fill="#0E5E56"></rect>
      <rect x="${x + 17}" y="${160 - hG}" width="14" height="${Math.max(hG, 1)}" rx="3" fill="#C77D2E"></rect>
      <text x="${x + 15}" y="175" text-anchor="middle" font-size="9.5" fill="#4E5D59">${parseInt(m.mes, 10)}</text></g>`;
  }).join("");

  const ABREV = ["", "E", "F", "M", "A", "M", "J", "J", "A", "S", "O", "N", "D"];
  const tira = per.periodos.map((x) => `
    <div class="mes-chip ${x.estado}" title="${MESES[x.mes]}: ${x.estado}">
      <span class="mes-n">${ABREV[x.mes] || x.mes}</span>${x.estado === "abierto" ? "abie." : x.estado === "cerrado" ? "cerr." : "cong."}</div>`).join("");

  const filas = (ultimos || []).map((c) => `
    <tr><td class="codigo">${esc(c.etiqueta)}</td><td>${fmtFecha(c.fecha)}</td>
    <td>${esc(c.descripcion)}</td><td class="num">${fmtC(c.total_debe_cup)}</td>
    <td><span class="chip ${c.estado}">${c.estado}</span></td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis kpis-3">
      <div class="tarjeta"><div class="kpi-valor">${p.comprobantes_periodo}</div>
        <div class="kpi-etiqueta">comprobantes de ${esc(p.periodo_actual)}</div>
        <div class="kpi-pie">${p.comprobantes_anio} en el ejercicio ${esc(p.ejercicio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor positivo">${fmtC(p.utilidad_anio)}</div>
        <div class="kpi-etiqueta">utilidad del ejercicio (CUP)</div>
        <div class="kpi-pie">ingresos ${fmtC(p.ingresos_anio)} · gastos ${fmtC(p.gastos_anio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(p.caja_banco)}</div>
        <div class="kpi-etiqueta">caja y banco (CUP)</div>
        <div class="kpi-pie">por cobrar ${fmtC(p.cuentas_por_cobrar)} · por pagar ${fmtC(p.cuentas_por_cobrar === undefined ? "" : p.cuentas_por_pagar)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(p.ventas_mes)}</div>
        <div class="kpi-etiqueta">ventas de ${esc(p.periodo_actual)} (CUP)</div>
        <div class="kpi-pie">facturas pendientes: ${p.facturas_pendientes} · por cobrar ${fmtC(p.por_cobrar_facturas)}</div></div>
      <div class="tarjeta alerta"><div class="kpi-valor negativo">${p.facturas_vencidas}</div>
        <div class="kpi-etiqueta">facturas vencidas sin cobrar</div>
        <div class="kpi-pie">importe vencido ${fmtC(p.importe_vencido)} CUP · cartera real del submayor</div></div>
      <div class="tarjeta"><div class="kpi-valor positivo">Δ 0,00</div>
        <div class="kpi-etiqueta">cuadre del libro</div>
        <div class="kpi-pie">débitos ${fmtC(p.total_debitos_cup)} = créditos ${fmtC(p.total_creditos_cup)}</div></div>
    </div>
    <div class="rejilla" style="grid-template-columns: 2fr 1fr; margin-top:16px">
      <div class="tarjeta"><h3>Ingresos vs gastos por mes (CUP)</h3>
        <div class="grafico-envoltura"><svg class="grafico-barras" viewBox="0 0 560 190" role="img"
          aria-label="Gráfico de barras: ingresos y gastos de cada mes del ejercicio">${barras}</svg></div>
        <div class="grafico-leyenda"><span><span class="leyenda-punto" style="background:#0E5E56"></span>ingresos</span>
        <span><span class="leyenda-punto" style="background:#C77D2E"></span>gastos</span>
        <span style="margin-left:auto">pase el cursor por cada par de barras</span></div></div>
      <div class="tarjeta"><h3>Estado del sistema</h3>
        <div class="tabla-envoltura"><table><tbody>
        <tr><td>Catálogo firmado</td><td><span class="chip ok">${esc(p.catalogo_version)}</span></td></tr>
        <tr><td>Bitácora encadenada</td><td><span class="chip ok">íntegra · ${p.bitacora_entradas}</span></td></tr>
        <tr><td>Eventos por sincronizar</td><td><span class="chip cerrado">${p.outbox_pendientes} en outbox</span></td></tr>
        </tbody></table></div>
        <h3 style="margin-top:16px">Períodos ${esc(p.ejercicio)}</h3>
        <div class="tira-periodos">${tira}</div></div>
    </div>
    <div class="tarjeta" style="margin-top:16px"><h3>Últimos comprobantes</h3>
      <div class="tabla-envoltura"><table>
      <caption class="sr-only">Últimos comprobantes del libro</caption>
      <thead><tr><th scope="col">Etiqueta</th><th scope="col">Fecha</th><th scope="col">Descripción</th>
        <th scope="col" class="num">Importe CUP</th><th scope="col">Estado</th></tr></thead>
      <tbody>${filas}</tbody></table></div>
      <div class="acciones no-print"><button class="btn secundario" data-ir="comprobantes">Abrir el libro diario completo →</button></div>
      <p class="kpi-pie" style="border:0;padding:8px 0 0;margin:0">
        Cada comprobante del Core lleva sello SHA-256 encadenado; esta tabla es la instantánea real.</p></div>`;
  activarBotonesIr();
};

// ═══════════════ VISTA: Comprobantes (libro diario explorable) ═════════════
VISTAS.comprobantes = () => {
  const comps = DATOS.comprobantes;
  let seleccion = comps[0].id; // el más reciente queda visible de entrada

  const pintarDetalle = () => {
    const c = comps.find((x) => x.id === seleccion);
    const movs = (c.movimientos || []).map((m) => `
      <tr><td class="num">${m.linea}</td><td class="codigo">${esc(m.cuenta)}</td>
      <td>${esc(m.nombre_cuenta)}${m.tercero ? ` <span class="medio">${esc(m.tercero)}</span>` : ""}${m.centro ? ` <span class="medio">${esc(m.centro)}</span>` : ""}</td>
      <td class="num">${m.debito === "0.00" ? "" : fmt(m.debito)}</td>
      <td class="num">${m.credito === "0.00" ? "" : fmt(m.credito)}</td></tr>`).join("");
    const sumD = (c.movimientos || []).reduce((s, m) => s + parseFloat(m.debito_cup), 0);
    const sumH = (c.movimientos || []).reduce((s, m) => s + parseFloat(m.credito_cup), 0);
    $("#comprobante-detalle").innerHTML = `
      <div class="detalle-cabecera">
        <div class="detalle-dato"><span class="etq">Comprobante</span><span class="val">${esc(c.etiqueta)}</span></div>
        <div class="detalle-dato"><span class="etq">Fecha</span><span class="val">${fmtFecha(c.fecha)}</span></div>
        <div class="detalle-dato"><span class="etq">Estado</span><span class="chip ${c.estado}">${c.estado}</span></div>
        <div class="detalle-dato"><span class="etq">Usuario</span><span class="val">${esc(c.usuario)}</span></div>
        <div class="detalle-dato"><span class="etq">Tipo</span><span class="val">${esc(c.tipo)}</span></div>
      </div>
      ${c.contraparte_de ? `<p class="aviso">Generado automáticamente como contrapartida de ${esc(c.contraparte_de)}.</p>` : ""}
      ${c.estado === "borrador" ? `<p class="aviso">Borrador: no toca el libro. Al registrarse recibirá sello y número secuencial.</p>` : ""}
      <div class="tabla-envoltura"><table class="tabla mini">
        <caption class="sr-only">Movimientos de ${esc(c.etiqueta)}</caption>
        <thead><tr><th scope="col">#</th><th scope="col">Cuenta</th><th scope="col">Descripción</th>
          <th scope="col" class="num">Débito</th><th scope="col" class="num">Crédito</th></tr></thead>
        <tbody>${movs}
        <tr class="total"><td colspan="3">Total ${esc(c.moneda)}</td>
          <td class="num">${fmt(sumD.toFixed(2))}</td><td class="num">${fmt(sumH.toFixed(2))}</td></tr>
        <tr class="total"><td colspan="3">Total CUP (tasa aplicada)</td>
          <td class="num">${fmt(c.total_debe_cup)}</td><td class="num">${fmt(sumH.toFixed(2))}</td></tr>
        </tbody></table></div>
      <p class="sello" title="Sello SHA-256 encadenado al anterior: alterar una fila rompe la cadena">
        sello: ${esc(c.sello)}</p>`;
    indicarScroll();
  };

  const filas = comps.map((c) => `
    <tr class="${c.id === seleccion ? "elegida" : ""}" data-comp="${esc(c.id)}">
      <td class="codigo"><button class="enlace" aria-label="Ver comprobante ${esc(c.etiqueta)}">${esc(c.etiqueta)}</button></td>
      <td>${fmtFecha(c.fecha)}</td><td>${esc(c.descripcion)}</td>
      <td>${esc(c.usuario)}</td><td class="num">${fmt(c.total_debe_cup)}</td>
      <td><span class="chip ${c.estado}">${c.estado}</span></td></tr>`).join("");

  const registrados = comps.filter((c) => c.estado === "registrado").length;
  const borradores = comps.filter((c) => c.estado === "borrador").length;

  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${DATOS.panel.panel.comprobantes_anio}</div>
        <div class="kpi-etiqueta">comprobantes en el ejercicio 2026</div>
        <div class="kpi-pie">aquí se muestran los ${comps.length} más recientes</div></div>
      <div class="tarjeta"><div class="kpi-valor">${registrados}</div>
        <div class="kpi-etiqueta">registrados (tocan el libro)</div>
        <div class="kpi-pie">con sello SHA-256 encadenado</div></div>
      <div class="tarjeta"><div class="kpi-valor">${borradores}</div>
        <div class="kpi-etiqueta">borradores en revisión</div>
        <div class="kpi-pie">no generan asiento hasta registrarse</div></div>
    </div>
    <div class="rejilla vista-comprobantes">
      <div class="tarjeta lista-comprobantes"><h3 style="margin-top:0">Libro diario</h3>
        <div class="tabla-envoltura"><table class="tabla">
          <caption class="sr-only">Comprobantes más recientes del libro</caption>
          <thead><tr><th scope="col">Etiqueta</th><th scope="col">Fecha</th><th scope="col">Descripción</th>
            <th scope="col">Usuario</th><th scope="col" class="num">Débitos CUP</th><th scope="col">Estado</th></tr></thead>
          <tbody>${filas}</tbody></table></div>
        <p class="kpi-pie">Pulse una etiqueta para examinar sus movimientos y sello.</p></div>
      <div class="tarjeta" id="comprobante-detalle" aria-live="polite"></div>
    </div>`;

  pintarDetalle();
  $$("tr[data-comp] .enlace").forEach((b) => b.addEventListener("click", (ev) => {
    seleccion = ev.target.closest("tr").dataset.comp;
    $$("tr[data-comp]").forEach((tr) => tr.classList.toggle("elegida", tr.dataset.comp === seleccion));
    pintarDetalle();
  }));
};

// ═══════════════ VISTA: Facturas y cartera (documento + antigüedad) ════════
VISTAS.facturas = () => {
  const facts = DATOS.facturas.facturas;
  const detalles = DATOS.facturaDetalles;
  let filtro = "todas";
  let seleccion = facts.find((f) => detalles[f.id])?.id || null;

  const antig = DATOS.antiguedad;
  const filasAntig = (antig.filas || []).map((f) => `
    <tr><td class="codigo">${esc(f.tercero)}</td><td>${esc(f.nombre)}</td>
    <td class="num">${f.b0 ? fmtC(f.b0) : "—"}</td><td class="num">${f.b31 ? fmtC(f.b31) : "—"}</td>
    <td class="num">${f.b61 ? fmtC(f.b61) : "—"}</td><td class="num">${f.b91 ? fmtC(f.b91) : "—"}</td>
    <td class="num"><strong>${fmtC(f.total)}</strong></td></tr>`).join("");

  const pintarFiltro = () => {
    const visibles = facts.filter((f) => filtro === "todas" || f.tipo === filtro);
    const filas = visibles.map((f) => `
      <tr class="${f.id === seleccion ? "elegida" : ""}" data-fact="${esc(f.id)}">
        <td class="codigo"><button class="enlace" aria-label="Ver factura ${esc(f.etiqueta)}"
          ${detalles[f.id] ? "" : "disabled title='El detalle completo de esta factura vive en el binario; aquí se exhiben cinco documentos representativos'"}>${esc(f.etiqueta)}</button></td>
        <td>${esc(f.nombre_tercero)}</td><td>${fmtFecha(f.fecha)}</td><td>${fmtFecha(f.vence)}</td>
        <td class="num">${fmtC(f.total)}</td><td class="num">${fmtC(f.saldo)}</td>
        <td>${f.vencida ? '<span class="chip vencida">vencida</span>' : `<span class="banda b${f.banda === "0-30" ? "31" : f.banda === "31-60" ? "61" : f.banda === "61-90" ? "91" : "91"}">${esc(f.banda)}</span>`}</td>
        <td><span class="chip ${f.estado}">${f.estado}</span></td></tr>`).join("");
    $("#facturas-cuerpo").innerHTML = filas;
    $$("tr[data-fact] .enlace:not([disabled])").forEach((b) =>
      b.addEventListener("click", (ev) => {
        seleccion = ev.target.closest("tr").dataset.fact;
        pintarDetalle();
        pintarFiltro();
      }));
    indicarScroll();
  };

  const pintarDetalle = () => {
    const f = facts.find((x) => x.id === seleccion);
    const d = detalles[seleccion];
    if (!f || !d) { $("#factura-detalle").innerHTML = `<p class="vacio">Seleccione una factura con enlace activo para ver su documento.</p>`; return; }
    const lineas = (d.lineas || []).map((l) => `
      <tr><td class="num">${l.linea}</td><td class="codigo">${esc(l.producto)}</td>
      <td>${esc(l.descripcion)}</td><td class="num">${l.cantidad}</td>
      <td class="num">${fmtC(l.precio)}</td><td class="num">${fmtC(l.importe)}</td></tr>`).join("");
    const cobros = (d.cobros || []).map((c) => `
      <tr><td>${fmtFecha(c.fecha)}</td><td>${esc(c.medio)}</td><td>${esc(c.usuario)}</td>
      <td class="num">${fmtC(c.importe_cup)}</td>
      <td><span class="chip ok">aplicado</span></td></tr>`).join("");
    $("#factura-detalle").innerHTML = `
      <div class="factura-doc">
        <div class="factura-cab">
          <div><h2>Factura ${f.tipo === "venta" ? "de venta" : "de compra"}</h2>
            <p class="login-nota" style="margin-top:2px">Cafetería El Faro · NIT 41-000-149-2023</p></div>
          <div class="saldo-box"><span class="etq">Número</span><span class="factura-num">${esc(f.etiqueta)}</span></div>
        </div>
        <div class="factura-meta">
          <div><span class="etq">Cliente</span><div class="val">${esc(f.nombre_tercero)} (${esc(f.tercero)})</div></div>
          <div><span class="etq">Fecha</span><div class="val">${fmtFecha(f.fecha)}</div></div>
          <div><span class="etq">Vence</span><div class="val">${fmtFecha(f.vence)} · ${f.condicion === "credito" ? "a crédito" : "de contado"}</div></div>
          <div><span class="etq">Estado</span><div class="val"><span class="chip ${f.estado}">${f.estado}</span>
            ${f.vencida ? '<span class="chip vencida">vencida</span>' : ""}</div></div>
          <div><span class="etq">Concepto</span><div class="val">${esc(f.descripcion)}</div></div>
          <div><span class="etq">Asiento generado</span><div class="val codigo">${esc(d.comprobante_etiqueta || "—")}</div></div>
        </div>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Líneas de la factura ${esc(f.etiqueta)}</caption>
          <thead><tr><th scope="col">#</th><th scope="col">Producto</th><th scope="col">Descripción</th>
            <th scope="col" class="num">Cant.</th><th scope="col" class="num">Precio</th><th scope="col" class="num">Importe</th></tr></thead>
          <tbody>${lineas}
          <tr class="total"><td colspan="5">Total ${esc(f.moneda)}</td><td class="num">${fmtC(f.total)}</td></tr></tbody></table></div>
        <div class="factura-total">
          <div><span class="etq">Cobrado</span><div class="val">${fmtC(f.cobrado)} CUP</div></div>
          <div><span class="etq">Saldo pendiente</span><div class="val" style="color:${f.saldo > 0 ? "var(--error)" : "var(--ok)"}">${fmtC(f.saldo)} CUP</div></div>
          <div class="saldo-box"><span class="etq">Total a pagar</span><span class="grande">${fmtC(f.total)} CUP</span></div>
        </div>
        ${(d.cobros || []).length ? `
        <h3 style="margin-top:16px">Cobros aplicados</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Cobros aplicados a ${esc(f.etiqueta)}</caption>
          <thead><tr><th scope="col">Fecha</th><th scope="col">Medio</th><th scope="col">Usuario</th>
            <th scope="col" class="num">Importe CUP</th><th scope="col">Estado</th></tr></thead>
          <tbody>${cobros}</tbody></table></div>` : ""}
      </div>
      <p class="login-nota">Cada cobro genera su comprobante automático (banco/caja ↔ cliente);
        el asiento de la factura queda enlazado arriba.</p>`;
    indicarScroll();
  };

  const ventas = facts.filter((f) => f.tipo === "venta");
  const compras = facts.filter((f) => f.tipo === "compra");
  const porCobrar = ventas.reduce((s, f) => s + f.saldo, 0);
  const vencidas = ventas.filter((f) => f.vencida);

  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${ventas.length}</div>
        <div class="kpi-etiqueta">facturas de venta en 2026</div>
        <div class="kpi-pie">+ ${compras.length} de compra · submayor por tercero</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(porCobrar)}</div>
        <div class="kpi-etiqueta">por cobrar (CUP)</div>
        <div class="kpi-pie">cartera real del submayor de clientes</div></div>
      <div class="tarjeta alerta"><div class="kpi-valor negativo">${vencidas.length}</div>
        <div class="kpi-etiqueta">vencidas</div>
        <div class="kpi-pie">bandas 31-60, 61-90 y +90 días</div></div>
    </div>
    <div class="tarjeta" style="margin-top:16px"><h3 style="margin-top:0">Matriz de antigüedad de la cartera (CUP)</h3>
      <div class="tabla-envoltura"><table class="tabla mini matriz-bandas">
        <caption class="sr-only">Saldos por cliente y banda de antigüedad</caption>
        <thead><tr><th scope="col">Cliente</th><th scope="col">Nombre</th><th scope="col" class="num">0-30</th>
          <th scope="col" class="num">31-60</th><th scope="col" class="num">61-90</th><th scope="col" class="num">+90</th>
          <th scope="col" class="num">Total</th></tr></thead>
        <tbody>${filasAntig}</tbody></table></div>
      <p class="kpi-pie">Cuadre por moneda verificado contra el submayor (ANT-EDAD). Las bandas se
        recalculan con cada visita: una factura «0-30» sana puede volverse «+90» sin que nadie la toque.</p></div>
    <div class="tarjeta"><h3 style="margin-top:0">Facturación 2026</h3>
      <div class="filtros no-print" role="group" aria-label="Filtrar facturas por tipo">
        <button class="btn mini primario" data-filtro="todas">Todas (${facts.length})</button>
        <button class="btn mini secundario" data-filtro="venta">Ventas (${ventas.length})</button>
        <button class="btn mini secundario" data-filtro="compra">Compras (${compras.length})</button>
      </div>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Facturas del ejercicio</caption>
        <thead><tr><th scope="col">Número</th><th scope="col">Tercero</th><th scope="col">Fecha</th>
          <th scope="col">Vence</th><th scope="col" class="num">Total</th><th scope="col" class="num">Saldo</th>
          <th scope="col">Banda</th><th scope="col">Estado</th></tr></thead>
        <tbody id="facturas-cuerpo"></tbody></table></div></div>
    <div class="tarjeta" id="factura-detalle" aria-live="polite"></div>`;

  pintarDetalle();
  pintarFiltro();
  $$("[data-filtro]").forEach((b) => b.addEventListener("click", () => {
    filtro = b.dataset.filtro;
    $$("[data-filtro]").forEach((x) => {
      x.classList.toggle("primario", x === b);
      x.classList.toggle("secundario", x !== b);
    });
    pintarFiltro();
  }));
};

// ═══════════════ VISTA: Informes financieros (cuatro pestañas) ═════════════
VISTAS.informes = () => {
  const s = DATOS.sumas, r = DATOS.resultados, b = DATOS.balance, f = DATOS.flujoCaja;

  const filasSumas = s.filas.map((x) => `
    <tr><td class="codigo">${esc(x.cuenta)}</td><td>${esc(x.nombre)}</td>
    <td class="num">${x.saldo_inicial_d ? fmtC(x.saldo_inicial_d) : "—"}</td>
    <td class="num">${x.saldo_inicial_a ? fmtC(x.saldo_inicial_a) : "—"}</td>
    <td class="num">${x.debe ? fmtC(x.debe) : "—"}</td><td class="num">${x.haber ? fmtC(x.haber) : "—"}</td>
    <td class="num">${x.saldo_final_d ? fmtC(x.saldo_final_d) : "—"}</td>
    <td class="num">${x.saldo_final_a ? fmtC(x.saldo_final_a) : "—"}</td></tr>`).join("");

  const filaIngresos = r.ingresos.map((x) => `
    <tr><td>${esc(x.nombre)}</td><td class="num">${fmtC(x.importe)}</td></tr>`).join("");
  const filaGastos = r.gastos.map((x) => `
    <tr><td>${esc(x.nombre)}</td><td class="num">${fmtC(x.importe)}</td></tr>`).join("");

  const colActivo = b.activo.map((x) => `
    <tr><td>${esc(x.nombre)}</td><td class="num">${fmtC(x.importe)}</td></tr>`).join("");
  const colPasivo = b.pasivo.map((x) => `
    <tr><td>${esc(x.nombre)}</td><td class="num">${fmtC(x.importe)}</td></tr>`).join("");
  const colPatrimonio = b.patrimonio.map((x) => `
    <tr><td>${esc(x.nombre)}</td><td class="num">${fmtC(x.importe)}</td></tr>`).join("");

  const filasFlujo = f.filas.map((x) => `
    <tr><td>${MESES[x.mes]}</td><td class="num">${fmtC(x.entradas)}</td>
    <td class="num">${fmtC(x.salidas)}</td>
    <td class="num ${x.neto >= 0 ? "positivo" : "negativo"}">${fmtC(x.neto)}</td>
    <td class="num">${fmtC(x.acumulado)}</td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis kpis-4">
      <div class="tarjeta"><div class="kpi-valor">${fmtC(r.utilidad)}</div>
        <div class="kpi-etiqueta">utilidad del ejercicio (CUP)</div>
        <div class="kpi-pie">ingresos ${fmtC(r.total_ingresos)} − gastos ${fmtC(r.total_gastos)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(b.total_activo)}</div>
        <div class="kpi-etiqueta">activo total (CUP)</div>
        <div class="kpi-pie">= pasivo ${fmtC(b.total_pasivo)} + patrimonio ${fmtC(b.total_patrimonio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(f.total_entradas)}</div>
        <div class="kpi-etiqueta">entradas de efectivo (CUP)</div>
        <div class="kpi-pie">neto del año: ${fmt(f.neto)} CUP</div></div>
      <div class="tarjeta"><div class="kpi-valor positivo">✓ cuadra</div>
        <div class="kpi-etiqueta">sumas y saldos</div>
        <div class="kpi-pie">débitos ${fmtC(s.total_debe)} = créditos ${fmtC(s.total_haber)}</div></div>
    </div>
    <div class="tarjeta">
      <div class="pestanas no-print" role="tablist" aria-label="Informes financieros">
        <button role="tab" id="pest-sumas" aria-selected="true" class="pest activa">Sumas y saldos</button>
        <button role="tab" id="pest-resultados" aria-selected="false" class="pest">Resultados</button>
        <button role="tab" id="pest-balance" aria-selected="false" class="pest">Balance general</button>
        <button role="tab" id="pest-flujo" aria-selected="false" class="pest">Flujo de caja</button>
      </div>
      <div id="informe-cuerpo" aria-live="polite"></div>
    </div>`;

  const cuerpo = {
    sumas: () => `
      <div class="tabla-envoltura"><table class="tabla mini">
        <caption class="sr-only">Balance de sumas y saldos del ejercicio 2026</caption>
        <thead><tr><th scope="col">Cuenta</th><th scope="col">Nombre</th>
          <th scope="col" class="num">Saldo ini. D</th><th scope="col" class="num">Saldo ini. A</th>
          <th scope="col" class="num">Debe</th><th scope="col" class="num">Haber</th>
          <th scope="col" class="num">Saldo fin. D</th><th scope="col" class="num">Saldo fin. A</th></tr></thead>
        <tbody>${filasSumas}
        <tr class="total"><td colspan="4">Totales del ejercicio</td>
          <td class="num">${fmtC(s.total_debe)}</td><td class="num">${fmtC(s.total_haber)}</td><td colspan="2"></td></tr>
        </tbody></table></div>
      <p class="kpi-pie">GET /v1/informes/sumas_y_saldos · cuadra=true · formato CSV disponible.</p>`,
    resultados: () => `
      <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(300px,1fr))">
        <div><h3 style="margin-top:0">Ingresos</h3>
          <div class="tabla-envoltura"><table class="tabla mini"><tbody>${filaIngresos}
          <tr class="total"><td>Total ingresos</td><td class="num">${fmtC(r.total_ingresos)}</td></tr></tbody></table></div></div>
        <div><h3 style="margin-top:0">Gastos</h3>
          <div class="tabla-envoltura"><table class="tabla mini"><tbody>${filaGastos}
          <tr class="total"><td>Total gastos</td><td class="num">${fmtC(r.total_gastos)}</td></tr></tbody></table></div></div>
      </div>
      <div class="factura-total" style="margin-top:12px">
        <span class="etq">Resultado del ejercicio 2026</span>
        <span class="grande positivo">Utilidad ${fmtC(r.utilidad)} CUP</span>
      </div>
      <p class="kpi-pie">GET /v1/informes/estado_resultados · al ${fmtFecha(r.hasta)}.</p>`,
    balance: () => `
      <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(300px,1fr))">
        <div><h3 style="margin-top:0">Activo</h3>
          <div class="tabla-envoltura"><table class="tabla mini"><tbody>${colActivo}
          <tr class="total"><td>Total activo</td><td class="num">${fmtC(b.total_activo)}</td></tr></tbody></table></div></div>
        <div><h3 style="margin-top:0">Pasivo y patrimonio</h3>
          <div class="tabla-envoltura"><table class="tabla mini">
          <tbody>${colPasivo}
          <tr class="total"><td>Total pasivo</td><td class="num">${fmtC(b.total_pasivo)}</td></tr>
          ${colPatrimonio}
          <tr class="total"><td>Total patrimonio</td><td class="num">${fmtC(b.total_patrimonio)}</td></tr>
          <tr class="total"><td>Pasivo + patrimonio</td><td class="num">${fmtC(b.total_pasivo + b.total_patrimonio)}</td></tr>
          </tbody></table></div></div>
      </div>
      <p class="kpi-pie">GET /v1/informes/balance_general · al ${fmtFecha(b.hasta)} ·
        activo = pasivo + patrimonio verificado por el Core (409 si no cuadra).</p>`,
    flujo: () => `
      <div class="tabla-envoltura"><table class="tabla mini">
        <caption class="sr-only">Flujo de caja mensual del ejercicio 2026</caption>
        <thead><tr><th scope="col">Mes</th><th scope="col" class="num">Entradas</th>
          <th scope="col" class="num">Salidas</th><th scope="col" class="num">Neto</th>
          <th scope="col" class="num">Acumulado</th></tr></thead>
        <tbody>${filasFlujo}
        <tr class="total"><td>Saldos de cierre</td><td class="num">${fmt(f.total_entradas)}</td>
          <td class="num">${fmt(f.total_salidas)}</td><td class="num">${fmt(f.neto)}</td><td></td></tr>
        </tbody></table></div>
      <p class="kpi-pie">GET /v1/informes/flujo_efectivo · saldo inicial ${fmt(f.saldo_inicial)} CUP.</p>`,
  };

  const activar = (nombre) => {
    $$(".pest").forEach((p) => {
      const activa = p.id === `pest-${nombre}`;
      p.classList.toggle("activa", activa);
      p.setAttribute("aria-selected", String(activa));
    });
    $("#informe-cuerpo").innerHTML = cuerpo[nombre]();
    indicarScroll();
  };
  $$(".pest").forEach((p) => p.addEventListener("click", () => activar(p.id.replace("pest-", ""))));
  activar("sumas");
};

// ═══════════════ VISTA: Inventario (Kardex a costo promedio) ══════════════
VISTAS.inventario = () => {
  const inv = DATOS.inventario;
  const kar = DATOS.kardex;
  const filas = (inv.articulos || []).map((a) => `
    <tr><td class="codigo">${esc(a.codigo)}</td><td>${esc(a.nombre)}</td>
    <td>${esc(a.almacen)}</td><td>${esc(a.unidad)}</td>
    <td class="num">${a.existencia}</td><td class="num">${fmt(a.costo_promedio)}</td>
    <td class="num"><strong>${fmt(a.valor_inventario)}</strong></td></tr>`).join("");
  const movs = (kar.movimientos || []).map((m) => `
    <tr><td>${fmtFecha(m.fecha)}</td><td><span class="chip ${m.tipo === "entrada" ? "ok" : "cerrado"}">${m.tipo}</span></td>
    <td>${esc(m.detalle)}</td><td class="num">${m.cantidad}</td>
    <td class="num">${fmt(m.costo_unitario)}</td><td class="num">${fmt(m.costo_prom_despues)}</td>
    <td class="num">${m.existencia_despues}</td><td class="num"><strong>${fmt(m.importe)}</strong></td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${inv.total_articulos}</div>
        <div class="kpi-etiqueta">artículos en inventario</div>
        <div class="kpi-pie">${(inv.almacenes || []).length} almacén(es) · costo promedio ponderado</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(inv.valor_total)}</div>
        <div class="kpi-etiqueta">valor total (CUP)</div>
        <div class="kpi-pie">existencias valorizadas al costo promedio</div></div>
      <div class="tarjeta"><div class="kpi-valor">${(inv.ajustes_pendientes || []).length}</div>
        <div class="kpi-etiqueta">ajustes pendientes</div><div class="kpi-pie">doble aprobación (RN-10)</div></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Existencias valorizadas</h3>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Artículos en inventario con costo promedio</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Artículo</th><th scope="col">Almacén</th>
          <th scope="col">Unidad</th><th scope="col" class="num">Existencia</th>
          <th scope="col" class="num">Costo promedio</th><th scope="col" class="num">Valor</th></tr></thead>
        <tbody>${filas}</tbody></table></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Kardex ${esc(kar.articulo.codigo)} · ${esc(kar.articulo.nombre)}</h3>
      <p class="login-nota">Kardex de solo anexión con aritmética int64 exacta: cada fila es
        inmutable y recalcula el costo promedio ponderado (INV-STOCK prohíbe saldos negativos).</p>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Movimientos del Kardex de ${esc(kar.articulo.codigo)}</caption>
        <thead><tr><th scope="col">Fecha</th><th scope="col">Tipo</th><th scope="col">Detalle</th>
          <th scope="col" class="num">Cant.</th><th scope="col" class="num">Costo unit.</th>
          <th scope="col" class="num">Costo prom. desp.</th>
          <th scope="col" class="num">Exist. desp.</th><th scope="col" class="num">Importe</th></tr></thead>
        <tbody>${movs}</tbody></table></div>
    </div>`;
};

// ═══════════════ VISTA: Nómina (Ley 149/2022 · dos vistas por rol) ════════
VISTAS.nomina = () => {
  const rep = DATOS.nomina;        // vista del Administrador (agregada)
  const rrhh = DATOS.nominaRRHH;   // vista del rol Nómina (individual)
  const trabs = DATOS.trabajadores.trabajadores;
  const mes = MESES[rep.mes];

  const porConcepto = rep.por_concepto.map((c) => `
    <tr><td class="codigo">${esc(c.codigo)}</td><td>${esc(c.nombre)}</td>
    <td>${c.tipo === "devengo" ? "devengo" : "retención"}</td><td class="num">${fmt(c.importe)}</td></tr>`).join("");
  const NOMBRE_CENTRO = Object.fromEntries(
    (DATOS.centros.centros || []).map((c) => [c.codigo, c.nombre]));
  const porCentro = rep.por_centro.map((c) => `
    <tr><td class="codigo">${esc(c.centro)}</td><td>${esc(NOMBRE_CENTRO[c.centro] || c.centro)}</td><td class="num">${fmt(c.devengado)}</td></tr>`).join("");
  const lineas = (rrhh.lineas || []).map((l) => `
    <tr><td class="codigo">${esc(l.codigo)}</td><td>${esc(l.nombre)}</td><td>${esc(l.centro)}</td>
    <td class="num">${fmt(l.devengado)}</td><td class="num">${fmt(l.retenciones)}</td>
    <td class="num"><strong>${fmt(l.neto)}</strong></td></tr>`).join("");
  const fichas = trabs.map((t) => `
    <tr><td class="codigo">${esc(t.codigo)}</td><td>${esc(t.nombre)}</td><td>${esc(t.ci)}</td>
    <td>${esc(t.cargo)}</td><td>${esc(t.centro)}</td><td class="num">${fmt(t.salario_basico)}</td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis kpis-4">
      <div class="tarjeta"><div class="kpi-valor">${mes} ${rep.anio}</div>
        <div class="kpi-etiqueta">período de nómina</div>
        <div class="kpi-pie">estado: ${rep.estado} (asiento vinculado)</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(rep.total_devengado)}</div>
        <div class="kpi-etiqueta">total devengado (CUP)</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(rep.total_retenciones)}</div>
        <div class="kpi-etiqueta">retenciones (CUP)</div>
        <div class="kpi-pie">neto a pagar: ${fmt(rep.total_neto)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">Ley 149</div>
        <div class="kpi-etiqueta">datos personales</div>
        <div class="kpi-pie">cifrado AES-256-GCM · mínimo necesario</div></div>
    </div>
    <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(280px,1fr))">
      <div class="tarjeta"><h3 style="margin-top:0">Totales por concepto</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Totales por concepto de nómina</caption>
          <thead><tr><th scope="col">Código</th><th scope="col">Concepto</th>
            <th scope="col">Tipo</th><th scope="col" class="num">Importe</th></tr></thead>
          <tbody>${porConcepto}</tbody></table></div></div>
      <div class="tarjeta"><h3 style="margin-top:0">Gasto por centro de costo</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Devengado por centro de costo</caption>
          <thead><tr><th scope="col">Centro</th><th scope="col">Área</th><th scope="col" class="num">Devengado</th></tr></thead>
          <tbody>${porCentro}</tbody></table></div></div>
    </div>

    <div class="aviso-rol">ENMASCARAMIENTO POR ROL · LEY 149/2022 (ESCENARIO REAL)</div>
    <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(300px,1fr))">
      <div class="tarjeta">
        <h3 style="margin-top:0">Lo que ve el rol Nómina (rrhh)</h3>
        <p class="login-nota">Identidad descifrada bajo auditoría: nombre y carnet.
          La API solo la sirve a ese rol (GET /v1/nomina/trabajadores).</p>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Plantilla con identidad descifrada (solo rol Nómina)</caption>
          <thead><tr><th scope="col">Código</th><th scope="col">Trabajador</th><th scope="col">Carnet</th>
            <th scope="col">Cargo</th><th scope="col">Centro</th><th scope="col" class="num">Salario base</th></tr></thead>
          <tbody>${fichas}</tbody></table></div>
        <h3 style="margin-top:16px">Líneas individuales del reporte</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Nómina individual de ${mes} (solo rol Nómina)</caption>
          <thead><tr><th scope="col">Código</th><th scope="col">Trabajador</th><th scope="col">Centro</th>
            <th scope="col" class="num">Devengado</th><th scope="col" class="num">Retenciones</th>
            <th scope="col" class="num">Neto</th></tr></thead>
          <tbody>${lineas}</tbody></table></div>
      </div>
      <div class="tarjeta">
        <h3 style="margin-top:0">Lo que ve esta cuenta (Administrador)</h3>
        <p class="login-nota">Misma consulta, misma respuesta agregada… pero sin líneas
          individuales: la API devolvió <b>detalle_individual=false</b> y el intento de
          listar trabajadores recibió <span class="permiso">403 PERMISO</span> «rol
          Administrador es de solo lectura». Así se cumple el mínimo necesario.</p>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Reporte agregado visible para Administrador</caption>
          <tbody>
          <tr><td>detalle_individual</td><td><span class="chip contrapartido">false</span></td></tr>
          <tr><td>lineas[]</td><td><span class="chip inv">vacía (0 filas)</span></td></tr>
          <tr><td>GET /v1/nomina/trabajadores</td><td><span class="permiso">403 PERMISO</span></td></tr>
          <tr><td>Exportar datos personales</td><td><span class="chip cerrado">auditable · bitácora</span></td></tr>
          </tbody></table></div>
        <p class="login-nota">En el binario real, el descifrado de identidad queda registrado
          en la bitácora de accesos (Ley 149/2022, art. 17: responsabilidad del responsable
          del tratamiento).</p>
      </div>
    </div>`;
};

// ═══════════════ VISTA: Activos fijos (AFT · depreciación mensual) ═════════
VISTAS.activos = () => {
  const d = DATOS.activos;
  const filas = (d.activos || []).map((a) => `
    <tr><td class="codigo">${esc(a.codigo)}</td><td>${esc(a.nombre)}</td><td>${esc(a.tipo)}</td>
    <td>${esc(a.centro)}</td><td class="num">${fmt(a.valor_inicial)}</td>
    <td class="num">${fmt(a.depreciacion_mensual)}</td><td class="num">${fmt(a.dep_acumulada)}</td>
    <td class="num"><strong>${fmt(a.valor_en_libros)}</strong></td>
    <td><span class="chip ${a.estado === "activo" ? "ok" : "cerrado"}">${esc(a.estado)}</span></td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${d.total}</div>
        <div class="kpi-etiqueta">activos fijos en servicio</div>
        <div class="kpi-pie">submayor de solo anexión (AFT)</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(d.valor_en_libros)}</div>
        <div class="kpi-etiqueta">valor en libros (CUP)</div>
        <div class="kpi-pie">original menos depreciación acumulada</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(d.dep_acumulada)}</div>
        <div class="kpi-etiqueta">depreciación acumulada (CUP)</div>
        <div class="kpi-pie">tope al valor original · enlazada al cierre</div></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Submayor de activos fijos</h3>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Activos fijos con depreciación mensual</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Activo</th><th scope="col">Tipo</th>
          <th scope="col">Centro</th><th scope="col" class="num">Valor inicial</th>
          <th scope="col" class="num">Dep. mensual</th><th scope="col" class="num">Dep. acumulada</th>
          <th scope="col" class="num">Valor en libros</th><th scope="col">Estado</th></tr></thead>
        <tbody>${filas}</tbody></table></div>
      <p class="kpi-pie" style="border:0;padding:8px 0 0;margin:0">
        La depreciación se calcula al cierre de cada mes y se contabiliza sola;
        las bajas emiten su comprobante de utilidad o pérdida (INV-AFT).</p></div>`;
};

// ═══════════════ VISTA: Cierre del ejercicio (stepper + bitácora) ══════════
VISTAS.cierre = () => {
  const c = DATOS.cierre;
  const pasos = c.pasos;
  const primerPendiente = pasos.findIndex((p) => p.estado === "pendiente");

  const pasosHTML = pasos.map((p, i) => {
    const clase = i < primerPendiente ? "listo" : i === primerPendiente ? "actual" : "";
    const detalle = {
      checklist: "Los pendientes de abajo deben resolverse primero: borradores y conciliaciones.",
      cerrar_mes: "Diciembre es el último mes abierto; el resto ya cerró con su depreciación.",
      cancelacion: "Las cuentas de resultados se cancelan contra la utilidad del ejercicio.",
      estados: "Balance general y estado de resultados según NCIF, ya listos en Informes.",
      congelar: "El ejercicio queda de solo lectura: la historia ya no cambia (solo anexión).",
    }[p.nombre] || "";
    return `<div class="paso ${clase}">
      <div class="paso-numero" aria-hidden="true">${i < primerPendiente ? "✓" : i + 1}</div>
      <div class="paso-cuerpo">
        <div class="paso-titulo">${esc(p.titulo)}</div>
        <div class="paso-detalle">${esc(detalle)}</div>
      </div>
      <span class="chip ${p.estado === "hecho" ? "ok" : p.estado === "pendiente" && i === primerPendiente ? "cerrado" : "borrador"}">${p.estado === "pendiente" && i === primerPendiente ? "siguiente" : p.estado}</span>
    </div>`;
  }).join("");

  const pendientes = (c.pendientes || []).map((p) => `
    <div class="pendiente"><span>${esc(p.detalle)}</span>
    <span class="chip ${p.tipo === "borrador" ? "borrador" : "contrapartido"}">${p.tipo === "borrador" ? "borrador" : "conciliación"}</span></div>`).join("");

  const ABREV = ["", "E", "F", "M", "A", "M", "J", "J", "A", "S", "O", "N", "D"];
  const tira = c.periodos.map((x) => `
    <div class="mes-chip ${x.estado}" title="${MESES[x.mes]}: ${x.estado}">
      <span class="mes-n">${ABREV[x.mes] || x.mes}</span>${x.estado === "abierto" ? "abie." : x.estado === "cerrado" ? "cerr." : "cong."}</div>`).join("");

  const bit = DATOS.bitacora;
  const bitFilas = bit.entradas.map((e) => `
    <tr><td class="num">${e.entrada}</td><td>${fmtFecha(e.momento.slice(0, 10))}</td>
    <td>${esc(e.usuario)}</td><td>${esc(e.accion)}</td><td>${esc(e.agregado)}</td>
    <td class="codigo">${esc(e.hash_previo)}→${esc(e.hash)}</td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${c.meses_cerrados}/12</div>
        <div class="kpi-etiqueta">meses cerrados en 2026</div>
        <div class="kpi-pie">cada cierre depreció AFT y contabilizó nómina</div></div>
      <div class="tarjeta"><div class="kpi-valor">${(c.pendientes || []).length}</div>
        <div class="kpi-etiqueta">pendientes reales del checklist</div>
        <div class="kpi-pie">borradores y conciliaciones sin clasificar</div></div>
      <div class="tarjeta"><div class="kpi-valor">${bit.total}</div>
        <div class="kpi-etiqueta">entradas en la bitácora</div>
        <div class="kpi-pie">cadena SHA-256 íntegra y verificada</div></div>
    </div>
    <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(340px,1fr))">
      <div class="tarjeta"><h3 style="margin-top:0">Cinco pasos del cierre</h3>
        <div class="stepper">${pasosHTML}</div></div>
      <div class="tarjeta"><h3 style="margin-top:0">Checklist pendiente</h3>
        ${pendientes || '<p class="vacio">Sin pendientes: listo para cerrar.</p>'}
        <h3 style="margin-top:16px">Períodos del ejercicio</h3>
        <div class="tira-periodos">${tira}</div>
        <p class="kpi-pie">El Core no deja cerrar un mes con pendientes: prevención de errores (N5).</p></div>
    </div>
    <div class="tarjeta"><h3 style="margin-top:0">Bitácora encadenada (últimas ${bit.entradas.length} de ${bit.total})</h3>
      <div class="tabla-envoltura"><table class="tabla mini">
        <caption class="sr-only">Últimas entradas de la bitácora encadenada</caption>
        <thead><tr><th scope="col" class="num">#</th><th scope="col">Fecha</th><th scope="col">Usuario</th>
          <th scope="col">Acción</th><th scope="col">Agregado</th><th scope="col">Cadena hash</th></tr></thead>
        <tbody>${bitFilas}</tbody></table></div>
      <p class="kpi-pie">GET /v1/bitacora · cada entrada sella la anterior: borrar o editar
        cualquiera rompe la verificación (BIT-INTEG).</p></div>`;
};

// ── Botones data-ir (navegación interna de las vistas) ─────────────────────
function activarBotonesIr() {
  $$("[data-ir]").forEach((b) => {
    if (b.dataset.armando) return;
    b.dataset.armando = "1";
    b.addEventListener("click", () => { location.hash = `#${b.dataset.ir}`; });
  });
}

// ── Arranque ────────────────────────────────────────────────────────────────
pintarIdentidad();
pintarBotonTareas();
enrutador();
