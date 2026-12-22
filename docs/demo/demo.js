/* ═══════════════════════════════════════════════════════════════════════════
   Balanza · Lógica del demo estático (docs/demo/demo.js).
   Réplica del comportamiento de la UI real (web/app.js) reducida al alcance
   del demo público: autenticación local de la cuenta documentada
   (admin / Admin1234!, README §Escenario), enrutador por hash, cuatro
   vistas alimentadas por la instantánea real de datos-demo.js, toasts
   accesibles y cierre de sesión. Sin red, sin dependencias, sin marcos:
   el mismo JavaScript artesanal del Core (ADR-001, stack congelado).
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
// Cuenta de demostración sembrada por el Core v0.2.1 (semilla idempotente).
// En el binario real esta cuenta entra igual (sin cambio obligatorio) pero
// con sesión firmada HMAC, cookie HttpOnly y CSRF; aquí se comprueba en
// local porque no hay servidor (el demo es estático por definición).
const CUENTA_DEMO = { usuario: "admin", clave: "Admin1234!", rol: "Administrador" };
const CLAVE_SESION = "balanza-demo-sesion"; // sessionStorage: muere con la pestaña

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
  pintarIdentidad();
  toast("Sesión de la demo cerrada", "ok");
  location.hash = "#login";
}
$("#btn-salir").onclick = salir;

// ── Enrutador por hash (mismo contrato que el Core) ────────────────────────
const TITULOS = {
  login: "Iniciar sesión", panel: "Panel", inventario: "Inventario",
  nomina: "Nómina · Ley 149/2022", activos: "Activos fijos",
};
const VISTAS = {};

function enrutador() {
  const vista = (location.hash || "#login").slice(1).split("?")[0] || "login";
  // Guardas: sin sesión solo se ve el login; con sesión el login redirige.
  if (!sesionActiva() && vista !== "login") { location.hash = "#login"; return; }
  if (sesionActiva() && vista === "login") { location.hash = "#panel"; return; }
  const fn = VISTAS[vista] || VISTAS.login;
  $("#titulo-vista").textContent = TITULOS[vista] || "Balanza";
  $$("#nav a[data-vista]").forEach((a) =>
    a.classList.toggle("activo", a.dataset.vista === vista));
  fn();
  indicarScroll();
}
window.addEventListener("hashchange", enrutador);

// ═══════════════ VISTA: Login (réplica del Core + credenciales del demo) ═══
VISTAS.login = () => {
  $("#vista").innerHTML = `
    <div class="tarjeta login-tarjeta">
      <div class="login-marca" aria-hidden="true">⚖</div>
      <h2 style="margin:0">Iniciar sesión</h2>
      <p style="color:var(--tinta-suave);margin:.3rem 0 1.2rem">Balanza · núcleo contable de la unidad</p>
      <form id="form-login" novalidate>
        <label class="campo">
          <span>Usuario</span>
          <input id="login-usuario" name="usuario" autocomplete="username" required
                 autocapitalize="none" spellcheck="false" inputmode="text">
        </label>
        <label class="campo">
          <span>Clave</span>
          <input id="login-clave" name="clave" type="password" autocomplete="current-password" required>
        </label>
        <p class="login-error" id="login-error" role="alert" aria-live="polite"></p>
        <button class="btn primario btn-block" type="submit" id="login-entrar">Entrar</button>
      </form>
      <p class="login-nota">Demo estática sin servidor — cuenta: <b>admin</b> · clave: <b>Admin1234!</b>.
        El binario real añade 6 usuarios por rol (clave inicial Balanza*2026 con cambio
        obligatorio), sesiones firmadas, CSRF y bloqueo anti fuerza bruta.</p>
    </div>`;
  const $err = $("#login-error");
  setTimeout(() => $("#login-usuario").focus(), 50);
  $("#form-login").onsubmit = (ev) => {
    ev.preventDefault();
    $err.textContent = "";
    const usuario = $("#login-usuario").value.trim();
    const clave = $("#login-clave").value;
    if (!usuario || !clave) { $err.textContent = "Indique usuario y clave."; return; }
    $("#login-entrar").disabled = true;
    // Autenticación local del demo: misma cuenta que siembra el Core v0.2.1.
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
    toast(`Bienvenido, ${CUENTA_DEMO.usuario} (${CUENTA_DEMO.rol})`, "ok");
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
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${p.comprobantes_periodo}</div>
        <div class="kpi-etiqueta">comprobantes de ${esc(p.periodo_actual)}</div>
        <div class="kpi-pie">${p.comprobantes_anio} en el ejercicio ${esc(p.ejercicio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor positivo">${fmtC(p.utilidad_anio)}</div>
        <div class="kpi-etiqueta">utilidad del ejercicio (CUP)</div>
        <div class="kpi-pie">ingresos ${fmtC(p.ingresos_anio)} · gastos ${fmtC(p.gastos_anio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmtC(p.caja_banco)}</div>
        <div class="kpi-etiqueta">caja y banco (CUP)</div>
        <div class="kpi-pie">por cobrar ${fmtC(p.cuentas_por_cobrar)} · por pagar ${fmtC(p.cuentas_por_pagar)}</div></div>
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
      <thead><tr><th>Etiqueta</th><th>Fecha</th><th>Descripción</th><th class="num">Importe CUP</th><th>Estado</th></tr></thead>
      <tbody>${filas}</tbody></table></div>
      <p class="kpi-pie" style="border:0;padding:8px 0 0;margin:0">
        Cada comprobante del Core lleva sello SHA-256 encadenado; esta tabla es la instantánea real.</p></div>`;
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
    <div class="rejilla kpis">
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

// ── Arranque ────────────────────────────────────────────────────────────────
pintarIdentidad();
enrutador();
