/* Balanza · Lógica de la UI (SPA sin dependencias, offline-first).
   Convenciones:
   - Los importes llegan como texto "92200.00" (centavos normalizados por la API)
     y se muestran en formato cubano: 92 200,00.
   - Toda validación en vivo pasa por el Core (misma verdad que el registro):
     prevención de errores (Nielsen 5), no solo detección. */

// ═══════════════ Utilidades ═══════════════

const $ = (sel, raiz = document) => raiz.querySelector(sel);
const $$ = (sel, raiz = document) => [...raiz.querySelectorAll(sel)];

// Sesión real (Bloque A.1): identidad y CSRF del Core; la cookie HttpOnly
// viaja sola (mismo origen). Sin sesión válida no hay identidad.
let SESION = null; // { usuario, rol, csrf, expira }
let EJERCICIO_ID = "";
let CATALOGO = { cuentas: [], terceros: [], centros: [] };

async function api(ruta, opciones = {}) {
  const metodo = (opciones.method || "GET").toUpperCase();
  const cabeceras = {
    "Content-Type": "application/json",
    ...(metodo !== "GET" && SESION?.csrf ? { "X-CSRF": SESION.csrf } : {}),
    ...(opciones.headers || {}),
  };
  const resp = await fetch(ruta, { ...opciones, method: metodo, headers: cabeceras });
  const texto = await resp.text();
  let cuerpo = {};
  try { cuerpo = texto ? JSON.parse(texto) : {}; } catch { cuerpo = { crudo: texto }; }
  if (!resp.ok) {
    const err = new Error(cuerpo.mensaje || `HTTP ${resp.status}`);
    err.estado = resp.status;
    err.codigo = cuerpo.error || "ERROR";
    err.ayuda = cuerpo.ayuda || "";
    err.cuerpo = cuerpo;
    // Sesión perdida o clave inicial pendiente: salida guiada, no callejón (N9).
    if (err.estado === 401 && !location.hash.startsWith("#login")) {
      SESION = null;
      pintarIdentidad();
      location.hash = "#login";
    } else if (err.codigo === "CLAVE_INICIAL" && !location.hash.startsWith("#cambioclave")) {
      location.hash = "#cambioclave";
    }
    throw err;
  }
  return cuerpo;
}

// "92200.00" -> "922,00" con separador de miles de espacio (formato es-CU).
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
  return String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
// fmtC: centavos (entero que llega del Core) -> texto con 2 decimales.
function fmtC(cent) { return fmt((cent / 100).toFixed(2)); }

const MESES = ["", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"];
const TIPOS = { operaciones: "Operaciones", cierre: "Cierre", contrapartida: "Contrapartida", apertura: "Apertura", ajuste: "Ajuste" };

// ═══════════════ Toasts y modal ═══════════════

function toast(mensaje, tipo = "", detalle = "") {
  const el = document.createElement("div");
  el.className = `toast ${tipo}`;
  el.innerHTML = esc(mensaje) + (detalle ? `<span class="inv">${esc(detalle)}</span>` : "");
  $("#toasts").appendChild(el);
  setTimeout(() => el.remove(), detalle ? 7000 : 4200);
}

// Modal accesible (WCAG 2.4.3/2.1.2): foco inicial, trampa de Tab, Esc cierra,
// el fondo queda aria-hidden y el foco vuelve al botón que lo abrió.
let focoPrevio = null;
function abrirModal(titulo, cuerpoHTML, alAceptar, textoAceptar = "Aceptar") {
  focoPrevio = document.activeElement;
  $("#modal-titulo").textContent = titulo;
  $("#modal-cuerpo").innerHTML = cuerpoHTML;
  $("#modal-aceptar").textContent = textoAceptar;
  $("#modal").classList.remove("oculto");
  document.body.style.overflow = "hidden";
  $(".app").setAttribute("aria-hidden", "true");
  const primerControl = $("#modal-cuerpo input, #modal-cuerpo select, #modal-cuerpo textarea");
  (primerControl || $("#modal-aceptar")).focus();
  $("#modal-aceptar").onclick = async () => {
    try { await alAceptar(); cerrarModal(); } catch (e) { toast(e.message, "error", e.codigo); }
  };
}
function cerrarModal() {
  $("#modal").classList.add("oculto");
  document.body.style.overflow = "";
  $(".app").removeAttribute("aria-hidden");
  if (focoPrevio && focoPrevio.focus) focoPrevio.focus();
}
$("#modal-cancelar").onclick = cerrarModal;
// Clic fuera del diálogo (el fondo es el propio #modal con clase .modal-fondo)
$("#modal").addEventListener("click", (e) => { if (e.target.id === "modal") cerrarModal(); });
document.addEventListener("keydown", (e) => {
  if (!$("#modal").classList.contains("oculto")) {
    if (e.key === "Escape") { e.preventDefault(); cerrarModal(); }
    if (e.key === "Tab") {
      // trampa de foco dentro del diálogo (WCAG 2.1.2)
      const focos = $$('#modal button, #modal input, #modal select, #modal textarea, #modal a[href]').filter((el) => !el.disabled);
      if (!focos.length) return;
      const primero = focos[0], ultimo = focos[focos.length - 1];
      if (e.shiftKey && document.activeElement === primero) { e.preventDefault(); ultimo.focus(); }
      else if (!e.shiftKey && document.activeElement === ultimo) { e.preventDefault(); primero.focus(); }
    }
    return;
  }
  // Drawer: Esc cierra el menú en móvil
  if (e.key === "Escape" && $("#sidebar").classList.contains("abierto")) cerrarMenu();
});

// ═══════════════ Drawer de navegación móvil (≤900px) ═══════════════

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
$$("#nav a").forEach((a) => a.addEventListener("click", cerrarMenu));

// ═══════════════ Carga inicial ═══════════════

// pintarIdentidad — chip de usuario/rol activo en la cabecera (Bloque A.4).
function pintarIdentidad() {
  const caja = $("#identidad-usuario");
  if (!caja) return;
  if (!SESION) { caja.hidden = true; return; }
  caja.hidden = false;
  $("#id-nombre").textContent = SESION.usuario;
  $("#id-rol").textContent = SESION.rol;
  $(".identidad-avatar", caja).textContent = (SESION.usuario[0] || "?").toUpperCase();
}

async function iniciar() {
  const salud = await api("/v1/salud");
  $("#version-core").textContent = `Core v${salud.version} · Go + SQLite WAL`;
  // Sesión: la cookie HttpOnly viaja sola; aquí solo se recupera la
  // identidad y el token CSRF de la sesión activa.
  try {
    SESION = await api("/v1/auth/sesion");
    pintarIdentidad();
    if (SESION.debe_cambiar_clave) { location.hash = "#cambioclave"; return; }
  } catch {
    SESION = null;
    pintarIdentidad();
    location.hash = "#login";
    window.addEventListener("hashchange", enrutador);
    enrutador();
    return;
  }
  await cargarCatalogos();
  window.addEventListener("hashchange", enrutador);
  enrutador();
}

// cargarCatalogos — maestros de la sesión autenticada.
async function cargarCatalogos() {
  const [ejercicios, cuentas, terceros, centros] = await Promise.all([
    api("/v1/ejercicios"), api("/v1/cuentas"), api("/v1/terceros"), api("/v1/centros"),
  ]);
  $("#selector-ejercicio").innerHTML = ejercicios.ejercicios
    .map((e) => `<option value="${e.id}" ${e.anio === 2026 ? "selected" : ""}>${e.anio} (${e.estado})</option>`).join("");
  EJERCICIO_ID = $("#selector-ejercicio").value || ejercicios.ejercicios[0]?.id;
  CATALOGO = { cuentas: cuentas.cuentas, terceros: terceros.terceros, centros: centros.centros };
  $("#selector-ejercicio").onchange = (e) => { EJERCICIO_ID = e.target.value; enrutador(); };
}

// cerrarSesion — logout real: revoca en el servidor y limpia la identidad.
async function cerrarSesion() {
  try { await api("/v1/auth/logout", { method: "POST" }); } catch { /* la sesión pudo expirar */ }
  SESION = null;
  pintarIdentidad();
  toast("Sesión cerrada. Hasta pronto.", "ok");
  location.hash = "#login";
  enrutador();
}

// ═══════════════ Delegación de eventos (CSP: sin handlers inline) ═══════════════
// El Core sirve Content-Security-Policy "script-src 'self'", que BLOQUEA los
// atributos onclick del HTML generado. Toda la navegación usa data-ir y las
// acciones concretas data-accion / data-ajuste, resueltas aquí una sola vez.
document.addEventListener("click", (e) => {
  const ir = e.target.closest("button[data-ir], a[data-ir]");
  if (ir) { location.hash = ir.dataset.ir; return; }
  const accion = e.target.closest('[data-accion="imprimir"]');
  if (accion) { window.print(); return; }
  const ajuste = e.target.closest("button[data-ajuste]");
  if (ajuste) { aprobarAjusteInv(ajuste.dataset.ajuste); }
});

// ═══════════════ Enrutador ═══════════════

const TITULOS = {
  panel: "Panel", comprobantes: "Comprobantes", nuevo: "Nuevo comprobante", detalle: "Comprobante",
  cuentas: "Plan de cuentas", mayor: "Mayor", informes: "Informes", cierre: "Cierre guiado",
  tasas: "Tasas de cambio", sync: "Sincronización", respaldo: "Respaldo", bitacora: "Bitácora",
  validador: "Validador BDD en vivo", ayuda: "Ayuda",
  facturas: "Facturas", factura: "Factura", nuevafactura: "Nueva factura",
  cobros: "Cobros y pagos", finanzas: "Finanzas",
  login: "Iniciar sesión", cambioclave: "Cambiar clave",
  activos: "Activos fijos", nuevoactivo: "Nuevo activo fijo", activo: "Activo fijo",
  inventario: "Inventario y kardex", articulo: "Ficha de kardex",
  nomina: "Nómina",
};

// VISTAS_PUBLICAS — sin sesión activa (login) o tolerantes (cambioclave ya
// con sesión). Todo lo demás exige sesión válida (Bloque A.1).
const VISTAS_PUBLICAS = new Set(["login"]);

async function enrutador() {
  const hash = location.hash.replace("#", "") || "panel";
  const [vista, arg] = hash.split("/");
  if (!SESION && !VISTAS_PUBLICAS.has(vista)) {
    location.hash = "#login";
    return;
  }
  // v0.2.2 · escena de vidrio: login y cambio de clave ocupan pantalla
  // completa (sidebar y barra ocultos por estilos.css, capa Vidrio).
  document.body.classList.toggle("en-login", vista === "login" || vista === "cambioclave");
  $$("#nav a").forEach((a) => a.classList.toggle("activo", a.dataset.vista === vista));
  $("#titulo-vista").textContent = TITULOS[vista] || "Balanza";
  const vistaFn = VISTAS[vista] || VISTAS.panel;
  // Estado de carga visible (N1): esqueleto mientras llega la respuesta del Core.
  $("#cargando").hidden = false;
  $("#vista").setAttribute("aria-busy", "true");
  try {
    await vistaFn(arg);
  } catch (e) {
    // Estado de error con salida de rescate (N9): nunca un callejón sin salida.
    const es404 = e.estado === 404;
    $("#vista").innerHTML = `
      <div class="tarjeta error-bloque" role="alert">
        <h3>${es404 ? "No encontramos ese registro" : "No se pudo cargar la vista"}</h3>
        <p class="codigo-error">${esc(e.codigo || "")} ${esc(e.message)}</p>
        ${e.ayuda ? `<p style="color:var(--tinta-suave)">${esc(e.ayuda)}</p>` : ""}
        <div class="acciones" style="justify-content:center">
          <button class="btn secundario" data-ir="${vista.startsWith("factura") ? "facturas" : vista.startsWith("detalle") ? "comprobantes" : "panel"}">
            ← Volver a ${vista.startsWith("factura") ? "facturas" : vista.startsWith("detalle") ? "comprobantes" : "el panel"}</button>
          <button class="btn primario" data-ir="ayuda">Abrir la Ayuda</button>
        </div>
      </div>`;
  } finally {
    $("#cargando").hidden = true;
    $("#vista").removeAttribute("aria-busy");
    indicarScroll();
  }
}

// indicarScroll: señal visual de que una tabla es más ancha que la pantalla
// (affordance de deslizamiento; se retira al llegar al final).
function indicarScroll() {
  $$(".tabla-envoltura").forEach((el) => {
    el.querySelector(".pista-scroll")?.remove();
    if (el.scrollWidth <= el.clientWidth + 4) {
      el.removeAttribute("tabindex"); // no desliza: fuera del orden de tabulación
      el.removeAttribute("role");
      el.removeAttribute("aria-label");
      return;
    }
    // WCAG 2.1.1 (scrollable-region-focusable): acceso por teclado a la
    // región deslizable, etiquetada por su propio caption.
    el.tabIndex = 0;
    el.setAttribute("role", "region");
    const tituloTabla = el.querySelector("caption")?.textContent?.trim();
    el.setAttribute("aria-label", tituloTabla ? tituloTabla + " (desliza con las flechas)" : "tabla desplazable");
    const pista = document.createElement("div");
    pista.className = "pista-scroll";
    pista.innerHTML = '<span class="pista-texto">→ desliza</span>';
    pista.setAttribute("aria-hidden", "true");
    el.appendChild(pista);
    const alFinal = () => pista.classList.toggle("fin", el.scrollLeft + el.clientWidth >= el.scrollWidth - 6);
    el.onscroll = alFinal;
    alFinal();
  });
}

const VISTAS = {};


// ═══════════════ VISTA: Login (Bloque A.4 · WCAG 2.2 AA · capa Vidrio v0.2.2) ═══════════════

// escenaLogin — fondo con veladura + orbes de luz (una sola vez por vista).
function escenaLogin() {
  return `
    <div class="login-escena" aria-hidden="true">
      <div class="login-fondo"></div>
      <div class="login-veladura"></div>
      <div class="login-orbe o1"></div>
      <div class="login-orbe o2"></div>
      <div class="login-orbe o3"></div>
    </div>`;
}

VISTAS.login = async () => {
  $("#vista").innerHTML = `
    ${escenaLogin()}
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
          <p class="login-lema">El libro queda firmado en esta instalación: cada
            comprobante sellado, cada sesión con caducidad.</p>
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
          <p class="login-nota">Sesión firmada con cookie HttpOnly · 5 intentos fallidos
            bloquean la cuenta 15 minutos · clave guardada con argon2id.</p>
        </div>
        <p class="login-pie">Balanza · binario único Go + SQLite WAL · opera sin red</p>
      </div>
    </div>`;
  const $err = $("#login-error");
  setTimeout(() => $("#login-usuario").focus(), 50);
  // Mostrar/ocultar la clave (controlado, accesible: aria-pressed).
  $("#ver-clave").onclick = () => {
    const $c = $("#login-clave"), $b = $("#ver-clave");
    const visible = $c.type === "password";
    $c.type = visible ? "text" : "password";
    $b.setAttribute("aria-pressed", String(visible));
    $b.setAttribute("aria-label", visible ? "Ocultar la clave" : "Mostrar la clave");
    $c.focus();
  };
  $("#form-login").onsubmit = async (ev) => {
    ev.preventDefault();
    $err.textContent = "";
    const usuario = $("#login-usuario").value.trim();
    const clave = $("#login-clave").value;
    if (!usuario || !clave) { $err.textContent = "Indique usuario y clave."; return; }
    $("#login-entrar").disabled = true;
    try {
      const resp = await fetch("/v1/auth/login", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ usuario, clave }),
      });
      const cuerpo = await resp.json().catch(() => ({}));
      if (!resp.ok) throw new Error(cuerpo.mensaje || `HTTP ${resp.status}`);
      SESION = { usuario: cuerpo.usuario, rol: cuerpo.rol, csrf: cuerpo.csrf, expira: cuerpo.expira, debe_cambiar_clave: cuerpo.debe_cambiar_clave };
      pintarIdentidad();
      toast(`Bienvenido, ${cuerpo.usuario} (${cuerpo.rol})`, "ok");
      if (cuerpo.debe_cambiar_clave) { location.hash = "#cambioclave"; return; }
      await cargarCatalogos();
      location.hash = "#panel";
      enrutador();
    } catch (e) {
      $err.textContent = e.message;
      $("#login-clave").value = "";
      $("#login-clave").focus();
    } finally {
      $("#login-entrar").disabled = false;
    }
  };
};

// ═══════════════ VISTA: Cambiar clave (cambio obligatorio inicial) ═══════════════

VISTAS.cambioclave = async () => {
  if (!SESION) { location.hash = "#login"; return; }
  const obligatorio = SESION.debe_cambiar_clave;
  $("#vista").innerHTML = `
    ${escenaLogin()}
    <div class="login-envoltura">
      <div class="login-columna">
        <div class="login-tarjeta">
          <div class="login-marca-fila">
            <div class="login-marca" aria-hidden="true">🔐</div>
            <div>
              <div class="titulo">Seguridad de la clave</div>
              <div class="subtitulo">cambio protegido con argon2id</div>
            </div>
          </div>
          <h2>Cambiar clave</h2>
          <p class="login-lema">${
            obligatorio
            ? "Es su primer inicio de sesión: establezca una clave propia para continuar."
            : "Elija una clave distinta de la actual (mínimo 10 caracteres)."}</p>
          <form id="form-clave" novalidate>
            <label class="campo"><span>Clave actual</span>
              <input id="clave-actual" type="password" autocomplete="current-password" required></label>
            <label class="campo"><span>Clave nueva</span>
              <span class="clave-envoltura">
                <input id="clave-nueva" type="password" autocomplete="new-password" minlength="10" required
                       aria-describedby="clave-ayuda" placeholder="mínimo 10 caracteres">
                <button class="btn-ver-clave" type="button" id="ver-clave-nueva" aria-label="Mostrar la clave nueva"
                        aria-pressed="false" title="Mostrar u ocultar la clave nueva">👁</button>
              </span></label>
            <p class="login-nota" id="clave-ayuda">Mínimo 10 caracteres, distinta de la actual. Se guarda con argon2id.</p>
            <label class="campo"><span>Repita la clave nueva</span>
              <input id="clave-nueva2" type="password" autocomplete="new-password" required></label>
            <p class="login-error" id="clave-error" role="alert" aria-live="polite"></p>
            <button class="btn btn-block" type="submit" id="clave-guardar">Guardar clave</button>
          </form>
        </div>
        <p class="login-pie">${obligatorio ? "Cambio obligatorio en el primer arranque de cada cuenta" : "Puede cambiar su clave cuando lo necesite"}</p>
      </div>
    </div>`;
  const $err = $("#clave-error");
  setTimeout(() => $("#clave-actual").focus(), 50);
  $("#ver-clave-nueva").onclick = () => {
    const $c = $("#clave-nueva"), $b = $("#ver-clave-nueva");
    const visible = $c.type === "password";
    $c.type = visible ? "text" : "password";
    $b.setAttribute("aria-pressed", String(visible));
    $b.setAttribute("aria-label", visible ? "Ocultar la clave nueva" : "Mostrar la clave nueva");
  };
  $("#form-clave").onsubmit = async (ev) => {
    ev.preventDefault();
    $err.textContent = "";
    const actual = $("#clave-actual").value, nueva = $("#clave-nueva").value, repite = $("#clave-nueva2").value;
    if (nueva.length < 10) { $err.textContent = "La clave nueva debe tener al menos 10 caracteres."; return; }
    if (nueva !== repite) { $err.textContent = "Las dos claves nuevas no coinciden."; return; }
    try {
      await api("/v1/auth/cambiar-clave", { method: "POST", body: JSON.stringify({ actual, nueva }) });
      SESION.debe_cambiar_clave = false;
      toast("Clave actualizada con argon2id.", "ok");
      if (obligatorio) { await cargarCatalogos(); }
      location.hash = "#panel";
      enrutador();
    } catch (e) {
      $err.textContent = e.message;
    }
  };
};

// ═══════════════ VISTA: Activos fijos (#activos) ═══════════════

VISTAS.activos = async () => {
  const [{ activos, total, valor_en_libros, dep_acumulada }] = await Promise.all([api("/v1/activos")]);
  const filas = (activos || []).map((a) => `
    <tr>
      <td class="codigo"><button class="enlace" aria-label="Ver activo ${esc(a.codigo)}" data-ir="activo/${esc(a.id)}">${esc(a.codigo)}</button></td>
      <td>${esc(a.nombre)}</td><td>${esc(a.tipo)}</td><td>${esc(a.centro || "—")}</td>
      <td class="num">${fmt(a.valor_inicial)}</td>
      <td class="num">${fmt(a.dep_acumulada)}</td>
      <td class="num"><strong>${fmt(a.valor_en_libros)}</strong></td>
      <td>${a.estado === "vigente" ? `<span class="chip registrado">vigente</span>` : `<span class="chip contrapartido">baja</span>`}</td>
    </tr>`).join("");
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${total}</div><div class="kpi-etiqueta">activos en el submayor</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(valor_en_libros)}</div><div class="kpi-etiqueta">valor en libros (CUP)</div>
        <div class="kpi-pie">solo activos vigentes</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(dep_acumulada)}</div><div class="kpi-etiqueta">depreciación acumulada (CUP)</div></div>
    </div>
    <div class="tarjeta">
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Submayor de activos fijos tangibles</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Nombre</th><th scope="col">Tipo</th><th scope="col">Centro</th>
          <th scope="col" class="num">Valor original</th><th scope="col" class="num">Dep. acumulada</th>
          <th scope="col" class="num">Valor en libros</th><th scope="col">Estado</th></tr></thead>
        <tbody>${filas || '<tr><td colspan="8">Sin activos todavía.</td></tr>'}</tbody>
      </table></div>
      <div class="acciones" style="margin-top:12px">
        <button class="btn primario" data-ir="nuevoactivo">+ Registrar alta de activo</button>
      </div>
    </div>`;
};

// ═══════════════ VISTA: Nuevo activo (#nuevoactivo) ═══════════════

VISTAS.nuevoactivo = async () => {
  const cuentasAFT = CATALOGO.cuentas.filter((c) => c.clase === 2 && c.imputable);
  const centrosOpts = CATALOGO.centros.map((c) => `<option value="${esc(c.codigo)}">${esc(c.nombre)}</option>`).join("");
  const cuentaOpts = (filtro) => cuentasAFT
    .filter((c) => (filtro ? c.codigo.startsWith(filtro) : true))
    .map((c) => `<option value="${esc(c.codigo)}">${esc(c.codigo)} · ${esc(c.nombre)}</option>`).join("");
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <h3 style="margin-top:0">Alta de activo fijo tangible</h3>
      <p style="color:var(--tinta-suave)">La depreciación inicia el <b>mes siguiente</b> al alta y la cuota queda
        congelada (valor original ÷ vida útil). Todo se registra en una sola transacción: libro + submayor.</p>
      <form id="form-activo" novalidate>
        <div class="rejilla form-rejilla">
          <label class="campo"><span>Código físico *</span>
            <input id="na-codigo" placeholder="EQ-005" required></label>
          <label class="campo"><span>Nombre *</span>
            <input id="na-nombre" placeholder="Cocina industrial de 6 quemadores" required></label>
          <label class="campo"><span>Tipo *</span>
            <select id="na-tipo" required>
              <option value="Equipos">Equipos</option><option value="Edificaciones">Edificaciones</option>
              <option value="Mobiliario">Mobiliario</option><option value="Equipos de cómputo">Equipos de cómputo</option>
              <option value="Vehículos">Vehículos</option></select></label>
          <label class="campo"><span>Centro de costo</span><select id="na-centro">${centrosOpts}</select></label>
          <label class="campo"><span>Valor original (CUP) *</span>
            <input id="na-valor" inputmode="decimal" placeholder="12000.00" required></label>
          <label class="campo"><span>Vida útil (meses) *</span>
            <input id="na-vida" inputmode="numeric" placeholder="60" required></label>
          <label class="campo"><span>Fecha del alta *</span>
            <input id="na-fecha" type="date" value="${new Date().toISOString().slice(0, 10)}" required></label>
          <label class="campo"><span>Origen</span>
            <select id="na-origen"><option value="compra">Compra (pago por caja/banco)</option>
              <option value="aportacion">Aportación de socios</option></select></label>
          <label class="campo" id="na-campo-medio"><span>Medio de pago</span>
            <select id="na-medio"><option value="banco_cup">Banco BPA CUP</option><option value="caja_cup">Caja CUP</option></select></label>
        </div>
        <fieldset style="margin:14px 0;border:1px solid var(--borde);border-radius:10px;padding:12px">
          <legend style="padding:0 6px;font-size:12px;color:var(--tinta-suave)">Mapa contable (catálogo firmado)</legend>
          <div class="rejilla form-rejilla">
            <label class="campo"><span>Cuenta del activo *</span><select id="na-cuenta">${cuentaOpts("21")}</select></label>
            <label class="campo"><span>Dep. acumulada *</span><select id="na-depacum">${cuentaOpts("22")}</select></label>
            <label class="campo"><span>Gasto por depreciación *</span>
              <select id="na-gasto">${CATALOGO.cuentas.filter((c) => c.codigo === "61500000").map((c) => `<option value="${esc(c.codigo)}">${esc(c.codigo)} · ${esc(c.nombre)}</option>`).join("")}</select></label>
          </div>
        </fieldset>
        <div id="na-prevista" class="previa-asiento" aria-live="polite"></div>
        <p class="login-error" id="na-error" role="alert"></p>
        <div class="acciones">
          <button type="button" class="btn secundario" data-ir="activos">Cancelar</button>
          <button type="submit" class="btn primario" id="na-registrar">Registrar alta</button>
        </div>
      </form>
    </div>`;
  const previa = () => {
    const valor = $("#na-valor").value || "0";
    $("#na-prevista").innerHTML = `
      <table class="tabla mini"><caption class="sr-only">Asiento previsto del alta</caption>
        <thead><tr><th scope="col">Cuenta</th><th scope="col">Debe</th><th scope="col">Haber</th></tr></thead>
        <tbody>
          <tr><td>${esc($("#na-cuenta").selectedOptions[0]?.textContent || "—")}</td><td class="num">${fmt(valor)}</td><td></td></tr>
          <tr><td>${esc($("#na-origen").value === "compra"
            ? $("#na-medio").selectedOptions[0]?.textContent : "31100000 · Capital social")}</td><td></td><td class="num">${fmt(valor)}</td></tr>
        </tbody></table>
      <p class="login-nota">Cuota mensual prevista: ${fmt(((parseFloat(String(valor).replace(",", ".")) || 0) / (parseInt($("#na-vida").value, 10) || 1)).toFixed(2))} CUP</p>`;
  };
  ["na-valor", "na-vida", "na-origen", "na-medio", "na-cuenta"].forEach((id) => $("#" + id).addEventListener("input", previa));
  $("#na-origen").addEventListener("change", () => { $("#na-campo-medio").style.display = $("#na-origen").value === "compra" ? "" : "none"; });
  previa();
  $("#form-activo").onsubmit = async (ev) => {
    ev.preventDefault();
    $("#na-error").textContent = "";
    try {
      const resp = await api("/v1/activos", { method: "POST", body: JSON.stringify({
        codigo: $("#na-codigo").value.trim(), nombre: $("#na-nombre").value.trim(),
        tipo: $("#na-tipo").value, centro: $("#na-centro").value,
        valor: $("#na-valor").value.trim(), vida_util_meses: parseInt($("#na-vida").value, 10),
        fecha: $("#na-fecha").value, origen: $("#na-origen").value, medio: $("#na-medio").value,
        cuenta_activo: $("#na-cuenta").value, cuenta_dep_acumulada: $("#na-depacum").value,
        cuenta_gasto: $("#na-gasto").value,
      }) });
      toast(`Alta ${resp.activo.codigo} registrada · asiento ${resp.comprobante_etiqueta}`, "ok");
      location.hash = `activo/${resp.activo.id}`;
    } catch (e) {
      $("#na-error").textContent = `${e.message}${e.ayuda ? " — " + e.ayuda : ""}`;
    }
  };
};

// ═══════════════ VISTA: Detalle de activo (#activo/:id) ═══════════════

VISTAS.activo = async (id) => {
  const { activo: a, movimientos } = await api(`/v1/activos/${id}`);
  const filas = (movimientos || []).map((m) => `
    <tr><td>${fmtFecha(m.fecha)}</td><td>${esc(m.tipo)}</td>
      <td>${esc(m.centro_origen || "—")} → ${esc(m.centro_destino || "—")}</td>
      <td class="num">${m.importe ? fmt(m.importe) : "—"}</td>
      <td class="num">${fmt(m.dep_acumulada)}</td>
      <td>${esc(m.detalle)}</td>
      <td>${m.comprobante ? `<button class="enlace" data-ir="detalle/${esc(m.comprobante_id)}">${esc(m.comprobante)}</button>` : "—"}</td>
    </tr>`).join("");
  const esVigente = a.estado === "vigente";
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${esc(a.codigo)}</div>
        <div class="kpi-etiqueta">${esc(a.nombre)}</div><div class="kpi-pie">${esc(a.tipo)} · alta ${fmtFecha(a.alta_fecha)}${a.fecha_baja ? ` · baja ${fmtFecha(a.fecha_baja)}` : ""}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(a.valor_inicial)}</div><div class="kpi-etiqueta">valor original (CUP)</div>
        <div class="kpi-pie">vida útil ${a.vida_util_meses} meses · cuota ${fmt(a.depreciacion_mensual)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(a.valor_en_libros)}</div><div class="kpi-etiqueta">valor en libros (CUP)</div>
        <div class="kpi-pie">depreciación acumulada ${fmt(a.dep_acumulada)}</div></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Submayor del activo (solo anexión)</h3>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Movimientos del activo ${esc(a.codigo)}</caption>
        <thead><tr><th scope="col">Fecha</th><th scope="col">Movimiento</th><th scope="col">Centros</th>
          <th scope="col" class="num">Importe</th><th scope="col" class="num">Dep. acumulada</th>
          <th scope="col">Detalle</th><th scope="col">Asiento</th></tr></thead>
        <tbody>${filas || '<tr><td colspan="7">Sin movimientos.</td></tr>'}</tbody>
      </table></div>
      ${esVigente ? `
      <div class="acciones" style="margin-top:12px">
        <button class="btn secundario" id="btn-trasladar">Traslado interno</button>
        <button class="btn peligro" id="btn-baja">Registrar baja</button>
      </div>` : `<p class="login-nota">Activo dado de baja: fuera de los cálculos de depreciación; su historia queda íntegra.</p>`}
    </div>`;
  if (esVigente) {
    $("#btn-trasladar").onclick = () => abrirModal("Traslado interno", `
      <p class="login-nota">Mueve el activo entre centros de costo. No toca el libro: el centro es análisis del gasto.</p>
      <label class="campo"><span>Centro de destino</span>
        <select id="tr-destino">${CATALOGO.centros.filter((c) => c.codigo !== a.centro).map((c) => `<option value="${esc(c.codigo)}">${esc(c.nombre)}</option>`).join("")}</select></label>
      <label class="campo"><span>Motivo</span><input id="tr-motivo" placeholder="remodelación del área"></label>`,
      async () => {
        await api(`/v1/activos/${a.id}/traslado`, { method: "POST", body: JSON.stringify({
          centro_destino: $("#tr-destino").value, fecha: new Date().toISOString().slice(0, 10),
          motivo: $("#tr-motivo").value || "traslado interno" }) });
        toast("Traslado registrado en el submayor.", "ok");
        enrutador();
      }, "Trasladar");
    $("#btn-baja").onclick = () => abrirModal("Baja de activo", `
      <p class="login-nota">Genera el comprobante de baja (dep. acumulada + pérdida/ganancia) y detiene la
        depreciación futura. Requiere acta de aprobación.</p>
      <label class="campo"><span>Número de acta *</span><input id="bj-acta" placeholder="ACTA-07/2026"></label>
      <label class="campo"><span>Valor de rescate (CUP)</span><input id="bj-rescate" inputmode="decimal" value="0.00"></label>
      <label class="campo"><span>Motivo</span><input id="bj-motivo" placeholder="obsoleto / averiado / venta"></label>`,
      async () => {
        const resp = await api(`/v1/activos/${a.id}/baja`, { method: "POST", body: JSON.stringify({
          fecha: new Date().toISOString().slice(0, 10), valor_rescate: $("#bj-rescate").value.trim() || "0.00",
          acta: $("#bj-acta").value.trim(), motivo: $("#bj-motivo").value || "baja del activo" }) });
        toast(`Baja registrada · comprobante ${resp.comprobante}`, "ok", `pérdida ${resp.perdida} · ganancia ${resp.ganancia}`);
        enrutador();
      }, "Dar de baja");
  }
};

// ═══════════════ VISTA: Panel ═══════════════

VISTAS.panel = async () => {
  const { panel: p, ultimos: ultimosDTO, bitacora_integra } = await api(`/v1/panel?ejercicio=${EJERCICIO_ID}`);
  const maxMes = Math.max(...p.saldo_por_mes.map((m) => Math.max(m.ingresos, m.gastos)), 1);
  const barras = p.saldo_por_mes.map((m) => {
    const hI = Math.round((m.ingresos / maxMes) * 150);
    const hG = Math.round((m.gastos / maxMes) * 150);
    const x = (parseInt(m.mes, 10) - 1) * 46 + 14;
    const mes = MESES[parseInt(m.mes, 10)] || m.mes;
    return `<g><title>${mes}: ingresos ${fmt((m.ingresos / 100).toFixed(2))} · gastos ${fmt((m.gastos / 100).toFixed(2))} CUP</title>
      <rect x="${x}" y="${160 - hI}" width="14" height="${Math.max(hI, 1)}" rx="3" fill="#0E5E56"></rect>
      <rect x="${x + 17}" y="${160 - hG}" width="14" height="${Math.max(hG, 1)}" rx="3" fill="#C77D2E"></rect>
      <text x="${x + 15}" y="175" text-anchor="middle" font-size="9.5" fill="#4E5D59">${parseInt(m.mes, 10)}</text></g>`;
  }).join("");

  const periodos = await api(`/v1/ejercicios/${EJERCICIO_ID}/cierre`);
  const ABREV = ["", "E", "F", "M", "A", "M", "J", "J", "A", "S", "O", "N", "D"];
  const tira = periodos.periodos.map((per) => `
    <div class="mes-chip ${per.estado}" title="${MESES[per.mes]}: ${per.estado}">
      <span class="mes-n">${ABREV[per.mes] || per.mes}</span>${per.estado === "abierto" ? "abie." : per.estado === "cerrado" ? "cerr." : "cong."}</div>`).join("");

  const ultimos = (ultimosDTO || []).map((c) => `
    <tr><td class="codigo"><button class="enlace" aria-label="Ver comprobante ${esc(c.etiqueta)}" data-ir="detalle/${c.id}">${esc(c.etiqueta)}</button></td><td>${fmtFecha(c.fecha)}</td>
    <td>${esc(c.descripcion)}</td><td class="num">${fmt(c.total_debe_cup)}</td>
    <td><span class="chip ${c.estado}">${c.estado}</span></td></tr>`).join("");

  $("#vista").innerHTML = `
    <div class="rejilla kpis kpis-3">
      <div class="tarjeta"><div class="kpi-valor">${p.comprobantes_periodo}</div>
        <div class="kpi-etiqueta">comprobantes de ${esc(p.periodo_actual)}</div>
        <div class="kpi-pie">${p.comprobantes_anio} en el ejercicio ${esc(p.ejercicio)}</div></div>
      <div class="tarjeta"><div class="kpi-valor ${p.utilidad_anio >= 0 ? "positivo" : "negativo"}">${fmt((p.utilidad_anio / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">utilidad del ejercicio (CUP)</div>
        <div class="kpi-pie">ingresos ${fmt((p.ingresos_anio / 100).toFixed(2))} · gastos ${fmt((p.gastos_anio / 100).toFixed(2))}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt((p.caja_banco / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">caja y banco (CUP)</div>
        <div class="kpi-pie">por cobrar ${fmt((p.cuentas_por_cobrar / 100).toFixed(2))} · por pagar ${fmt((p.cuentas_por_pagar / 100).toFixed(2))}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt((p.ventas_mes / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">ventas de ${esc(p.periodo_actual)} (CUP)</div>
        <div class="kpi-pie">facturas pendientes: ${p.facturas_pendientes} · por cobrar ${fmt((p.por_cobrar_facturas / 100).toFixed(2))} CUP</div></div>
      <div class="tarjeta ${p.facturas_vencidas ? "alerta" : ""}"><div class="kpi-valor ${p.facturas_vencidas ? "negativo" : "positivo"}">${p.facturas_vencidas}</div>
        <div class="kpi-etiqueta">facturas vencidas sin cobrar</div>
        <div class="kpi-pie">importe vencido ${fmt((p.importe_vencido / 100).toFixed(2))} CUP · <a class="enlace" href="#finanzas">ver cartera</a></div></div>
      <div class="tarjeta"><div class="kpi-valor ${p.descuadre === 0 ? "positivo" : "negativo"}">${p.descuadre === 0 ? "Δ 0,00" : fmt((p.descuadre / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">cuadre del libro</div>
        <div class="kpi-pie">débitos ${fmt((p.total_debitos_cup / 100).toFixed(2))} = créditos ${fmt((p.total_creditos_cup / 100).toFixed(2))}</div></div>
    </div>
    <div class="rejilla" style="grid-template-columns: 2fr 1fr; margin-top:16px">
      <div class="tarjeta"><h3>Ingresos vs gastos por mes (CUP)</h3>
        <div class="grafico-envoltura"><svg class="grafico-barras" viewBox="0 0 560 190" role="img" aria-label="Gráfico de barras: ingresos y gastos de cada mes del ejercicio">${barras}</svg></div>
        <div class="grafico-leyenda"><span><span class="leyenda-punto" style="background:#0E5E56"></span>ingresos</span>
        <span><span class="leyenda-punto" style="background:#C77D2E"></span>gastos</span>
        <span style="margin-left:auto">pase el cursor por cada par de barras</span></div></div>
      <div class="tarjeta"><h3>Estado del sistema</h3>
        <div class="tabla-envoltura"><table><tbody>
        <tr><td>Catálogo firmado</td><td><span class="chip ok">${esc(p.catalogo_version)}</span></td></tr>
        <tr><td>Bitácora encadenada</td><td><span class="chip ${bitacora_integra ? "ok" : "contrapartido"}">${bitacora_integra ? "íntegra" : "¡alterada!"} · ${p.bitacora_entradas}</span></td></tr>
        <tr><td>Eventos por sincronizar</td><td><a class="enlace" href="#sync"><span class="chip ${p.outbox_pendientes ? "cerrado" : "ok"}">${p.outbox_pendientes} en outbox</span></a></td></tr>
        </tbody></table></div>
        <h3 style="margin-top:16px">Períodos ${esc(p.ejercicio)}</h3>
        <div class="tira-periodos">${tira}</div></div>
    </div>
    <div class="tarjeta" style="margin-top:16px"><h3>Últimos comprobantes</h3>
      <div class="tabla-envoltura"><table>
      <thead><tr><th>Etiqueta</th><th>Fecha</th><th>Descripción</th><th class="num">Importe CUP</th><th>Estado</th></tr></thead>
      <tbody>${ultimos || '<tr><td colspan="5" class="vacio">Sin comprobantes</td></tr>'}</tbody></table></div>
      <p class="kpi-pie" style="border:0;padding:8px 0 0;margin:0"><a class="enlace" href="#comprobantes">Ver todos los comprobantes →</a></p></div>`;
};

// ═══════════════ VISTA: Comprobantes ═══════════════

VISTAS.comprobantes = async () => {
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="fila-campos">
        <div class="campo"><label for="f-desde">Desde</label><input type="date" id="f-desde" value="2026-01-01"></div>
        <div class="campo"><label for="f-hasta">Hasta</label><input type="date" id="f-hasta" value="2026-12-31"></div>
        <div class="campo"><label for="f-tipo">Tipo</label><select id="f-tipo"><option value="">Todos</option>
          ${Object.entries(TIPOS).map(([k, v]) => `<option value="${k}">${v}</option>`).join("")}</select></div>
        <div class="campo"><label for="f-estado">Estado</label><select id="f-estado"><option value="">Todos</option>
          <option value="registrado">Registrado</option><option value="borrador">Borrador</option>
          <option value="contrapartido">Contrapartido</option></select></div>
        <div class="campo" style="justify-content:flex-end"><button class="btn primario" id="f-buscar">Buscar</button></div>
      </div>
      <div class="tabla-envoltura" id="tabla-cbtes"></div>
    </div>`;
  const cargar = async () => {
    const q = new URLSearchParams({ desde: $("#f-desde").value, hasta: $("#f-hasta").value, tipo: $("#f-tipo").value, estado: $("#f-estado").value });
    const { comprobantes } = await api(`/v1/comprobantes?${q}`);
    $("#tabla-cbtes").innerHTML = `<table>
      <thead><tr><th>Etiqueta</th><th>Fecha</th><th>Descripción</th><th class="num">Debe CUP</th><th class="num">Haber CUP</th><th>Estado</th><th></th></tr></thead>
      <tbody>${comprobantes.map((c) => `
        <tr><td class="codigo">${esc(c.etiqueta)}</td><td>${fmtFecha(c.fecha)}</td><td>${esc(c.descripcion)}</td>
        <td class="num">${fmt(c.total_debe_cup)}</td><td class="num">${fmt(c.total_haber_cup)}</td>
        <td><span class="chip ${c.estado}">${c.estado}</span></td>
        <td><button class="enlace" aria-label="Ver comprobante ${esc(c.etiqueta)}" data-ir="detalle/${c.id}">ver</button></td></tr>`).join("")
        || '<tr><td colspan="7" class="vacio">Sin resultados</td></tr>'}</tbody></table>`;
  };
  $("#f-buscar").onclick = cargar;
  await cargar();
};

// ═══════════════ VISTA: Detalle de comprobante ═══════════════

VISTAS.detalle = async (id) => {
  const { comprobante: c, extra } = await api(`/v1/comprobantes/${id}`);
  const movs = c.movimientos.map((m) => `
    <tr><td class="codigo">${esc(m.cuenta)}</td><td>${esc(m.nombre_cuenta)}</td>
    <td>${esc(m.tercero || "—")}</td><td>${esc(m.centro || "—")}</td><td>${m.moneda}</td>
    <td class="num">${m.debito !== "0.00" ? fmt(m.debito) : ""}</td>
    <td class="num">${m.credito !== "0.00" ? fmt(m.credito) : ""}</td>
    <td class="tasa-linea">${m.moneda !== "CUP" ? `× ${fmt(m.tasa)} → ${fmt(m.debito !== "0.00" ? m.debito_cup : m.credito_cup)} CUP` : ""}</td></tr>`).join("");
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="detalle-cabecera">
        <div class="detalle-dato"><div class="etq">Etiqueta</div><div class="val codigo">${esc(c.etiqueta)}</div></div>
        <div class="detalle-dato"><div class="etq">Tipo</div><div class="val">${TIPOS[c.tipo] || c.tipo}</div></div>
        <div class="detalle-dato"><div class="etq">Fecha</div><div class="val">${fmtFecha(c.fecha)}</div></div>
        <div class="detalle-dato"><div class="etq">Estado</div><div class="val"><span class="chip ${c.estado}">${c.estado}</span></div></div>
        <div class="detalle-dato"><div class="etq">Usuario</div><div class="val">${esc(c.usuario)}</div></div>
        ${c.contraparte_de ? `<div class="detalle-dato"><div class="etq">Contrapartida de</div><div class="val">${esc(extra.contrapartida_de_etiqueta || c.contraparte_de.slice(0, 8))}</div></div>` : ""}
      </div>
      ${c.descripcion ? `<p style="margin:0 0 12px">${esc(c.descripcion)}</p>` : ""}
      <div class="tabla-envoltura"><table>
        <thead><tr><th>Cuenta</th><th>Nombre</th><th>Tercero</th><th>Centro</th><th>Moneda</th>
        <th class="num">Débito</th><th class="num">Crédito</th><th>Equivalente</th></tr></thead>
        <tbody>${movs}</tbody>
        <tbody><tr class="total"><td colspan="5">TOTALES (CUP)</td>
        <td class="num">${fmt(c.total_debe_cup)}</td><td class="num">${fmt(c.total_haber_cup)}</td><td></td></tr></tbody>
      </table></div>
      ${c.sello ? `<p class="sello" style="margin-top:12px">Sello SHA-256: ${esc(c.sello)}</p>` : '<p class="aviso" style="margin-top:12px">Borrador: sin correlativo ni sello hasta registrarse.</p>'}
      <div class="acciones">
        ${c.estado === "borrador" ? `
          <button class="btn primario" id="btn-registrar-borrador">Registrar (valida invariantes)</button>
          <button class="btn peligro" id="btn-descartar">Descartar borrador</button>` : ""}
        ${c.estado === "registrado" ? `<button class="btn secundario" id="btn-contrapartida">Emitir contrapartida…</button>` : ""}
        <button class="btn secundario" data-accion="imprimir">Imprimir</button>
      </div>
    </div>`;
  if (c.estado === "borrador") {
    $("#btn-registrar-borrador").onclick = async () => {
      try {
        await api(`/v1/comprobantes/${c.id}/registrar`, { method: "POST" });
        toast("Comprobante registrado con correlativo y sello", "ok");
        enrutador();
      } catch (e) { toast(e.message, "error", e.codigo); }
    };
    $("#btn-descartar").onclick = () => abrirModal("Descartar borrador",
      "<p>El borrador saldrá del sistema. Los comprobantes <b>registrados</b> nunca se borran: el libro es de solo anexión (ADR-004).</p>",
      async () => {
        await api(`/v1/comprobantes/${c.id}`, { method: "DELETE" });
        toast("Borrador descartado", "ok");
        location.hash = "comprobantes";
      }, "Descartar");
  }
  if (c.estado === "registrado") {
    $("#btn-contrapartida").onclick = () => abrirModal("Emitir contrapartida",
      `<p>Se generará un comprobante que <b>invierte</b> débitos y créditos de ${esc(c.etiqueta)}. El original queda marcado como <span class="chip contrapartido">contrapartido</span> y enlazado por bitácora.</p>
       <div class="campo"><label for="ct-motivo">Motivo (queda auditable)</label><input id="ct-motivo" placeholder="p. ej., tercero incorrecto"></div>`,
      async () => {
        const motivo = $("#ct-motivo").value.trim();
        if (!motivo) throw new Error("Escriba el motivo");
        const nuevo = await api(`/v1/comprobantes/${c.id}/contrapartida`, { method: "POST", body: JSON.stringify({ motivo }) });
        toast(`Contrapartida ${nuevo.etiqueta} emitida`, "ok");
        location.hash = `detalle/${nuevo.id}`;
      }, "Emitir contrapartida");
  }
};

// ═══════════════ VISTA: Editor de comprobante ═══════════════

function nuevaLinea() {
  return { cuenta: "", tercero: "", centro: "", moneda: "CUP", debito: "", credito: "" };
}
let LINEAS = [nuevaLinea(), nuevaLinea()];

VISTAS.nuevo = async () => {
  LINEAS = [nuevaLinea(), nuevaLinea()];
  $("#vista").innerHTML = `
    <div class="aviso">Atajos: <span class="tecla">Ctrl</span>+<span class="tecla">Enter</span> registra · <span class="tecla">Ctrl</span>+<span class="tecla">D</span> guarda borrador. El botón Registrar se activa solo cuando el cuadre es exacto: el sistema le impide registrar un asiento descuadrado.
    <button class="btn mini secundario btn-destructivo-zona" data-ir="ayuda">Guía completa</button></div>
    <div class="tarjeta">
      <div class="fila-campos">
        <div class="campo" style="max-width:180px"><label for="e-tipo">Tipo</label>
          <select id="e-tipo">${Object.entries(TIPOS).map(([k, v]) => `<option value="${k}" ${k === "operaciones" ? "selected" : ""}>${v}</option>`).join("")}</select></div>
        <div class="campo" style="max-width:170px"><label for="e-fecha">Fecha contable</label><input type="date" id="e-fecha" value="${new Date().toISOString().slice(0, 10)}"></div>
        <div class="campo"><label for="e-desc">Descripción</label><input id="e-desc" placeholder="Concepto del comprobante"></div>
        <div class="campo" style="max-width:130px"><label for="e-moneda">Moneda de referencia</label>
          <select id="e-moneda"><option>CUP</option><option>USD</option><option>MLC</option></select></div>
      </div>
      <datalist id="dl-cuentas">${CATALOGO.cuentas.filter((c) => c.imputable).map((c) => `<option value="${c.codigo}">${esc(c.nombre)}</option>`).join("")}</datalist>
      <datalist id="dl-terceros">${CATALOGO.terceros.map((t) => `<option value="${t.codigo}">${esc(t.nombre)}</option>`).join("")}</datalist>
      <datalist id="dl-centros">${CATALOGO.centros.map((c) => `<option value="${c.codigo}">${esc(c.nombre)}</option>`).join("")}</datalist>
      <div class="editor-lineas tabla-envoltura"><table id="tabla-lineas">
        <thead><tr><th style="width:130px">Cuenta</th><th>Tercero</th><th style="width:90px">Centro</th>
        <th style="width:90px">Moneda</th><th class="num" style="width:120px">Débito</th><th class="num" style="width:120px">Crédito</th><th style="width:34px"></th></tr></thead>
        <tbody id="cuerpo-lineas"></tbody>
      </table></div>
      <div class="pie-cuadre">
        <div class="totales">
          <div><span class="etq">Σ Débitos CUP</span><span id="t-debe">0,00</span></div>
          <div><span class="etq">Σ Créditos CUP</span><span id="t-haber">0,00</span></div>
          <div><span class="etq">Diferencia</span><span id="t-delta">0,00</span></div>
        </div>
        <div id="estado-cuadre" class="estado-cuadre neutro">Sin líneas</div>
      </div>
      <div id="diagnostico" style="margin-top:10px"></div>
      <div class="acciones">
        <button class="btn primario" id="btn-registrar" disabled title="Agregue al menos dos movimientos con cuadre exacto">Registrar comprobante</button>
        <button class="btn secundario" id="btn-borrador">Guardar como borrador</button>
        <button class="btn secundario" id="btn-limpiar">Limpiar</button>
      </div>
    </div>`;
  $("#btn-limpiar").onclick = () => { VISTAS.nuevo(); };
  $("#btn-registrar").onclick = () => enviar(false);
  $("#btn-borrador").onclick = () => enviar(true);
  document.onkeydown = (e) => {
    if (!location.hash.includes("nuevo")) return;
    if (e.ctrlKey && e.key === "Enter") { e.preventDefault(); enviar(false); }
    if (e.ctrlKey && e.key.toLowerCase() === "d") { e.preventDefault(); enviar(true); }
  };
  pintarLineas();
};

function pintarLineas() {
  const cuentasMap = Object.fromEntries(CATALOGO.cuentas.map((c) => [c.codigo, c]));
  $("#cuerpo-lineas").innerHTML = LINEAS.map((l, i) => {
    const cta = cuentasMap[l.cuenta];
    return `<tr data-i="${i}">
      <td><input list="dl-cuentas" value="${esc(l.cuenta)}" data-campo="cuenta" placeholder="código"
        ${cta && !cta.imputable ? 'class="invalido" title="cuenta no imputable (nivel grupo)"' : ""}></td>
      <td><input list="dl-terceros" value="${esc(l.tercero)}" data-campo="tercero"
        ${cta && cta.exige_tercero && !l.tercero ? 'placeholder="obligatorio"' : ""}></td>
      <td><input list="dl-centros" value="${esc(l.centro)}" data-campo="centro" style="max-width:80px"
        ${cta && cta.exige_centro && !l.centro ? 'placeholder="obligatorio"' : ""}></td>
      <td><select data-campo="moneda">${["CUP", "USD", "MLC"].map((m) => `<option ${m === l.moneda ? "selected" : ""}>${m}</option>`).join("")}</select></td>
      <td><input value="${esc(l.debito)}" data-campo="debito" placeholder="0,00" style="text-align:right" ${l.credito ? "disabled" : ""}></td>
      <td><input value="${esc(l.credito)}" data-campo="credito" placeholder="0,00" style="text-align:right" ${l.debito ? "disabled" : ""}></td>
      <td><button class="enlace" data-borra="${i}" title="Quitar línea">✕</button></td></tr>
      <tr><td colspan="7" class="tasa-linea" id="nota-linea-${i}"></td></tr>`;
  }).join("") + `<tr><td colspan="7"><button class="enlace" id="btn-agregar">+ agregar línea</button></td></tr>`;

  $$("#cuerpo-lineas input, #cuerpo-lineas select").forEach((inp) => {
    inp.oninput = (e) => {
      const i = +e.target.closest("tr").dataset.i;
      const campo = e.target.dataset.campo;
      LINEAS[i][campo] = e.target.value;
      if (campo === "debito" && e.target.value) LINEAS[i].credito = "";
      if (campo === "credito" && e.target.value) LINEAS[i].debito = "";
      if (campo === "cuenta" || campo === "debito" || campo === "credito") {
        // repinta solo la fila para no perder el foco
        refrescarNota(i);
        if (campo === "cuenta") pintarLineas(), enfocar(i, "cuenta");
      }
      validarEnVivo();
    };
    inp.onchange = () => validarEnVivo();
  });
  $$("#cuerpo-lineas [data-borra]").forEach((b) => {
    b.onclick = () => { LINEAS.splice(+b.dataset.borra, 1); if (LINEAS.length < 2) LINEAS.push(nuevaLinea()); pintarLineas(); validarEnVivo(); };
  });
  $("#btn-agregar").onclick = () => { LINEAS.push(nuevaLinea()); pintarLineas(); };
  const btnReg = $("#btn-registrar");
  if (btnReg) btnReg.disabled = true; // sincrónico: nunca habilitado sin validar
  validarEnVivo();
}

function enfocar(i, campo) {
  const inp = $(`#cuerpo-lineas tr[data-i="${i}"] input[data-campo="${campo}"]`);
  if (inp) inp.focus();
}

function refrescarNota(i) {
  const l = LINEAS[i];
  const el = $(`#nota-linea-${i}`);
  if (!el) return;
  const cta = CATALOGO.cuentas.find((c) => c.codigo === l.cuenta);
  if (!cta) { el.textContent = ""; return; }
  const notas = [];
  if (!cta.imputable) notas.push("cuenta de grupo: use una imputable (nivel hoja)");
  if (cta.exige_tercero && !l.tercero) notas.push("exige tercero");
  if (cta.exige_centro && !l.centro) notas.push("exige centro de costo");
  el.textContent = cta ? `${cta.nombre} · naturaleza ${cta.naturaleza}${notas.length ? " · " + notas.join(" · ") : ""}` : "";
}

let temporizador = null;
function validarEnVivo() {
  clearTimeout(temporizador);
  temporizador = setTimeout(async () => {
    if (!$("#t-debe") || !$("#estado-cuadre")) return; // la vista cambió: descartar
    // Totales locales inmediatos (feedback instantáneo, Norman).
    let d = 0, h = 0;
    const entradas = LINEAS.filter((l) => l.cuenta);
    for (const l of entradas) {
      d += parseFloat((l.debito || "0").replace(",", ".")) || 0;
      h += parseFloat((l.credito || "0").replace(",", ".")) || 0;
    }
    $("#t-debe").textContent = fmt(d.toFixed(2));
    $("#t-haber").textContent = fmt(h.toFixed(2));
    const delta = d - h;
    $("#t-delta").textContent = fmt(Math.abs(delta).toFixed(2)) + (delta !== 0 ? (delta > 0 ? " (faltan créditos)" : " (faltan débitos)") : "");
    const estado = entradas.length < 2 ? "neutro" : (delta === 0 && d > 0 ? "ok" : "mal");
    const el = $("#estado-cuadre");
    el.className = `estado-cuadre ${estado}`;
    el.textContent = entradas.length < 2 ? `Mínimo 2 líneas (hoy ${entradas.length})`
      : delta === 0 && d > 0 ? "✓ Cuadrado" : "Descuadrado";
    $("#btn-registrar").disabled = estado !== "ok";
    $("#btn-registrar").title = estado === "ok" ? "Registra el comprobante con correlativo y sello" : el.textContent;

    // Validación de verdad en el Core (misma ruta del registro).
    try {
      const { analisis, error } = await api("/v1/comprobantes/validar", {
        method: "POST",
        body: JSON.stringify({ tipo: $("#e-tipo")?.value, fecha: $("#e-fecha")?.value, descripcion: $("#e-desc")?.value, movimientos: entradas }),
      });
      const diag = $("#diagnostico");
      if (error && entradas.length > 0) {
        diag.innerHTML = `<div class="aviso error"><b>${esc(error.split(":")[0])}</b>: ${esc(error)}</div>`;
      } else if (analisis && analisis.redondeo) {
        diag.innerHTML = `<div class="aviso">El Core aplicará la cuenta automática de redondeo (diferencia de 0,01 CUP por conversión de tasa).</div>`;
      } else if (analisis && analisis.cuadrado) {
        diag.innerHTML = `<div class="aviso ok">Todas las invariantes se cumplen: INV-CUADRE, INV-PERIODO, INV-CUENTA, INV-TASA, INV-CENTRO, INV-MINIMO.</div>`;
      } else {
        diag.innerHTML = "";
      }
      // Notas de tasa por línea (moneda extranjera).
      if (analisis && analisis.lineas) {
        analisis.lineas.forEach((al) => {
          const elNota = $(`#nota-linea-${al.numero - 1}`);
          if (elNota && al.moneda !== "CUP" && al.tasa) {
            elNota.textContent += ` · tasa a congelar: 1 ${al.moneda} = ${fmt((al.tasa / 100).toFixed(2))} CUP`;
          }
        });
      }
    } catch { /* la validación local ya cubre el caso sin conexión al Core */ }
  }, 220);
}

async function enviar(comoBorrador) {
  const cuerpo = {
    tipo: $("#e-tipo").value,
    fecha: $("#e-fecha").value,
    descripcion: $("#e-desc").value,
    moneda: $("#e-moneda").value,
    movimientos: LINEAS.filter((l) => l.cuenta),
    como_borrador: comoBorrador,
  };
  try {
    const c = await api("/v1/comprobantes", { method: "POST", body: JSON.stringify(cuerpo) });
    if (comoBorrador) {
      toast(`Borrador guardado. Regístrelo cuando esté listo.`, "ok");
    } else {
      toast(`Comprobante ${c.etiqueta} registrado · sello ${c.sello.slice(0, 12)}…`, "ok");
    }
    location.hash = `detalle/${c.id}`;
  } catch (e) {
    toast(e.message, "error", e.codigo + (e.ayuda ? ` — ${e.ayuda}` : ""));
  }
}

// ═══════════════ VISTA: Facturas (facturacion.feature) ═══════════════

const ESTADOS_FACTURA = {
  emitida: "emitida", parcial: "parcial", cobrada: "cobrada", pagada: "pagada", anulada: "anulada",
};
const MEDIOS = {
  caja_cup: "Caja CUP", caja_usd: "Caja USD", banco_cup: "Banco BPA CUP", banco_mlc: "Banco BPA MLC",
};
const NOMBRES_CUENTAS = {
  "11301000": "Clientes nacionales", "11302000": "Clientes por ventas en divisas",
  "41100000": "Proveedores nacionales", "41200000": "Proveedores en divisas",
};

function bandaChip(banda) {
  const cls = banda === "31-60" ? "b31" : banda === "61-90" ? "b61" : banda === "+90" ? "b91" : "";
  return `<span class="banda ${cls}">${banda}</span>`;
}

VISTAS.facturas = async () => {
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor" id="k-por-cobrar">—</div>
        <div class="kpi-etiqueta">por cobrar (CUP equivalente)</div>
        <div class="kpi-pie" id="k-por-cobrar-pie">cartera de clientes</div></div>
      <div class="tarjeta"><div class="kpi-valor" id="k-vencidas">—</div>
        <div class="kpi-etiqueta">facturas vencidas</div>
        <div class="kpi-pie" id="k-vencidas-pie">según fecha de vencimiento</div></div>
      <div class="tarjeta"><div class="kpi-valor" id="k-por-pagar">—</div>
        <div class="kpi-etiqueta">por pagar a proveedores (CUP equiv.)</div>
        <div class="kpi-pie" id="k-por-pagar-pie">compras pendientes</div></div>
      <div class="tarjeta"><div class="kpi-valor" id="k-cobradas">—</div>
        <div class="kpi-etiqueta">cobrado de diciembre (CUP equiv.)</div>
        <div class="kpi-pie">entradas de tesorería por cobros</div></div>
    </div>
    <div class="tarjeta" style="margin-top:16px">
      <div class="fila-campos">
        <div class="campo" style="max-width:150px"><label for="f-tipo">Tipo</label>
          <select id="f-tipo"><option value="">Ventas y compras</option>
            <option value="venta">Ventas (A01)</option><option value="compra">Compras (C01)</option></select></div>
        <div class="campo" style="max-width:150px"><label for="f-estado">Estado</label>
          <select id="f-estado"><option value="">Todos</option>
            <option value="emitida">Emitida</option><option value="parcial">Cobro parcial</option>
            <option value="cobrada">Cobrada</option><option value="pagada">Pagada</option>
            <option value="anulada">Anulada</option></select></div>
        <div class="campo"><label for="f-tercero">Tercero</label><input list="dl-terceros-f" id="f-tercero" placeholder="todos">
          <datalist id="dl-terceros-f">${CATALOGO.terceros.map((t) => `<option value="${esc(t.codigo)}">${esc(t.nombre)}</option>`).join("")}</datalist></div>
        <div class="campo" style="max-width:150px"><label for="f-desde">Desde</label><input type="date" id="f-desde" value="2026-01-01"></div>
        <div class="campo" style="max-width:150px"><label for="f-hasta">Hasta</label><input type="date" id="f-hasta" value="2026-12-31"></div>
        <div class="campo" style="justify-content:flex-end"><button class="btn primario" id="f-buscar">Buscar</button></div>
      </div>
      <div class="aviso">Toda factura genera su asiento automático según el mapa contable y enlaza al libro: haga clic en <b>ver</b> para la trazabilidad completa (factura → asiento → bitácora).</div>
      <div class="acciones" style="margin:0 0 10px"><button class="btn primario" data-ir="nuevafactura">+ Nueva factura</button></div>
      <div class="tabla-envoltura" id="tabla-facturas"></div>
    </div>`;
  const cargar = async () => {
    const q = new URLSearchParams({ tipo: $("#f-tipo").value, estado: $("#f-estado").value,
      tercero: $("#f-tercero").value.trim(), desde: $("#f-desde").value, hasta: $("#f-hasta").value });
    const { facturas: listaRaw } = await api(`/v1/facturas?${q}`);
    const facturas = listaRaw || [];
    const filas = facturas.map((f) => `
      <tr><td class="codigo">${esc(f.etiqueta)}</td><td>${fmtFecha(f.fecha)}</td>
      <td>${esc(f.nombre_tercero)} <span class="tasa-linea">${esc(f.tercero)}</span></td>
      <td>${f.moneda}</td>
      <td class="num">${fmtC(f.total)}</td>
      <td class="num">${f.saldo > 0 ? fmtC(f.saldo) : (f.estado === "anulada" ? "—" : "0,00 ✓")}</td>
      <td><span class="chip ${f.estado}">${ESTADOS_FACTURA[f.estado] || f.estado}</span>
        ${f.vencida ? ' <span class="chip vencida">vencida</span>' : ""}</td>
      <td>${f.saldo > 0 ? bandaChip(f.banda) : "—"}</td>
      <td><button class="enlace" aria-label="Ver factura ${esc(f.etiqueta)}" data-ir="factura/${f.id}">ver</button></td></tr>`).join("");
    $("#tabla-facturas").innerHTML = `<table>
      <thead><tr><th>Número</th><th>Fecha</th><th>Cliente / Proveedor</th><th>Moneda</th>
      <th class="num">Total</th><th class="num">Saldo</th><th>Estado</th><th>Antigüedad</th><th></th></tr></thead>
      <tbody>${filas || '<tr><td colspan="9" class="vacio">Sin facturas con ese filtro</td></tr>'}</tbody></table>`;
    // KPIs calculados sobre TODA la cartera (no solo el filtro activo).
    const [ventasR, comprasR, cobrosR] = await Promise.all([
      api("/v1/facturas?tipo=venta"), api("/v1/facturas?tipo=compra"), api("/v1/cobros"),
    ]);
    const ventasLista = ventasR.facturas || [];
    const comprasLista = comprasR.facturas || [];
    const cobrosLista = cobrosR.cobros || [];
    let porCobrar = 0, vencidas = 0, vencidoImporte = 0;
    for (const f of ventasLista) {
      if (f.estado === "emitida" || f.estado === "parcial") {
        const cobradoCUP = cobrosLista.filter((c) => c.factura_id === f.id)
          .reduce((s, c) => s + c.importe_cup, 0);
        porCobrar += f.total_cup - cobradoCUP;
        if (f.vencida) { vencidas++; vencidoImporte += f.total_cup - cobradoCUP; }
      }
    }
    const porPagar = comprasLista.filter((f) => f.estado === "emitida" || f.estado === "parcial")
      .reduce((s, f) => s + f.total_cup - cobrosLista.filter((c) => c.factura_id === f.id)
        .reduce((x, c) => x + c.importe_cup, 0), 0);
    const cobradasDic = cobrosLista.filter((c) => c.tipo_factura === "venta" && c.fecha >= "2026-12-01")
      .reduce((s, c) => s + c.importe_cup, 0);
    $("#k-por-cobrar").textContent = fmt((porCobrar / 100).toFixed(2));
    $("#k-por-cobrar-pie").textContent = "cartera de clientes viva";
    $("#k-vencidas").textContent = vencidas;
    $("#k-vencidas").className = `kpi-valor ${vencidas ? "negativo" : "positivo"}`;
    $("#k-vencidas-pie").textContent = `importe vencido ${fmt((vencidoImporte / 100).toFixed(2))} CUP`;
    $("#k-por-pagar").textContent = fmt((porPagar / 100).toFixed(2));
    $("#k-por-pagar-pie").textContent = `${comprasLista.filter((f) => f.estado === "emitida" || f.estado === "parcial").length} compras pendientes`;
    $("#k-cobradas").textContent = fmt((cobradasDic / 100).toFixed(2));
  };
  $("#f-buscar").onclick = cargar;
  await cargar();
};

// ═══════════════ VISTA: Detalle de factura ═══════════════

VISTAS.factura = async (id) => {
  const { factura: f, lineas: lineasRaw, cobros: cobrosRaw, comprobante_etiqueta } = await api(`/v1/facturas/${id}`);
  const lineas = lineasRaw || [];
  const cobros = cobrosRaw || [];
  const lineasHtml = lineas.map((l) => `
    <tr><td class="codigo">${esc(l.producto)}</td><td>${esc(l.descripcion)}</td>
    <td class="num">${l.cantidad}</td><td class="num">${fmtC(l.precio)}</td>
    <td class="num">${fmtC(l.importe)}</td></tr>`).join("");
  const cobrosHtml = cobros.map((c) => `
    <tr><td>${fmtFecha(c.fecha)}</td><td class="num">${fmtC(c.importe)} ${c.moneda}</td>
    <td><span class="medio">${MEDIOS[c.medio] || c.medio}</span></td>
    <td class="num">${c.importe_cup ? fmtC(c.importe_cup) + " CUP" : "—"}</td>
    <td><button class="enlace" aria-label="Ver asiento del cobro de ${esc(c.etiqueta)}" data-ir="detalle/${c.comprobante_id}">asiento</button></td>
    <td>${esc(c.usuario)}</td></tr>`).join("");
  const pendiente = f.estado === "emitida" || f.estado === "parcial";
  $("#vista").innerHTML = `
    <div class="acciones no-print" style="margin:0 0 14px">
      <button class="btn secundario" data-ir="facturas">← Volver a facturas</button>
      ${pendiente ? `<button class="btn primario" id="btn-cobrar">${f.tipo === "venta" ? "Registrar cobro…" : "Registrar pago…"}</button>` : ""}
      <button class="btn secundario" data-accion="imprimir">Imprimir / PDF</button>
      ${f.estado !== "anulada" && !cobros.length ? `<span class="btn-destructivo-zona"><button class="btn peligro" id="btn-anular">Anular factura…</button></span>` : ""}
    </div>
    <div class="factura-doc">
      <div class="factura-cab">
        <div>
          <h2>Cafetería El Faro</h2>
          <div class="tasa-linea">NIF 40-26012345 · La Habana · serie autorizada ${esc(f.etiqueta.split("-").slice(0, 2).join("-"))}</div>
        </div>
        <div style="text-align:right">
          <div class="factura-num">${esc(f.etiqueta)}</div>
          <span class="chip ${f.estado}">${ESTADOS_FACTURA[f.estado] || f.estado}</span>
          ${f.vencida ? ' <span class="chip vencida">vencida</span>' : ""}
        </div>
      </div>
      <div class="factura-meta">
        <div><div class="etq">${f.tipo === "venta" ? "Cliente" : "Proveedor"}</div>
          <div class="val">${esc(f.nombre_tercero)} <span class="tasa-linea">${esc(f.tercero)}</span></div></div>
        <div><div class="etq">Fecha de emisión</div><div class="val">${fmtFecha(f.fecha)}</div></div>
        <div><div class="etq">Vence</div><div class="val">${fmtFecha(f.vence)} ${f.condicion === "contado" ? "(contado)" : ""}</div></div>
        <div><div class="etq">Moneda</div><div class="val">${f.moneda}</div></div>
        <div><div class="etq">Condición</div><div class="val">${f.condicion === "contado" ? "Al contado" : "A crédito"}</div></div>
        <div><div class="etq">Antigüedad</div><div class="val">${f.saldo > 0 ? bandaChip(f.banda) + ` <span class="tasa-linea">${f.dias} días</span>` : "—"}</div></div>
      </div>
      ${f.descripcion ? `<p style="margin:6px 0 12px;color:var(--tinta-suave)">${esc(f.descripcion)}</p>` : ""}
      <div class="tabla-envoltura"><table>
        <thead><tr><th>Producto</th><th>Descripción</th><th class="num">Cant.</th>
        <th class="num">Precio</th><th class="num">Importe</th></tr></thead>
        <tbody>${lineasHtml}</tbody></table></div>
      <div class="factura-total">
        <div><div class="etq" style="font-size:11px;color:var(--tinta-suave)">TOTAL ${f.moneda}</div>
          <div class="grande">${fmtC(f.total)} ${f.moneda}</div></div>
        ${f.moneda !== "CUP" ? `<div><div class="etq" style="font-size:11px;color:var(--tinta-suave)">EQUIVALENTE CUP (tasa congelada)</div>
          <div class="grande" style="font-size:16px">${fmtC(f.total_cup)} CUP</div></div>` : ""}
        <div class="saldo-box"><span class="etq">Saldo pendiente</span>
          <div class="grande ${f.saldo > 0 ? "" : "positivo"}">${fmtC(Math.max(f.saldo, 0))} ${f.moneda}</div></div>
      </div>
    </div>
    <div class="tarjeta no-print" style="margin-top:16px"><h3>Cobros y pagos registrados</h3>
      <div class="tabla-envoltura"><table>
      <thead><tr><th>Fecha</th><th class="num">Importe</th><th>Medio</th><th class="num">Equiv. CUP</th><th>Asiento</th><th>Usuario</th></tr></thead>
      <tbody>${cobrosHtml || `<tr><td colspan="6" class="vacio">${f.condicion === "contado" ? "Venta al contado: el efectivo entró con la propia factura." : "Sin cobros aún"}</td></tr>`}</tbody></table></div>
      <p class="tasa-linea" style="margin:10px 0 0">Asiento de la factura: <button class="enlace" data-ir="detalle/${f.comprobante_id}">${esc(comprobante_etiqueta || f.comprobante_id.slice(0, 8))}</button> · todo enlaza al libro y a la bitácora.</p>
    </div>`;

  if (pendiente) {
    $("#btn-cobrar").onclick = () => {
      const mediosValidos = f.moneda === "CUP" ? ["banco_cup", "caja_cup"]
        : f.moneda === "USD" ? ["caja_usd"] : ["banco_mlc"];
      abrirModal(`${f.tipo === "venta" ? "Registrar cobro" : "Registrar pago"} · ${f.etiqueta}`,
        `<p>Saldo pendiente: <b>${fmtC(f.saldo)} ${f.moneda}</b>. El asiento de tesorería se genera solo.</p>
         <div class="fila-campos">
           <div class="campo"><label for="c-importe">Importe (${f.moneda})</label>
             <input id="c-importe" placeholder="0,00" value="${(f.saldo / 100).toFixed(2).replace(".", ",")}"></div>
           <div class="campo"><label for="c-medio">Medio</label><select id="c-medio">
             ${mediosValidos.map((m) => `<option value="${m}">${MEDIOS[m]}</option>`).join("")}</select></div>
           <div class="campo"><label for="c-fecha">Fecha</label><input type="date" id="c-fecha" value="${new Date().toISOString().slice(0, 10)}"></div>
         </div>
         <div class="aviso">El cobro no puede exceder el saldo (INV-COBRO) y el medio debe ser de la moneda de la factura (INV-FACTURA).</div>`,
        async () => {
          await api(`/v1/facturas/${f.id}/cobros`, { method: "POST",
            body: JSON.stringify({ fecha: $("#c-fecha").value, importe: $("#c-importe").value.replace(",", "."), medio: $("#c-medio").value }) });
          toast("Cobro registrado con asiento automático", "ok");
          enrutador();
        }, "Registrar");
    };
  }
  const btnAnular = $("#btn-anular");
  if (btnAnular) {
    btnAnular.onclick = () => abrirModal("Anular factura",
      `<p>Se emitirá una <b>contrapartida</b> que invierte el asiento de ${esc(f.etiqueta)}. La factura queda <span class="chip anulada">anulada</span>, el número no se reutiliza y todo queda en bitácora (solo anexión, ADR-004).</p>
       <div class="campo"><label for="an-motivo">Motivo (auditable)</label><input id="an-motivo" placeholder="p. ej., error en el cliente"></div>`,
      async () => {
        const motivo = $("#an-motivo").value.trim();
        if (!motivo) throw new Error("Escriba el motivo");
        await api(`/v1/facturas/${f.id}/anular`, { method: "POST", body: JSON.stringify({ motivo }) });
        toast("Factura anulada con contrapartida", "ok");
        enrutador();
      }, "Anular");
  }
};

// ═══════════════ VISTA: Nueva factura ═══════════════

let FLINEAS = [{ producto: "", cantidad: 1, precio: "" }];
let FMAESTROS = { series: [], productos: [] };

function nuevaLineaF() { return { producto: "", cantidad: 1, precio: "" }; }

VISTAS.nuevafactura = async () => {
  FLINEAS = [nuevaLineaF()];
  const m = await api("/v1/facturacion/maestros");
  FMAESTROS = m;
  CATALOGO.productos = m.productos;
  const hoy = new Date().toISOString().slice(0, 10);
  $("#vista").innerHTML = `
    <div class="aviso">La factura genera su asiento automático según el mapa contable (CxC/CxP, ingresos, inventario) y se valida en vivo contra el Core: el botón <b>Emitir</b> solo se activa cuando todos los controles pasan. El panel de abajo y el asiento previsto le muestran por qué.</div>
    <div class="tarjeta">
      <div class="fila-campos">
        <div class="campo" style="max-width:170px"><label for="nf-tipo">Tipo de factura</label>
          <select id="nf-tipo"><option value="venta">Venta (A01-2026)</option>
            <option value="compra">Compra (C01-2026)</option></select></div>
        <div class="campo"><label id="nf-etq-tercero" for="nf-tercero">Cliente</label><input list="dl-terceros-nf" id="nf-tercero" placeholder="código">
          <datalist id="dl-terceros-nf">${CATALOGO.terceros.map((t) => `<option value="${esc(t.codigo)}">${esc(t.nombre)}</option>`).join("")}</datalist></div>
        <div class="campo" style="max-width:140px"><label for="nf-fecha">Fecha</label><input type="date" id="nf-fecha" value="${hoy}"></div>
        <div class="campo" style="max-width:110px"><label for="nf-moneda">Moneda</label>
          <select id="nf-moneda"><option>CUP</option><option>USD</option><option>MLC</option></select></div>
        <div class="campo" style="max-width:140px"><label for="nf-cond">Condición</label>
          <select id="nf-cond"><option value="credito">A crédito</option><option value="contado">Al contado</option></select></div>
        <div class="campo" style="max-width:160px"><label for="nf-medio">Medio (contado)</label>
          <select id="nf-medio"><option value="caja_cup">Caja CUP</option><option value="banco_cup">Banco BPA CUP</option>
            <option value="caja_usd">Caja USD</option><option value="banco_mlc">Banco BPA MLC</option></select></div>
        <div class="campo" style="max-width:110px"><label for="nf-vence">Vence (días)</label><input type="number" id="nf-vence" value="30" min="1"></div>
      </div>
      <div class="campo"><label for="nf-desc">Concepto (opcional, queda en el asiento y la factura)</label>
        <input id="nf-desc" placeholder="p. ej., Almuerzos del convenio de la semana"></div>
      <div class="editor-lineas tabla-envoltura"><table id="tabla-flineas">
        <thead><tr><th style="width:120px">Producto</th><th>Descripción</th><th class="num" style="width:90px">Cant.</th>
        <th class="num" style="width:130px">Precio</th><th class="num" style="width:130px">Importe</th><th style="width:34px"></th></tr></thead>
        <tbody id="cuerpo-flineas"></tbody>
      </table></div>
      <div class="pie-cuadre">
        <div class="totales">
          <div><span class="etq">Total (moneda de la factura)</span><span id="nf-total">0,00</span></div>
          <div><span class="etq">Líneas</span><span id="nf-nlineas">0</span></div>
        </div>
        <div id="nf-estado" class="estado-cuadre neutro">Sin líneas</div>
      </div>
      <div id="nf-diagnostico"></div>
      <div class="asiento-prev" id="nf-asiento" style="display:none">
        <h4>Asiento automático que generará el Core</h4>
        <div id="nf-asiento-cuerpo"></div>
      </div>
      <div class="acciones">
        <button class="btn primario" id="btn-emitir" disabled>Emitir factura</button>
        <button class="btn secundario" id="btn-flimpiar">Limpiar</button>
      </div>
    </div>`;
  $("#btn-flimpiar").onclick = () => VISTAS.nuevafactura();
  $("#btn-emitir").onclick = emitirFactura;
  $("#nf-tipo").onchange = () => { pintarLineasF(); validarFacturaEnVivo(); };
  $("#nf-cond").onchange = () => {
    const contado = $("#nf-cond").value === "contado";
    $("#nf-medio").disabled = !contado;
    $("#nf-vence").disabled = contado;
    validarFacturaEnVivo();
  };
  $("#nf-moneda").onchange = () => { pintarLineasF(); validarFacturaEnVivo(); };
  ["nf-tercero", "nf-fecha", "nf-vence", "nf-desc", "nf-medio"].forEach((id) => {
    $(`#${id}`).oninput = validarFacturaEnVivo;
    $(`#${id}`).onchange = validarFacturaEnVivo;
  });
  $("#nf-medio").disabled = false;
  pintarLineasF();
};

function pintarLineasF() {
  const tipo = $("#nf-tipo")?.value;
  if (tipo) $("#nf-etq-tercero").textContent = tipo === "venta" ? "Cliente" : "Proveedor";
  const prods = FMAESTROS.productos;
  $("#cuerpo-flineas").innerHTML = FLINEAS.map((l, i) => {
    const p = prods.find((x) => x.codigo === l.producto);
    return `<tr data-i="${i}">
      <td><input list="dl-productos" value="${esc(l.producto)}" data-campo="producto" placeholder="código"></td>
      <td class="tasa-linea" style="padding-top:11px">${esc(p ? p.nombre : "")}</td>
      <td><input type="number" min="1" value="${l.cantidad}" data-campo="cantidad" style="text-align:right"></td>
      <td><input value="${esc(l.precio)}" data-campo="precio" placeholder="${p ? (p.precio / 100).toFixed(2) : "0,00"}" style="text-align:right"></td>
      <td class="num" style="padding-top:11px" id="nf-importe-${i}">${p ? fmtC((l.cantidad || 0) * (l.precio !== "" ? Math.round(parseFloat(l.precio.replace(",", ".")) * 100) : p.precio)) : "—"}</td>
      <td><button class="enlace" data-borra="${i}" title="Quitar línea">✕</button></td></tr>`;
  }).join("") + `<tr><td colspan="6"><button class="enlace" id="btn-f-agregar">+ agregar línea</button></td></tr>
  <datalist id="dl-productos">${prods.map((p) => `<option value="${esc(p.codigo)}">${esc(p.nombre)} · ${(p.precio / 100).toFixed(2)}</option>`).join("")}</datalist>`;

  $$("#cuerpo-flineas input").forEach((inp) => {
    inp.oninput = (e) => {
      const i = +e.target.closest("tr").dataset.i;
      const campo = e.target.dataset.campo;
      FLINEAS[i][campo] = e.target.value;
      if (campo === "producto") {
        const p = prods.find((x) => x.codigo === e.target.value);
        if (p && FLINEAS[i].precio === "") { /* usa el precio del catálogo */ }
        pintarLineasF();
        enfocarF(i, campo);
      }
      if (campo === "cantidad" || campo === "precio") refrescarImporte(i);
      validarFacturaEnVivo();
    };
  });
  $$("#cuerpo-flineas [data-borra]").forEach((b) => {
    b.onclick = () => {
      FLINEAS.splice(+b.dataset.borra, 1);
      if (!FLINEAS.length) FLINEAS.push(nuevaLineaF());
      pintarLineasF();
      validarFacturaEnVivo();
    };
  });
  $("#btn-f-agregar").onclick = () => { FLINEAS.push(nuevaLineaF()); pintarLineasF(); $("#cuerpo-flineas tr:last-child input")?.focus(); };
  actualizarTotalF();
}

function enfocarF(i, campo) {
  const inp = $(`#cuerpo-flineas tr[data-i="${i}"] input[data-campo="${campo}"]`);
  if (inp) inp.focus();
}

function refrescarImporte(i) {
  const l = FLINEAS[i];
  const p = FMAESTROS.productos.find((x) => x.codigo === l.producto);
  const precio = l.precio !== "" ? Math.round((parseFloat(l.precio.replace(",", ".")) || 0) * 100) : (p ? p.precio : 0);
  const importe = (parseInt(l.cantidad, 10) || 0) * precio;
  const el = $(`#nf-importe-${i}`);
  if (el) el.textContent = p || l.precio !== "" ? fmtC(importe) : "—";
  actualizarTotalF();
}

function actualizarTotalF() {
  let total = 0, n = 0;
  for (const l of FLINEAS) {
    const p = FMAESTROS.productos.find((x) => x.codigo === l.producto);
    if (!p) continue;
    const precio = l.precio !== "" ? Math.round((parseFloat(l.precio.replace(",", ".")) || 0) * 100) : p.precio;
    total += (parseInt(l.cantidad, 10) || 0) * precio;
    n++;
  }
  if ($("#nf-total")) {
    $("#nf-total").textContent = fmt((total / 100).toFixed(2));
    $("#nf-nlineas").textContent = n;
  }
}

let temporizadorF = null;
function validarFacturaEnVivo() {
  clearTimeout(temporizadorF);
  temporizadorF = setTimeout(async () => {
    if (!$("#nf-estado")) return; // la vista cambió: descartar
    const cuerpo = cuerpoFactura();
    // Validación local inmediata (feedback instantáneo, Norman).
    const nLocales = FLINEAS.filter((l) => FMAESTROS.productos.find((p) => p.codigo === l.producto)).length;
    const estadoEl = $("#nf-estado");
    if (!cuerpo.tercero) {
      estadoEl.className = "estado-cuadre neutro";
      estadoEl.textContent = "Falta el tercero";
    } else if (nLocales === 0) {
      estadoEl.className = "estado-cuadre neutro";
      estadoEl.textContent = "Sin líneas válidas";
    } else {
      estadoEl.className = "estado-cuadre ok";
      estadoEl.textContent = "Validando contra el Core…";
    }
    try {
      const r = await api("/v1/facturas/validar", { method: "POST", body: JSON.stringify(cuerpo) });
      const a = r.analisis;
      const diag = $("#nf-diagnostico");
      if (r.error && r.error !== "") {
        estadoEl.className = "estado-cuadre mal";
        estadoEl.textContent = r.error;
        diag.innerHTML = `<div class="aviso error"><b>${esc(r.error)}</b>: ${esc(a && a.error ? a.error : "revise los datos de la factura")}${r.ayuda ? `<br>${esc(r.ayuda)}` : ""}</div>`;
      } else if (a && a.cuadrado) {
        estadoEl.className = "estado-cuadre ok";
        estadoEl.textContent = "✓ Lista para emitir";
        diag.innerHTML = `<div class="aviso ok">Todas las invariantes se cumplen: INV-SERIE, INV-FACTURA, INV-CUADRE, INV-PERIODO, INV-TASA. La numeración será consecutiva dentro de la serie ${esc(a.serie)}.</div>`;
      }
      // Asiento previsto.
      if (a && a.asiento && a.asiento.length) {
        $("#nf-asiento").style.display = "block";
        $("#nf-asiento-cuerpo").innerHTML = `<table>
          <thead><tr><th>Cuenta</th><th>Nombre</th><th>Tercero</th><th class="num">Débito</th><th class="num">Crédito</th></tr></thead>
          <tbody>${a.asiento.map((m) => `<tr><td class="codigo">${esc(m.cuenta)}</td><td>${esc(m.nombre)}</td>
            <td>${esc(m.tercero || "—")}</td><td class="num">${m.debito ? fmt(m.debito) : ""}</td>
            <td class="num">${m.credito ? fmt(m.credito) : ""}</td></tr>`).join("")}
          <tr class="total"><td colspan="4">Total ${esc(a.moneda)}</td><td class="num">${fmt(a.total)}</td></tr></tbody></table>
          ${a.moneda !== "CUP" && a.tasa ? `<p class="tasa-linea" style="margin:8px 0 0">Tasa a congelar: 1 ${a.moneda} = ${fmt((a.tasa / 100).toFixed(2))} CUP (multimoneda.feature).</p>` : ""}`;
      } else {
        $("#nf-asiento").style.display = "none";
      }
      $("#btn-emitir").disabled = !(r.error === "" && a && a.cuadrado && cuerpo.tercero);
      $("#btn-emitir").title = $("#btn-emitir").disabled ? estadoEl.textContent : "Emite la factura con su asiento automático";
    } catch (e) {
      estadoEl.className = "estado-cuadre mal";
      estadoEl.textContent = "Error de validación";
      $("#btn-emitir").disabled = true;
    }
  }, 260);
}

function cuerpoFactura() {
  const lineas = FLINEAS
    .filter((l) => FMAESTROS.productos.find((p) => p.codigo === l.producto))
    .map((l) => ({ producto: l.producto, cantidad: parseInt(l.cantidad, 10) || 0, precio: l.precio }));
  return {
    tipo: $("#nf-tipo").value,
    tercero: $("#nf-tercero").value.trim(),
    fecha: $("#nf-fecha").value,
    moneda: $("#nf-moneda").value,
    condicion: $("#nf-tipo").value === "compra" ? "credito" : $("#nf-cond").value,
    medio: $("#nf-cond").value === "contado" ? $("#nf-medio").value : "",
    vence_dias: parseInt($("#nf-vence").value, 10) || 30,
    descripcion: $("#nf-desc").value,
    lineas,
  };
}

async function emitirFactura() {
  try {
    const r = await api("/v1/facturas", { method: "POST", body: JSON.stringify(cuerpoFactura()) });
    toast(`Factura ${r.etiqueta} emitida · asiento y sello generados`, "ok");
    location.hash = `factura/${r.id}`;
  } catch (e) {
    toast(e.message, "error", e.codigo + (e.ayuda ? ` — ${e.ayuda}` : ""));
  }
}

// ═══════════════ VISTA: Cobros y pagos ═══════════════

VISTAS.cobros = async () => {
  const { cobros: cobrosRaw } = await api("/v1/cobros");
  const cobros = cobrosRaw || [];
  let cobradoCUP = 0, pagadoCUP = 0;
  for (const c of cobros) {
    if (c.tipo_factura === "venta") cobradoCUP += c.importe_cup;
    else pagadoCUP += c.importe_cup;
  }
  const filas = cobros.map((c) => `
    <tr><td>${fmtFecha(c.fecha)}</td>
    <td><button class="enlace" data-ir="factura/${c.factura_id}">${esc(c.etiqueta)}</button></td>
    <td>${c.tipo_factura === "venta" ? "Cobro" : "Pago"}</td>
    <td>${esc(c.nombre_tercero)}</td>
    <td class="num">${fmtC(c.importe)} ${c.moneda}</td>
    <td><span class="medio">${MEDIOS[c.medio] || c.medio}</span></td>
    <td class="num">${fmtC(c.importe_cup)}</td>
    <td><button class="enlace" aria-label="Ver asiento de ${esc(c.etiqueta)}" data-ir="detalle/${c.comprobante_id}">asiento</button></td></tr>`).join("");
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${fmt((cobradoCUP / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">cobrado a clientes (CUP equiv.)</div>
        <div class="kpi-pie">${cobros.filter((c) => c.tipo_factura === "venta").length} cobros registrados</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt((pagadoCUP / 100).toFixed(2))}</div>
        <div class="kpi-etiqueta">pagado a proveedores (CUP equiv.)</div>
        <div class="kpi-pie">${cobros.filter((c) => c.tipo_factura !== "venta").length} pagos registrados</div></div>
      <div class="tarjeta"><div class="kpi-valor">${cobros.length}</div>
        <div class="kpi-etiqueta">movimientos de tesorería</div>
        <div class="kpi-pie">cada uno con su asiento automático</div></div>
    </div>
    <div class="tarjeta" style="margin-top:16px">
      <h3>Movimientos de tesorería</h3>
      <div class="aviso">Los cobros y pagos nacen de una factura (botón <b>ver</b>): así la cartera siempre cuadra con el submayor (facturacion.feature, escenario 3).</div>
      <div class="tabla-envoltura"><table>
      <thead><tr><th>Fecha</th><th>Factura</th><th>Tipo</th><th>Tercero</th>
      <th class="num">Importe</th><th>Medio</th><th class="num">Equiv. CUP</th><th>Asiento</th></tr></thead>
      <tbody>${filas || '<tr><td colspan="8" class="vacio">Sin movimientos todavía</td></tr>'}</tbody></table></div>
    </div>`;
};

// ═══════════════ VISTA: Finanzas ═══════════════

VISTAS.finanzas = async () => {
  const hoy = new Date().toISOString().slice(0, 10);
  const [ant, tes, flujoRaw] = await Promise.all([
    api(`/v1/antiguedad?hasta=${hoy}`),
    api("/v1/tesoreria"),
    api(`/v1/informes/flujo_efectivo?ejercicio=${EJERCICIO_ID}`),
  ]);
  const flujo = { filas: flujoRaw.filas || [], saldoInicial: flujoRaw.saldo_inicial || "0.00" };
  const netoAnio = flujo.filas.reduce((s, m) => s + m.neto / 100, 0);
  const saldoFinal = (parseFloat(flujo.saldoInicial) || 0) + netoAnio;
  // Antigüedad por bandas.
  const filasAnt = (ant.filas || []).map((f) => `
    <tr><td>${esc(f.tercero)}</td><td>${esc(f.nombre)}</td><td>${f.moneda}</td>
    <td class="num">${f.b0 ? fmtC(f.b0) : "—"}</td><td class="num">${f.b31 ? fmtC(f.b31) : "—"}</td>
    <td class="num">${f.b61 ? fmtC(f.b61) : "—"}</td><td class="num">${f.b91 ? fmtC(f.b91) : "—"}</td>
    <td class="num">${fmtC(f.total)}</td></tr>`).join("");
  const cuadres = (ant.cuadres || []).map((c) => `
    <div class="cuadre-linea">
      <span class="chip ${c.cuadra ? "ok" : "vencida"}">${c.cuadra ? "✓ cuadra" : "✗ descuadre"}</span>
      <span>${esc(NOMBRES_CUENTAS[c.cuenta] || c.cuenta)} · ${c.moneda}:</span>
      <span class="tasa-linea">facturas ${fmtC(c.facturas)} = submayor ${fmtC(c.submayor)}</span>
    </div>`).join("") || '<div class="aviso ok">Sin cartera pendiente: facturas y submayores en cero.</div>';
  // Tesorería.
  const posiciones = (tes.posiciones || []).map((p) => `
    <div class="tarjeta"><h3>${esc(p.nombre)}</h3>
      <div class="pos-valor">${fmtC(p.saldo)} <span style="font-size:13px">${p.moneda}</span></div>
      <div class="pos-pie">${p.moneda !== "CUP" ? `equivalente ${fmtC(p.saldo_cup)} CUP (tasa congelada)` : "moneda nacional"}
      · cuenta <span class="codigo">${esc(p.cuenta)}</span></div></div>`).join("");
  // Flujo: barras entradas/salidas.
  const maxF = Math.max(...flujo.filas.map((m) => Math.max(m.entradas, m.salidas)), 1);
  const barras = flujo.filas.map((m) => {
    const hE = Math.round((m.entradas / maxF) * 120);
    const hS = Math.round((m.salidas / maxF) * 120);
    const x = (m.mes - 1) * 46 + 14;
    return `<g><rect x="${x}" y="${130 - hE}" width="14" height="${hE}" rx="3" fill="#0E5E56"></rect>
      <rect x="${x + 17}" y="${130 - hS}" width="14" height="${hS}" rx="3" fill="#C77D2E"></rect>
      <text x="${x + 15}" y="145" text-anchor="middle" font-size="9.5" fill="#5C6B67">${m.mes}</text></g>`;
  }).join("");
  const filasFlujo = flujo.filas.map((m) => `
    <tr><td>${MESES[m.mes]}</td><td class="num">${fmtC(m.entradas)}</td><td class="num">${fmtC(m.salidas)}</td>
    <td class="num ${m.neto >= 0 ? "positivo" : "negativo"}">${fmtC(m.neto)}</td>
    <td class="num">${fmtC(m.acumulado)}</td></tr>`).join("");
  $("#vista").innerHTML = `
    <div class="tarjeta"><h3>Antigüedad de saldos · cartera de clientes al ${fmtFecha(hoy)}</h3>
      <div class="tabla-envoltura"><table class="matriz-bandas">
      <thead><tr><th>Tercero</th><th>Nombre</th><th>Moneda</th>
      <th class="num">0-30</th><th class="num">31-60</th><th class="num">61-90</th><th class="num">+90</th><th class="num">Total</th></tr></thead>
      <tbody>${filasAnt || '<tr><td colspan="8" class="vacio">Sin saldos pendientes</td></tr>'}</tbody></table></div>
      <h3 style="margin-top:18px">Verificación contra el libro (facturacion.feature)</h3>
      <p class="tasa-linea" style="margin:0 0 6px">El total por cobrar / pagar según las facturas debe igualar el saldo del submayor contable. Se recalcula en vivo:</p>
      ${cuadres}
    </div>
    <div class="tarjeta" style="margin-top:16px"><h3>Posición de tesorería</h3>
      <div class="rejilla tesoreria">${posiciones || '<div class="vacio">Sin movimientos de tesorería</div>'}</div></div>
    <div class="tarjeta" style="margin-top:16px"><h3>Flujo de efectivo del ejercicio (CUP)</h3>
      <div class="aviso">Saldo inicial del ejercicio (apertura): <b>${fmt(flujo.saldoInicial)} CUP</b> · flujo neto del año: <b>${fmt(netoAnio.toFixed(2))}</b> · saldo final: <b>${fmt(saldoFinal.toFixed(2))}</b> CUP.</div>
      <div class="grafico-envoltura"><svg class="grafico-barras" viewBox="0 0 560 160" role="img" aria-label="Flujo de efectivo mensual: entradas y salidas">${barras}</svg></div>
      <div class="grafico-leyenda"><span><span class="leyenda-punto" style="background:#0E5E56"></span>entradas</span>
      <span><span class="leyenda-punto" style="background:#C77D2E"></span>salidas</span></div>
      <div class="tabla-envoltura" style="margin-top:12px"><table>
      <thead><tr><th>Mes</th><th class="num">Entradas</th><th class="num">Salidas</th>
      <th class="num">Neto</th><th class="num">Acumulado</th></tr></thead>
      <tbody>${filasFlujo}</tbody>
      <tbody><tr class="total"><td>TOTALES</td><td class="num">${fmtC(flujo.filas.reduce((s, m) => s + m.entradas, 0))}</td>
      <td class="num">${fmtC(flujo.filas.reduce((s, m) => s + m.salidas, 0))}</td>
      <td class="num">${fmtC(flujo.filas.reduce((s, m) => s + m.neto, 0))}</td><td></td></tr></tbody></table></div>
    </div>`;
};



// ═══════════════ VISTA: Plan de cuentas ═══════════════

VISTAS.cuentas = async () => {
  const { cuentas } = await api("/v1/cuentas");
  const clases = {
    1: "1 · Activo circulante", 2: "2 · Activo fijo y depreciación", 3: "3 · Patrimonio",
    4: "4 · Pasivo", 5: "5 · Ingresos", 6: "6 · Gastos",
  };
  let html = "";
  for (const [clase, titulo] of Object.entries(clases)) {
    const filas = cuentas.filter((c) => c.clase === +clase).map((c) => `
      <tr><td class="codigo">${esc(c.codigo)}</td>
      <td style="padding-left:${8 + (c.nivel - 1) * 18}px">${c.nivel > 2 ? "↳ " : ""}${esc(c.nombre)}</td>
      <td>${c.naturaleza}</td>
      <td>${c.imputable ? '<span class="chip ok">imputable</span>' : '<span class="chip borrador">grupo</span>'}</td>
      <td>${c.exige_tercero ? "tercero" : c.exige_centro ? "centro" : "—"}</td>
      <td>${c.imputable ? `<button class="enlace" data-ir="mayor/${c.codigo}">mayor</button>` : ""}</td></tr>`).join("");
    html += `<tr class="grupo"><td colspan="6">${titulo}</td></tr>${filas}`;
  }
  $("#vista").innerHTML = `
    <div class="tarjeta"><h3>Catálogo firmado ${esc("PUC-2026.2-demo")} · clases 1–6</h3>
    <div class="aviso">Catálogo de demostración alineado a la práctica cubana. En producción, el PUC oficial del MINFP se carga como catálogo firmado versionado (ADR-006), sin cambios de código.</div>
    <div class="tabla-envoltura"><table>
    <thead><tr><th>Código</th><th>Nombre</th><th>Naturaleza</th><th>Uso</th><th>Análisis</th><th></th></tr></thead>
    <tbody>${html}</tbody></table></div></div>`;
};

// ═══════════════ VISTA: Mayor ═══════════════

VISTAS.mayor = async (codigo) => {
  codigo = codigo || "";
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="fila-campos">
        <div class="campo"><label for="m-cuenta">Cuenta</label><input list="dl-mayor" id="m-cuenta" value="${esc(codigo)}" placeholder="código">
          <datalist id="dl-mayor">${CATALOGO.cuentas.filter((c) => c.imputable).map((c) => `<option value="${c.codigo}">${esc(c.nombre)}</option>`).join("")}</datalist></div>
        <div class="campo"><label for="m-desde">Desde</label><input type="date" id="m-desde" value="2026-01-01"></div>
        <div class="campo"><label for="m-hasta">Hasta</label><input type="date" id="m-hasta" value="2026-12-31"></div>
        <div class="campo"><label for="m-tercero">Tercero (opcional)</label><input list="dl-terceros-m" id="m-tercero" placeholder="todos">
          <datalist id="dl-terceros-m">${CATALOGO.terceros.map((t) => `<option value="${t.codigo}">${esc(t.nombre)}</option>`).join("")}</datalist></div>
        <div class="campo" style="justify-content:flex-end"><button class="btn primario" id="m-ver">Ver mayor</button></div>
      </div>
      <div id="m-resultado"></div>
    </div>`;
  const ver = async () => {
    const q = new URLSearchParams({ cuenta: $("#m-cuenta").value.trim(), desde: $("#m-desde").value, hasta: $("#m-hasta").value, tercero: $("#m-tercero").value.trim() });
    try {
      const r = await api(`/v1/mayor?${q}`);
      const filas = r.filas.map((f) => `
        <tr><td>${fmtFecha(f.fecha)}</td><td class="codigo">${esc(f.etiqueta)}</td><td>${esc(f.concepto)}</td>
        <td>${esc(f.tercero || "—")}</td><td class="num">${f.debe !== "0.00" ? fmt(f.debe) : ""}</td>
        <td class="num">${f.haber !== "0.00" ? fmt(f.haber) : ""}</td><td class="num">${fmt(f.saldo)}</td></tr>`).join("");
      $("#m-resultado").innerHTML = `
        <h3 style="margin-top:8px">${esc(r.cuenta.codigo)} · ${esc(r.cuenta.nombre)} <span class="chip borrador">${r.cuenta.naturaleza}</span></h3>
        <div class="tabla-envoltura"><table>
        <thead><tr><th>Fecha</th><th>Comprobante</th><th>Concepto</th><th>Tercero</th><th class="num">Debe</th><th class="num">Haber</th><th class="num">Saldo</th></tr></thead>
        <tbody><tr class="total"><td colspan="6">Saldo inicial</td><td class="num">${fmt(r.saldo_inicial)}</td></tr>
        ${filas || '<tr><td colspan="7" class="vacio">Sin movimientos en el rango</td></tr>'}
        <tr class="total"><td colspan="6">Saldo final</td><td class="num">${fmt(r.saldo_final)}</td></tr></tbody></table></div>`;
    } catch (e) {
      $("#m-resultado").innerHTML = `<div class="aviso error">${esc(e.message)}${e.ayuda ? " — " + esc(e.ayuda) : ""}</div>`;
    }
  };
  $("#m-ver").onclick = ver;
  if (codigo) await ver();
};

// ═══════════════ VISTA: Informes ═══════════════

VISTAS.informes = async () => {
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="fila-campos">
        <div class="campo"><label for="i-nombre">Informe</label><select id="i-nombre">
          <option value="sumas_y_saldos">Balance de sumas y saldos</option>
          <option value="balance_general">Balance general (NCIF)</option>
          <option value="estado_resultados">Estado de resultados</option>
          <option value="flujo_efectivo">Flujo de efectivo</option></select></div>
        <div class="campo"><label for="i-desde">Desde</label><input type="date" id="i-desde" value="2026-01-01"></div>
        <div class="campo"><label for="i-hasta">Hasta</label><input type="date" id="i-hasta" value="2026-11-30"></div>
        <div class="campo" style="justify-content:flex-end">
          <button class="btn primario" id="i-ver">Emitir</button>
          <button class="btn secundario" id="i-csv">CSV</button>
          <button class="btn secundario" id="i-imprimir">Imprimir / PDF</button>
        </div>
      </div>
      <div class="aviso">Toda cifra se recalcula desde los comprobantes (ADR-009) y enlaza al mayor: el reporte siempre cuadra con el libro o se niega a emitirse (409).</div>
      <div id="i-resultado"></div>
    </div>`;
  const url = () => `/v1/informes/${$("#i-nombre").value}?ejercicio=${EJERCICIO_ID}&desde=${$("#i-desde").value}&hasta=${$("#i-hasta").value}`;
  const ver = async () => {
    try {
      const r = await api(url());
      let tabla = "";
      if ($("#i-nombre").value === "sumas_y_saldos") {
        tabla = `<table><thead><tr><th>Cuenta</th><th>Nombre</th><th class="num">Debe</th><th class="num">Haber</th>
          <th class="num">Saldo deudor</th><th class="num">Saldo acreedor</th></tr></thead><tbody>
          ${r.filas.filter((f) => f.debe || f.haber || f.saldo_final_d || f.saldo_final_a).map((f) => `
          <tr><td class="codigo">${f.cuenta}</td><td>${esc(f.nombre)}</td><td class="num">${fmtC(f.debe)}</td>
          <td class="num">${fmtC(f.haber)}</td><td class="num">${fmtC(f.saldo_final_d)}</td><td class="num">${fmtC(f.saldo_final_a)}</td></tr>`).join("")}
          <tr class="total"><td colspan="4">TOTALES</td><td class="num">${fmtC(r.total_debe)}</td><td class="num">${fmtC(r.total_haber)}</td></tr>
          </tbody></table>
          <div class="aviso ok">Suma de saldos deudores = acreedores: ${fmtC(r.total_debe)} CUP ✓</div>`;
      } else if ($("#i-nombre").value === "balance_general") {
        const lado = (titulo, lineas, total) => `
          <tr class="grupo"><td colspan="2">${titulo}</td></tr>
          ${lineas.map((l) => `<tr><td>${l.cuenta && l.es_grupo ? "" : '<span class="codigo">' + esc(l.cuenta) + "</span> "}${esc(l.nombre)}</td><td class="num">${fmtC(l.importe)}</td></tr>`).join("")}
          <tr class="total"><td>Total ${titulo.toLowerCase()}</td><td class="num">${fmtC(total)}</td></tr>`;
        tabla = `<table><thead><tr><th>Partida</th><th class="num">Importe CUP</th></tr></thead><tbody>
          ${lado("Activo", r.activo, r.total_activo)}
          ${lado("Pasivo", r.pasivo, r.total_pasivo)}
          ${lado("Patrimonio", r.patrimonio, r.total_patrimonio)}
          </tbody></table>
          <div class="aviso ok">Activo ${fmtC(r.total_activo)} = Pasivo ${fmtC(r.total_pasivo)} + Patrimonio ${fmtC(r.total_patrimonio)} ✓</div>`;
      } else if ($("#i-nombre").value === "flujo_efectivo") {
        tabla = `<table><thead><tr><th>Mes</th><th class="num">Entradas</th><th class="num">Salidas</th>
          <th class="num">Neto</th><th class="num">Acumulado</th></tr></thead><tbody>
          ${r.filas.map((m) => `<tr><td>${MESES[m.mes]}</td><td class="num">${fmtC(m.entradas)}</td>
          <td class="num">${fmtC(m.salidas)}</td><td class="num ${m.neto >= 0 ? "positivo" : "negativo"}">${fmtC(m.neto)}</td>
          <td class="num">${fmtC(m.acumulado)}</td></tr>`).join("")}
          <tr class="total"><td>TOTALES</td><td class="num">${fmt(r.total_entradas)}</td>
          <td class="num">${fmt(r.total_salidas)}</td><td class="num">${fmt(r.neto)}</td><td></td></tr>
          </tbody></table>
          <div class="aviso ok">Saldo inicial (apertura) ${fmt(r.saldo_inicial)} CUP + flujo neto ${fmt(r.neto)} CUP. Recalculado desde los comprobantes de tesorería (cuentas 111/112/115/116).</div>`;
      } else {
        tabla = `<table><thead><tr><th>Partida</th><th class="num">Importe CUP</th></tr></thead><tbody>
          <tr class="grupo"><td colspan="2">Ingresos</td></tr>
          ${r.ingresos.map((l) => `<tr><td><span class="codigo">${esc(l.cuenta)}</span> ${esc(l.nombre)}</td><td class="num">${fmtC(l.importe)}</td></tr>`).join("")}
          <tr class="total"><td>Total ingresos</td><td class="num">${fmtC(r.total_ingresos)}</td></tr>
          <tr class="grupo"><td colspan="2">Gastos</td></tr>
          ${r.gastos.map((l) => `<tr><td><span class="codigo">${esc(l.cuenta)}</span> ${esc(l.nombre)}</td><td class="num">${fmtC(l.importe)}</td></tr>`).join("")}
          <tr class="total"><td>Total gastos</td><td class="num">${fmtC(r.total_gastos)}</td></tr>
          <tr class="total"><td>${r.utilidad >= 0 ? "UTILIDAD" : "PÉRDIDA"} del período</td><td class="num ${r.utilidad >= 0 ? "positivo" : "negativo"}">${fmtC(Math.abs(r.utilidad))}</td></tr>
          </tbody></table>`;
      }
      $("#i-resultado").innerHTML = `<div class="tabla-envoltura">${tabla}</div>`;
    } catch (e) {
      $("#i-resultado").innerHTML = `<div class="aviso error"><b>${esc(e.codigo)}</b>: ${esc(e.message)}</div>`;
    }
  };
  $("#i-ver").onclick = ver;
  $("#i-imprimir").onclick = () => window.print();
  $("#i-csv").onclick = () => { window.open(url() + "&formato=csv", "_blank"); };
  await ver();
};

// ═══════════════ VISTA: Cierre guiado ═══════════════

VISTAS.cierre = async () => {
  const estado = await api(`/v1/ejercicios/${EJERCICIO_ID}/cierre`);
  const pendientes = (estado.pendientes || []).map((p) => `
    <div class="pendiente"><span>${esc(p.detalle)} — <b>${MESES[p.mes]}</b></span>
    ${p.tipo === "conciliacion"
      ? `<button class="btn mini secundario" data-clasificar="${p.ref}">Clasificar</button>`
      : `<button class="btn mini secundario" data-ir="detalle/${p.ref}">Revisar</button>`}
    </div>`).join("");
  const pasos = estado.pasos.map((p, i) => {
    const clase = p.estado === "listo" ? "listo" : (i === primerPendiente(estado) ? "actual" : "");
    let detalle = "";
    let accion = "";
    switch (p.nombre) {
      case "checklist":
        detalle = estado.pendientes.length ? `${estado.pendientes.length} pendientes bloquean el cierre` : "Sin pendientes";
        break;
      case "cerrar_mes":
        detalle = `${estado.meses_cerrados}/12 meses cerrados`;
        accion = `<select id="c-mes">${Array.from({ length: 12 }, (_, i) => i + 1)
          .map((m) => `<option value="${m}" ${m === 12 ? "selected" : ""}>${MESES[m]}</option>`).join("")}</select>
          <button class="btn mini primario" data-paso="cerrar_mes">Cerrar mes</button>`;
        break;
      case "cancelacion":
        detalle = "Genera el comprobante en borrador (incluye la depreciación de diciembre) para revisión y registro.";
        accion = `<button class="btn mini primario" data-paso="cancelacion">Generar cancelación</button>`;
        break;
      case "estados":
        detalle = "Balance general y estado de resultados NCIF con evidencia verificable.";
        accion = `<button class="btn mini primario" data-paso="estados">Emitir estados</button>`;
        break;
      case "congelar":
        detalle = "Sella el ejercicio con hash encadenado y abre el siguiente. Punto sin retorno: después use la re-siembra (vista Respaldo) para repetir la demo.";
        accion = `<button class="btn mini peligro" data-paso="congelar">Congelar ejercicio</button>`;
        break;
    }
    return `<div class="paso ${clase}">
      <div class="paso-numero">${p.estado === "listo" ? "✓" : i + 1}</div>
      <div class="paso-cuerpo"><div class="paso-titulo">${esc(p.titulo)}</div>
      <div class="paso-detalle">${detalle}</div>${accion}</div></div>`;
  }).join("");

  $("#vista").innerHTML = `
    <div class="rejilla" style="grid-template-columns: 1.4fr 1fr">
      <div class="tarjeta"><h3>Cierre guiado del ejercicio ${estado.ejercicio.anio} <span class="chip ${estado.ejercicio.estado}">${estado.ejercicio.estado}</span></h3>
        <div class="stepper">${pasos}</div>
        ${estado.ejercicio.sello ? `<p class="sello">Sello final del ejercicio: ${esc(estado.ejercicio.sello)}</p>` : ""}
      </div>
      <div>
        <div class="tarjeta"><h3>Lista de verificación</h3>
          ${pendientes || '<div class="aviso ok">Sin pendientes: la lista de verificación está limpia.</div>'}
          <div class="aviso">La reapertura de un período cerrado exige rol Administrador y queda auditada en bitácora (cambio de usuario arriba a la derecha para probarla).</div>
        </div>
        <div class="tarjeta" style="margin-top:14px"><h3>Reabrir período (autorizado)</h3>
          <div class="fila-campos">
            <div class="campo"><label for="r-mes">Mes</label><select id="r-mes">${estado.periodos.filter((p) => p.estado !== "abierto").map((p) => `<option value="${p.id}">${MESES[p.mes]}</option>`).join("") || '<option value="">—</option>'}</select></div>
            <div class="campo"><label for="r-motivo">Motivo</label><input id="r-motivo" placeholder="motivo auditable"></div>
            <div class="campo" style="justify-content:flex-end"><button class="btn secundario" id="btn-reabrir">Reabrir</button></div>
          </div>
        </div>
      </div>
    </div>`;

  $$("[data-paso]").forEach((b) => {
    b.onclick = async () => {
      const paso = b.dataset.paso;
      const cuerpo = paso === "cerrar_mes" ? { paso, mes: +$("#c-mes").value } : { paso };
      try {
        const r = await api(`/v1/ejercicios/${EJERCICIO_ID}/cierre`, { method: "POST", body: JSON.stringify(cuerpo) });
        if (paso === "cancelacion" && r.id) {
          toast(`Cancelación generada como borrador ${r.etiqueta}. Revísela y regístrela.`, "ok");
          location.hash = `detalle/${r.id}`;
          return;
        }
        if (paso === "estados") {
          toast("Estados NCIF emitidos con evidencia sellada", "ok");
        }
        if (paso === "congelar") {
          toast(`Ejercicio congelado con sello final. ${r.nota}`, "ok", r.sello?.slice(0, 24));
        }
        if (paso === "cerrar_mes") {
          toast("Mes cerrado con depreciación registrada", "ok");
        }
        VISTAS.cierre();
      } catch (e) {
        toast(e.message, "error", e.codigo);
        if (e.cuerpo?.pendientes) VISTAS.cierre();
      }
    };
  });
  $$("[data-clasificar]").forEach((b) => {
    b.onclick = async () => {
      try {
        await api(`/v1/conciliaciones/${b.dataset.clasificar}/clasificar`, { method: "POST" });
        toast("Conciliación clasificada", "ok");
        VISTAS.cierre();
      } catch (e) { toast(e.message, "error", e.codigo); }
    };
  });
  $("#btn-reabrir").onclick = async () => {
    const periodoID = $("#r-mes").value;
    if (!periodoID) return toast("Seleccione un período", "error");
    abrirModal("Reabrir período",
      `<div class="aviso">Solo el rol <b>Administrador</b> puede reabrir. Queda en bitácora con usuario, motivo y fecha.</div>
       <div class="campo"><label for="rb-motivo">Motivo</label><input id="rb-motivo" value="${esc($("#r-motivo").value)}"></div>`,
      async () => {
        await api(`/v1/periodos/${periodoID}/reabrir`, { method: "POST", body: JSON.stringify({ motivo: $("#rb-motivo").value }) });
        toast("Período reabierto y auditado", "ok");
        VISTAS.cierre();
      }, "Reabrir");
  };
};

function primerPendiente(estado) {
  for (let i = 0; i < estado.pasos.length; i++) {
    if (estado.pasos[i].estado !== "listo") return i;
  }
  return -1;
}

// ═══════════════ VISTA: Tasas ═══════════════

VISTAS.tasas = async () => {
  const { tasas } = await api("/v1/tasas");
  $("#vista").innerHTML = `
    <div class="rejilla" style="grid-template-columns: 1.3fr 1fr">
      <div class="tarjeta"><h3>Historial de tasas oficiales (con vigencia)</h3>
        <div class="tabla-envoltura"><table>
        <thead><tr><th>Moneda</th><th>Vigente desde</th><th class="num">Tasa (CUP por unidad)</th><th>Fuente</th></tr></thead>
        <tbody>${tasas.map((t) => `<tr><td><b>${t.moneda}</b></td><td>${fmtFecha(t.fecha_desde)}</td>
          <td class="num">${fmt(t.tasa)}</td><td>${esc(t.fuente)}</td></tr>`).join("")}</tbody></table></div>
        <div class="aviso">Publicar una tasa nueva <b>no altera</b> las tasas congeladas de movimientos ya registrados (RN-06): cada comprobante conserva la tasa de su fecha.</div>
      </div>
      <div class="tarjeta"><h3>Publicar nueva tasa</h3>
        <div class="campo"><label for="t-moneda">Moneda</label><select id="t-moneda"><option>USD</option><option>MLC</option></select></div>
        <div class="campo"><label for="t-fecha">Vigente desde</label><input type="date" id="t-fecha" value="${new Date().toISOString().slice(0, 10)}"></div>
        <div class="campo"><label for="t-tasa">Tasa (CUP por 1 unidad)</label><input id="t-tasa" placeholder="940.00"></div>
        <div class="campo"><label for="t-fuente">Fuente</label><input id="t-fuente" placeholder="CADECA oficial"></div>
        <button class="btn primario" id="btn-tasa">Publicar</button>
      </div>
    </div>`;
  $("#btn-tasa").onclick = async () => {
    try {
      const r = await api("/v1/tasas", { method: "POST", body: JSON.stringify({
        moneda: $("#t-moneda").value, fecha_desde: $("#t-fecha").value, tasa: $("#t-tasa").value, fuente: $("#t-fuente").value,
      }) });
      toast(`Tasa 1 ${r.moneda} = ${fmt(r.tasa)} CUP publicada desde ${fmtFecha(r.fecha_desde)}`, "ok");
      VISTAS.tasas();
    } catch (e) { toast(e.message, "error", e.codigo); }
  };
};

// ═══════════════ VISTA: Sincronización ═══════════════

VISTAS.sync = async () => {
  const { notas } = await api("/v1/sync/notas");
  $("#vista").innerHTML = `
    <div class="aviso">Modelo store-and-forward (ADR-005): cada unidad opera sin red y exporta paquetes firmados con Ed25519 que se importan después (USB, correo diferido). El mismo paquete entregado dos veces no duplica nada.</div>
    <div class="rejilla" style="grid-template-columns: 1fr 1fr">
      <div class="tarjeta"><h3>Exportar paquete de esta unidad</h3>
        <p class="paso-detalle">Comprobantes registrados desde una fecha, con firma Ed25519 y cola de eventos.</p>
        <div class="fila-campos">
          <div class="campo"><label for="s-desde">Desde</label><input type="date" id="s-desde" value="2026-12-01"></div>
          <div class="campo" style="justify-content:flex-end"><button class="btn primario" id="btn-exportar">Descargar paquete</button></div>
        </div>
        <h3 style="margin-top:18px">Importar paquete firmado</h3>
        <div class="campo"><label for="s-archivo">Archivo de paquete (.json)</label><input type="file" id="s-archivo" accept=".json"></div>
        <button class="btn primario" id="btn-importar">Importar y verificar firma</button>
      </div>
      <div>
        <div class="tarjeta"><h3>Probar el ciclo completo (demo)</h3>
          <p class="paso-detalle">Genera un paquete firmado como si viniera de la «Sucursal Matanzas»: una venta en CUP y una compra en USD con <b>tasa divergente</b> (910 vs 940) para ver la nota de diferencia.</p>
          <div class="acciones" style="margin-top:8px">
            <button class="btn secundario" id="btn-demo-importar">Importar paquete válido</button>
            <button class="btn peligro" id="btn-demo-falsificado">Importar paquete con firma falsificada</button>
          </div>
          <div id="s-resultado"></div>
        </div>
        <div class="tarjeta" style="margin-top:14px"><h3>Notas de diferencia por tasa</h3>
          ${notas.length ? `<div class="tabla-envoltura"><table><thead><tr><th>Paquete</th><th>Moneda</th>
            <th class="num">Tasa del paquete</th><th class="num">Tasa oficial</th><th class="num">Δ</th></tr></thead>
            <tbody>${notas.map((n) => `<tr><td class="codigo">${esc(n.paquete_uuid.slice(0, 12))}…</td><td>${n.moneda}</td>
            <td class="num">${fmt((n.tasa_paquete / 100).toFixed(2))}</td><td class="num">${fmt((n.tasa_servidor / 100).toFixed(2))}</td>
            <td class="num">${fmt((n.delta_cup / 100).toFixed(2))}</td></tr>`).join("")}</tbody></table></div>`
            : '<div class="vacio">Sin notas: aún no ha llegado un paquete con tasa divergente.</div>'}
        </div>
      </div>
    </div>`;
  $("#btn-exportar").onclick = async () => {
    const r = await fetch(`/v1/sync/exportar?desde=${$("#s-desde").value}&descargar=1&emisor=Cafetería El Faro`, { headers: { "X-Usuario": USUARIO } });
    const blob = await r.blob();
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "paquete-balanza.json";
    a.click();
    toast("Paquete firmado descargado (llévelo por USB al servidor)", "ok");
  };
  $("#btn-importar").onclick = async () => {
    const archivo = $("#s-archivo").files[0];
    if (!archivo) return toast("Seleccione un archivo de paquete", "error");
    const texto = await archivo.text();
    await aplicarPaquete(JSON.parse(texto));
  };
  $("#btn-demo-importar").onclick = async () => {
    const p = await api("/v1/sync/demo");
    await aplicarPaquete(p);
  };
  $("#btn-demo-falsificado").onclick = async () => {
    const p = await api("/v1/sync/demo?alterado=1");
    try {
      await api("/v1/sync/paquetes", { method: "POST", body: JSON.stringify(p) });
      toast("¿Se importó? Eso no debió pasar", "error");
    } catch (e) {
      $("#s-resultado").innerHTML = `<div class="aviso error"><b>Rechazado íntegro</b>: ${esc(e.message)}</div>`;
      toast("Paquete con firma inválida: rechazo íntegro", "error", e.codigo);
    }
  };
};

async function aplicarPaquete(p) {
  try {
    const r = await api("/v1/sync/paquetes", { method: "POST", body: JSON.stringify(p) });
    const resumen = r.idempotente
      ? "El paquete ya había sido aplicado: idempotente, sin cambios."
      : `Aplicados ${r.aplicados} comprobantes · omitidos ${r.omitidos} (ya existentes).`;
    $("#s-resultado").innerHTML = `<div class="aviso ok">${esc(resumen)}</div>
      ${r.notas_diferencia?.length ? `<div class="aviso">Notas de diferencia generadas: ${r.notas_diferencia.length} (ver tabla abajo).</div>` : ""}`;
    toast(resumen, "ok");
    if (r.notas_diferencia?.length) VISTAS.sync();
  } catch (e) {
    $("#s-resultado").innerHTML = `<div class="aviso error"><b>${esc(e.codigo)}</b>: ${esc(e.message)}</div>`;
    toast(e.message, "error", e.codigo);
  }
}

// ═══════════════ VISTA: Respaldo ═══════════════

VISTAS.respaldo = async () => {
  $("#vista").innerHTML = `
    <div class="rejilla" style="grid-template-columns: 1fr 1fr">
      <div class="tarjeta"><h3>Crear respaldo cifrado</h3>
        <p class="paso-detalle">AES-256-GCM sobre una instantánea consistente (VACUUM INTO). El sistema verifica legibilidad e integridad del respaldo recién escrito antes de entregarlo.</p>
        <div class="campo"><label for="b-frase">Frase de respaldo (mínimo 8 caracteres)</label><input id="b-frase" type="password" placeholder="frase secreta"></div>
        <button class="btn primario" id="btn-respaldo">Crear y verificar</button>
        <div id="b-resultado"></div>
      </div>
      <div class="tarjeta"><h3>Restaurar (verificación)</h3>
        <p class="paso-detalle">La restauración verifica la integridad ANTES de tocar nada: un respaldo corrupto o con otra frase se rechaza y la base vigente permanece intacta.</p>
        <div class="campo"><label for="b-archivo">Archivo .bal o .json de respaldo</label><input type="file" id="b-archivo" accept=".bal,.json"></div>
        <div class="campo"><label for="b-frase-r">Frase del respaldo</label><input id="b-frase-r" type="password"></div>
        <button class="btn secundario" id="btn-restaurar">Verificar respaldo</button>
        <div id="b-resultado-r"></div>
      </div>
    </div>
    <div class="tarjeta" style="margin-top:16px"><h3>Restablecer escenario de demostración</h3>
      <p class="paso-detalle">Borra la base y siembra de nuevo «Cafetería El Faro» (ejercicio 2026 con noviembre cerrado, pendientes de diciembre, tasas, activos y bitácora). Útil tras congelar el ejercicio para repetir la demo completa.</p>
      <button class="btn peligro" id="btn-resembrar">Re-sembrar escenario</button>
    </div>`;
  $("#btn-respaldo").onclick = async () => {
    try {
      const r = await api("/v1/respaldo", { method: "POST", body: JSON.stringify({ frase: $("#b-frase").value }) });
      const blob = new Blob([JSON.stringify({ nombre: r.nombre, datos: r.datos_b64, sha256: r.sha256 })], { type: "application/json" });
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = r.nombre + ".json";
      a.click();
      $("#b-resultado").innerHTML = `<div class="aviso ok">Respaldo creado y verificado. SHA-256: <span class="sello">${esc(r.sha256)}</span></div>`;
      toast("Respaldo cifrado descargado", "ok");
    } catch (e) { toast(e.message, "error", e.codigo); }
  };
  $("#btn-restaurar").onclick = async () => {
    const archivo = $("#b-archivo").files[0];
    if (!archivo) return toast("Seleccione el respaldo", "error");
    try {
      const cuerpo = JSON.parse(await archivo.text());
      const r = await api("/v1/respaldo/restaurar", { method: "POST", body: JSON.stringify({ datos: cuerpo.datos || cuerpo.datos_b64, frase: $("#b-frase-r").value }) });
      $("#b-resultado-r").innerHTML = `<div class="aviso ok">Integridad verificada ✓ · SHA-256: <span class="sello">${esc(r.sha256)}</span></div>`;
      toast("Respaldo legible e íntegro", "ok");
    } catch (e) {
      $("#b-resultado-r").innerHTML = `<div class="aviso error"><b>${esc(e.codigo)}</b>: ${esc(e.message)}</div>`;
    }
  };
  $("#btn-resembrar").onclick = () => abrirModal("Re-sembrar el escenario",
    "<p>Se eliminará la base actual del demo y se creará de nuevo el escenario Cafetería El Faro. Esta acción no aplica a producción.</p>",
    async () => {
      await api("/v1/admin/resembrar", { method: "POST" });
      toast("Escenario restablecido", "ok");
      setTimeout(() => location.reload(), 600);
    }, "Restablecer");
};

// ═══════════════ VISTA: Bitácora ═══════════════

VISTAS.bitacora = async () => {
  const { entradas, total } = await api("/v1/bitacora");
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="acciones" style="margin:0 0 14px">
        <button class="btn primario" id="btn-verificar">Verificar integridad de punta a punta</button>
        <span class="paso-detalle">${total} entradas encadenadas por SHA-256 (RN-13)</span>
      </div>
      <div id="bi-resultado"></div>
      <div class="tabla-envoltwrap tabla-envoltura"><table>
      <thead><tr><th>#</th><th>Momento</th><th>Usuario</th><th>Acción</th><th>Agregado</th><th>Hash actual</th></tr></thead>
      <tbody>${entradas.slice(0, 120).map((e) => `
        <tr><td>${e.entrada}</td><td>${esc(e.momento.replace("T", " ").slice(0, 19))}</td>
        <td>${esc(e.usuario)}</td><td><b>${esc(e.accion)}</b></td><td>${esc(e.agregado)}</td>
        <td class="sello">${esc(e.hash_actual.slice(0, 16))}…</td></tr>`).join("")}</tbody></table></div>
      ${total > 120 ? '<p class="paso-detalle">Mostrando las 120 más recientes.</p>' : ""}
    </div>`;
  $("#btn-verificar").onclick = async () => {
    const r = await api("/v1/bitacora/verificar");
    $("#bi-resultado").innerHTML = r.integra
      ? `<div class="aviso ok">La cadena es íntegra de punta a punta (${r.entradas} entradas verificadas).</div>`
      : `<div class="aviso error">¡Alteración detectada! Primera entrada rota: #${r.primera_rotura}</div>`;
  };
};

// ═══════════════ VISTA: Validador BDD en vivo ═══════════════

VISTAS.validador = async () => {
  const casos = [
    { nombre: "Comprobante descuadrado (INV-CUADRE)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", movimientos: [
      { cuenta: "11100000", moneda: "CUP", debito: "100.00" }, { cuenta: "51100000", moneda: "CUP", credito: "90.00" }] } },
    { nombre: "Fecha en período cerrado · noviembre (INV-PERIODO)", cuerpo: { tipo: "operaciones", fecha: "2026-11-20", movimientos: [
      { cuenta: "11100000", moneda: "CUP", debito: "10.00" }, { cuenta: "51100000", moneda: "CUP", credito: "10.00" }] } },
    { nombre: "Cuenta de grupo, no imputable (INV-CUENTA)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", movimientos: [
      { cuenta: "11000000", moneda: "CUP", debito: "10.00" }, { cuenta: "51100000", moneda: "CUP", credito: "10.00" }] } },
    { nombre: "Moneda sin tasa vigente · EUR (INV-TASA)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", movimientos: [
      { cuenta: "12200000", moneda: "EUR", debito: "10.00" }, { cuenta: "41600000", tercero: "P-0031", moneda: "EUR", credito: "10.00" }] } },
    { nombre: "Gasto sin centro de costo (INV-CENTRO)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", movimientos: [
      { cuenta: "61200000", moneda: "CUP", debito: "10.00" }, { cuenta: "11100000", moneda: "CUP", credito: "10.00" }] } },
    { nombre: "Un solo movimiento (INV-MINIMO)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", movimientos: [
      { cuenta: "11100000", moneda: "CUP", debito: "10.00" }] } },
    { nombre: "Auditor intenta registrar (403)", cuerpo: { tipo: "operaciones", fecha: "2026-12-10", usuario: "marisol", movimientos: [
      { cuenta: "11100000", moneda: "CUP", debito: "10.00" }, { cuenta: "51100000", moneda: "CUP", credito: "10.00" }] } },
    { nombre: "Cierre con pendientes (409)", cierre: true },
    { nombre: "Venta a un proveedor (INV-FACTURA)", factura: true, cuerpoFact: { tipo: "venta", tercero: "P-0071", fecha: "2026-12-16", moneda: "CUP",
      lineas: [{ producto: "MEN-01", cantidad: 1 }] } },
    { nombre: "Factura en noviembre cerrado (INV-PERIODO)", factura: true, cuerpoFact: { tipo: "venta", tercero: "C-0142", fecha: "2026-11-20", moneda: "CUP",
      lineas: [{ producto: "MEN-01", cantidad: 1 }] } },
    { nombre: "Cobro mayor que el saldo (INV-COBRO)", cobro: true },
  ];
  $("#vista").innerHTML = `
    <div class="tarjeta">
      <div class="aviso">Cada botón dispara una petición real al Core y muestra la respuesta canónica: mismo identificador de invariante que la especificación BDD (D4 §8). La suite completa corre además en el binario con <span class="tecla">go test</span>: 28 escenarios de las features.</div>
      ${casos.map((c, i) => `
        <div style="padding:10px 0;border-bottom:1px dashed var(--borde)">
          <button class="btn secundario" data-caso="${i}">${esc(c.nombre)}</button>
          <div class="respuesta-api" id="resp-${i}" style="display:none"></div>
        </div>`).join("")}
    </div>`;
  $$("[data-caso]").forEach((b) => {
    b.onclick = async () => {
      const i = +b.dataset.caso;
      const c = casos[i];
      const el = $(`#resp-${i}`);
      el.style.display = "block";
      el.textContent = "→ ejecutando…";
      try {
        let url = "/v1/comprobantes";
        let cuerpo = { ...c.cuerpo };
        if (c.cierre) {
          url = `/v1/ejercicios/${EJERCICIO_ID}/cierre`;
          cuerpo = { paso: "cerrar_mes", mes: 12 };
        } else if (c.factura) {
          url = "/v1/facturas";
          cuerpo = c.cuerpoFact;
        } else if (c.cobro) {
          const { facturas } = await api("/v1/facturas?tipo=venta&estado=emitida");
          if (!facturas.length) throw new Error("no hay facturas pendientes para el caso");
          url = `/v1/facturas/${facturas[0].id}/cobros`;
          cuerpo = { fecha: "2026-12-16", importe: "999999.00", medio: facturas[0].moneda === "CUP" ? "banco_cup" : "caja_usd" };
        }
        const r = await fetch(url, {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Usuario": c.cuerpo?.usuario || USUARIO },
          body: JSON.stringify(cuerpo),
        });
        const texto = await r.text();
        el.innerHTML = `<span class="${r.ok ? "ok" : "err"}">HTTP ${r.status}</span>\n${esc(JSON.stringify(JSON.parse(texto), null, 2))}`;
      } catch (e) {
        el.innerHTML = `<span class="err">ERROR</span>\n${esc(e.message)}`;
      }
    };
  });
};

// ═══════════════ VISTA: Inventario y kardex (#inventario) ═══════════════
// RF-013/RF-014/RN-10: existencias a costo promedio ponderado móvil. Las
// salidas se rechazan con INV-EXISTENCIA antes de tocar el kardex; el ajuste
// por conteo físico exige doble aprobación (dos usuarios distintos).

VISTAS.inventario = async () => {
  const [{ almacenes, articulos, valor_total, ajustes_pendientes, total_articulos }] =
    await Promise.all([api("/v1/inventario")]);
  const artOpts = (articulos || []).map((a) =>
    `<option value="${esc(a.codigo)}">${esc(a.codigo)} · ${esc(a.nombre)}</option>`).join("");
  const filas = (articulos || []).map((a) => `
    <tr>
      <td class="codigo"><button class="enlace" aria-label="Ver kardex de ${esc(a.codigo)}"
        data-ir="articulo/${esc(a.codigo)}">${esc(a.codigo)}</button></td>
      <td>${esc(a.nombre)}</td><td>${esc(a.almacen)}</td><td>${esc(a.unidad)}</td>
      <td class="num">${a.existencia}</td>
      <td class="num">${fmt(a.costo_promedio)}</td>
      <td class="num"><strong>${fmt(a.valor_inventario)}</strong></td>
    </tr>`).join("");
  const ajustes = (ajustes_pendientes || []).map((j) => `
    <tr>
      <td class="codigo">${esc(j.articulo)}</td><td>${fmtFecha(j.fecha)}</td>
      <td class="num">${j.existencia_libro}</td><td class="num">${j.existencia_fisica}</td>
      <td class="num">${j.diferencia > 0 ? "+" : ""}${j.diferencia}</td>
      <td>${esc(j.solicitado_por)}</td><td>${esc(j.motivo || "—")}</td>
      <td><button class="btn mini primario" data-ajuste="${esc(j.id)}">Aprobar</button></td>
    </tr>`).join("");
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${total_articulos}</div><div class="kpi-etiqueta">artículos en inventario</div>
        <div class="kpi-pie">${(almacenes || []).length} almacén(es) · costo promedio ponderado</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(valor_total)}</div><div class="kpi-etiqueta">valor total (CUP)</div>
        <div class="kpi-pie">existencias valorizadas al costo promedio</div></div>
      <div class="tarjeta"><div class="kpi-valor">${(ajustes_pendientes || []).length}</div>
        <div class="kpi-etiqueta">ajustes pendientes</div><div class="kpi-pie">doble aprobación (RN-10)</div></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Existencias valorizadas</h3>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Artículos en inventario con costo promedio</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Artículo</th><th scope="col">Almacén</th>
          <th scope="col">Unidad</th><th scope="col" class="num">Existencia</th>
          <th scope="col" class="num">Costo promedio</th><th scope="col" class="num">Valor</th></tr></thead>
        <tbody>${filas || '<tr><td colspan="7">Sin artículos todavía.</td></tr>'}</tbody>
      </table></div>
      <div class="acciones" style="margin-top:12px">
        <button class="btn primario" id="btn-inv-entrada">+ Entrada por compra</button>
        <button class="btn secundario" id="btn-inv-salida">− Salida/consumo</button>
        <button class="btn secundario" id="btn-inv-ajuste">Ajuste por conteo físico</button>
      </div>
    </div>
    ${(ajustes_pendientes || []).length ? `
    <div class="tarjeta">
      <h3 style="margin-top:0">Conteos físicos pendientes de aprobación</h3>
      <p style="color:var(--tinta-suave)">El ajuste lo aprueba un <b>segundo usuario</b> distinto del solicitante;
        al aprobarse se emite el comprobante de la diferencia al costo promedio vigente.</p>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Ajustes de inventario pendientes</caption>
        <thead><tr><th scope="col">Artículo</th><th scope="col">Fecha</th><th scope="col" class="num">Libro</th>
          <th scope="col" class="num">Físico</th><th scope="col" class="num">Diferencia</th>
          <th scope="col">Solicitó</th><th scope="col">Motivo</th><th scope="col">Acción</th></tr></thead>
        <tbody>${ajustes}</tbody>
      </table></div>
    </div>` : ""}`;
  const hoy = new Date().toISOString().slice(0, 10);
  $("#btn-inv-entrada").onclick = () => abrirModal("Entrada por compra", `
    <p class="login-nota">Recalcula el costo promedio ponderado y registra el comprobante
      (D inventario / C proveedor o medio de pago) en una sola transacción.</p>
    <label class="campo"><span>Artículo *</span><select id="ie-articulo">${artOpts}</select></label>
    <div class="rejilla form-rejilla">
      <label class="campo"><span>Cantidad (unidades) *</span><input id="ie-cantidad" inputmode="numeric" placeholder="100" required></label>
      <label class="campo"><span>Costo unitario (CUP) *</span><input id="ie-costo" inputmode="decimal" placeholder="150.00" required></label>
      <label class="campo"><span>Fecha *</span><input id="ie-fecha" type="date" value="${hoy}" required></label>
      <label class="campo"><span>Forma de pago</span>
        <select id="ie-forma"><option value="credito">Crédito con proveedor</option>
          <option value="contado">Contado (caja/banco)</option></select></label>
      <label class="campo" id="ie-campo-tercero"><span>Proveedor *</span>
        <select id="ie-tercero">${CATALOGO.terceros.filter((t) => t.tipo === "proveedor")
          .map((t) => `<option value="${esc(t.codigo)}">${esc(t.nombre)}</option>`).join("")}</select></label>
      <label class="campo" id="ie-campo-medio" hidden><span>Medio de pago</span>
        <select id="ie-medio"><option value="banco_cup">Banco BPA CUP</option><option value="caja_cup">Caja CUP</option></select></label>
    </div>`,
    async () => {
      const resp = await api("/v1/inventario/entradas", { method: "POST", body: JSON.stringify({
        articulo: $("#ie-articulo").value, cantidad: parseInt($("#ie-cantidad").value, 10),
        costo_unitario: $("#ie-costo").value.trim(), fecha: $("#ie-fecha").value,
        tercero: $("#ie-forma").value === "credito" ? $("#ie-tercero").value : "",
        medio: $("#ie-forma").value === "contado" ? $("#ie-medio").value : "",
      }) });
      toast(`Entrada registrada · promedio ${resp.articulo.costo_promedio} CUP · asiento ${resp.comprobante_etiqueta}`, "ok");
      enrutador();
    }, "Registrar entrada");
  $("#btn-inv-salida").onclick = () => abrirModal("Salida de inventario", `
    <p class="login-nota">Se valora al <b>costo promedio vigente</b>. Una salida mayor que la existencia se
      rechaza con INV-EXISTENCIA antes de tocar el kardex.</p>
    <label class="campo"><span>Artículo *</span><select id="is-articulo">${artOpts}</select></label>
    <div class="rejilla form-rejilla">
      <label class="campo"><span>Cantidad (unidades) *</span><input id="is-cantidad" inputmode="numeric" placeholder="50" required></label>
      <label class="campo"><span>Fecha *</span><input id="is-fecha" type="date" value="${hoy}" required></label>
      <label class="campo"><span>Motivo</span><input id="is-motivo" placeholder="producción del fin de semana"></label>
    </div>`,
    async () => {
      const resp = await api("/v1/inventario/salidas", { method: "POST", body: JSON.stringify({
        articulo: $("#is-articulo").value, cantidad: parseInt($("#is-cantidad").value, 10),
        fecha: $("#is-fecha").value, motivo: $("#is-motivo").value || "",
      }) });
      toast(`Salida valorizada a ${resp.articulo.costo_promedio} CUP/unidad · quedan ${resp.articulo.existencia}`, "ok");
      enrutador();
    }, "Registrar salida");
  $("#btn-inv-ajuste").onclick = () => abrirModal("Ajuste por conteo físico", `
    <p class="login-nota">El conteo queda <b>Pendiente de aprobación</b>: no toca existencias hasta que un
      segundo usuario lo apruebe (escenario del feature, doble aprobación).</p>
    <label class="campo"><span>Artículo *</span><select id="ia-articulo">${artOpts}</select></label>
    <div class="rejilla form-rejilla">
      <label class="campo"><span>Existencia física contada *</span><input id="ia-fisica" inputmode="numeric" placeholder="148" required></label>
      <label class="campo"><span>Fecha *</span><input id="ia-fecha" type="date" value="${hoy}" required></label>
      <label class="campo"><span>Motivo</span><input id="ia-motivo" placeholder="conteo físico fin de mes"></label>
    </div>`,
    async () => {
      await api("/v1/inventario/ajustes", { method: "POST", body: JSON.stringify({
        articulo: $("#ia-articulo").value, existencia_fisica: parseInt($("#ia-fisica").value, 10),
        fecha: $("#ia-fecha").value, motivo: $("#ia-motivo").value || "",
      }) });
      toast("Conteo registrado: Pendiente de aprobación (un segundo usuario debe aprobarlo).", "ok");
      enrutador();
    }, "Registrar conteo");
  const ieForma = $("#ie-forma");
  if (ieForma) ieForma.onchange = () => {
    const credito = ieForma.value === "credito";
    $("#ie-campo-tercero").hidden = !credito;
    $("#ie-campo-medio").hidden = credito;
  };
};

// aprobarAjusteInv — segunda persona: comprobante de diferencia + kardex.
async function aprobarAjusteInv(id) {
  try {
    const resp = await api(`/v1/inventario/ajustes/${id}/aprobar`, { method: "POST", body: "{}" });
    toast(`Ajuste aprobado${resp.comprobante_etiqueta ? " · comprobante " + resp.comprobante_etiqueta : ""}`, "ok");
  } catch (e) { toast(e.message, "error", e.ayuda); return; }
  enrutador();
}

// ═══════════════ VISTA: Ficha de kardex (#articulo/:codigo) ═══════════════

VISTAS.articulo = async (codigo) => {
  const { articulo: a, movimientos } = await api(`/v1/inventario/kardex/${encodeURIComponent(codigo)}`);
  const filas = (movimientos || []).map((m) => `
    <tr>
      <td>${fmtFecha(m.fecha)}</td>
      <td>${m.tipo === "entrada" ? '<span class="chip registrado">entrada</span>'
        : m.tipo === "salida" ? '<span class="chip pendiente">salida</span>' : '<span class="chip contrapartido">ajuste</span>'}</td>
      <td class="num">${m.cantidad > 0 ? "+" : ""}${m.cantidad}</td>
      <td class="num">${fmt(m.costo_unitario)}</td>
      <td class="num">${fmt(m.importe)}</td>
      <td class="num">${m.existencia_despues}</td>
      <td class="num">${fmt(m.costo_prom_despues)}</td>
      <td class="num">${fmt((m.existencia_despues * parseFloat(String(m.costo_prom_despues).replace(",", "."))).toFixed(2))}</td>
      <td>${esc(m.detalle)}</td>
      <td>${m.comprobante_id ? `<button class="enlace" aria-label="Ver asiento del movimiento"
        data-ir="detalle/${esc(m.comprobante_id)}">asiento</button>` : "—"}</td>
    </tr>`).join("");
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${esc(a.codigo)}</div>
        <div class="kpi-etiqueta">${esc(a.nombre)}</div>
        <div class="kpi-pie">almacén ${esc(a.almacen)} · ${esc(a.unidad)} · gasto ${esc(a.cuenta_gasto)}</div></div>
      <div class="tarjeta"><div class="kpi-valor">${a.existencia}</div><div class="kpi-etiqueta">existencia (${esc(a.unidad)})</div>
        <div class="kpi-pie">INV-STOCK: jamás negativa</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(a.costo_promedio)}</div>
        <div class="kpi-etiqueta">costo promedio (CUP/${esc(a.unidad)})</div>
        <div class="kpi-pie">valor en inventario: ${fmt(a.valor_inventario)}</div></div>
    </div>
    <div class="tarjeta">
      <h3 style="margin-top:0">Kardex del artículo (solo anexión)</h3>
      <p style="color:var(--tinta-suave)">Cada línea congela la existencia y el costo promedio DESPUÉS del
        movimiento: entradas, salidas y saldos valorizados siempre cuadran con el libro.</p>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Ficha de kardex de ${esc(a.codigo)}</caption>
        <thead><tr><th scope="col">Fecha</th><th scope="col">Movimiento</th><th scope="col" class="num">Cantidad</th>
          <th scope="col" class="num">Costo unit.</th><th scope="col" class="num">Importe</th>
          <th scope="col" class="num">Existencia</th><th scope="col" class="num">C. promedio</th>
          <th scope="col" class="num">Saldo valorizado</th><th scope="col">Detalle</th><th scope="col">Asiento</th></tr></thead>
        <tbody>${filas || '<tr><td colspan="10">Sin movimientos.</td></tr>'}</tbody>
      </table></div>
      <div class="acciones" style="margin-top:12px">
        <button class="btn secundario" data-ir="inventario">← Volver al inventario</button>
      </div>
    </div>`;
};

// ═══════════════ VISTA: Nómina (#nomina) ═══════════════
// RF-015..RF-017, RN-11, Ley 149/2022: conceptos parametrizables, tasas con
// vigencia, identidad cifrada y enmascaramiento por rol (solo el rol Nómina
// ve nombres, identidades y salarios individuales).

VISTAS.nomina = async (arg) => {
  const hoy = new Date().toISOString().slice(0, 10);
  const anio = 2026;
  let mes = parseInt(arg, 10);
  if (!mes || mes < 1 || mes > 12) mes = 12;
  const rolNomina = SESION && SESION.rol === "Nómina";
  const puedeExportar = SESION && (SESION.rol === "Auditor" || SESION.rol === "Administrador");
  const conceptos = await api(`/v1/nomina/conceptos?fecha=${hoy}`);
  let rep = null;
  try { rep = await api(`/v1/nomina/reporte?anio=${anio}&mes=${mes}`); } catch (e) { rep = null; }
  const mesesOpts = MESES.map((n, i) => i === 0 ? "" :
    `<option value="${i}" ${i === mes ? "selected" : ""}>${n}</option>`).join("");
  const porConcepto = (rep ? rep.por_concepto : []).map((c) => `
    <tr><td class="codigo">${esc(c.codigo)}</td><td>${esc(c.nombre)}</td>
      <td>${c.tipo === "devengo" ? "devengo" : "retención"}</td>
      <td class="num">${fmt(c.importe)}</td></tr>`).join("");
  const porCentro = (rep ? rep.por_centro : []).map((c) => {
    const nombre = (CATALOGO.centros.find((x) => x.codigo === c.centro) || {}).nombre || c.centro;
    return `<tr><td class="codigo">${esc(c.centro)}</td><td>${esc(nombre)}</td><td class="num">${fmt(c.devengado)}</td></tr>`;
  }).join("");
  const lineas = (rep && rep.detalle_individual ? rep.lineas : []).map((l) => `
    <tr><td class="codigo">${esc(l.codigo)}</td><td>${esc(l.nombre)}</td><td>${esc(l.centro)}</td>
      <td class="num">${fmt(l.devengado)}</td><td class="num">${fmt(l.retenciones)}</td>
      <td class="num"><strong>${fmt(l.neto)}</strong></td><td class="detalle-conceptos">${esc(l.conceptos)}</td></tr>`).join("");
  const conceptosCat = (conceptos.conceptos || []).map((c) => `
    <tr><td class="codigo">${esc(c.codigo)}</td><td>${esc(c.nombre)}</td>
      <td>${c.tipo === "devengo" ? "devengo" : "retención"}</td>
      <td>${c.tasa_vigente ? `<b>${esc(c.tasa_vigente)}</b>` : "—"}</td>
      <td class="firma-mini" title="firma del catálogo firmado">${esc(c.firma)}</td></tr>`).join("");
  $("#vista").innerHTML = `
    <div class="rejilla kpis">
      <div class="tarjeta"><div class="kpi-valor">${MESES[mes]} ${anio}</div>
        <div class="kpi-etiqueta">período de nómina</div>
        <div class="kpi-pie">estado: ${rep ? (rep.estado === "contabilizada" ? "contabilizada" : "procesada") : "sin procesar"}</div></div>
      ${rep ? `
      <div class="tarjeta"><div class="kpi-valor">${fmt(rep.total_devengado)}</div><div class="kpi-etiqueta">total devengado (CUP)</div></div>
      <div class="tarjeta"><div class="kpi-valor">${fmt(rep.total_retenciones)}</div>
        <div class="kpi-etiqueta">retenciones (CUP)</div><div class="kpi-pie">neto a pagar: ${fmt(rep.total_neto)}</div></div>` : `
      <div class="tarjeta"><div class="kpi-valor">—</div><div class="kpi-etiqueta">nómina sin procesar</div>
        <div class="kpi-pie">el rol Nómina la procesa aquí mismo</div></div>
      <div class="tarjeta"><div class="kpi-valor">Ley 149</div><div class="kpi-etiqueta">datos personales</div>
        <div class="kpi-pie">cifrado AES-256-GCM · mínimo necesario</div></div>`}
    </div>
    <div class="tarjeta">
      <div class="acciones" style="margin-top:0">
        <label class="campo" style="min-width:180px"><span>Mes</span>
          <select id="no-mes" aria-label="Mes de la nómina">${mesesOpts}</select></label>
        ${rolNomina && !rep ? `<button class="btn primario" id="no-procesar">Procesar nómina de ${MESES[mes]}</button>` : ""}
        ${rolNomina && rep && rep.estado === "procesada" ? `<button class="btn primario" id="no-contabilizar">Aprobar y contabilizar</button>` : ""}
        ${rep && rep.comprobante_id ? `<button class="btn secundario" data-ir="detalle/${esc(rep.comprobante_id)}">Ver asiento de la nómina</button>` : ""}
        ${rolNomina ? `<button class="btn secundario" id="no-tasa">Publicar cambio de tasa</button>` : ""}
        ${puedeExportar ? `<button class="btn secundario" id="no-exportar">Exportar datos personales (Ley 149)</button>` : ""}
      </div>
      ${rep ? "" : `<p class="login-nota">Aún no hay nómina procesada para ${MESES[mes]} de ${anio}.</p>`}
    </div>
    ${rep ? `
    <div class="rejilla" style="grid-template-columns:repeat(auto-fit,minmax(280px,1fr))">
      <div class="tarjeta"><h3 style="margin-top:0">Totales por concepto</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Totales por concepto de nómina</caption>
          <thead><tr><th scope="col">Código</th><th scope="col">Concepto</th><th scope="col">Tipo</th><th scope="col" class="num">Importe</th></tr></thead>
          <tbody>${porConcepto}</tbody></table></div></div>
      <div class="tarjeta"><h3 style="margin-top:0">Gasto por centro de costo</h3>
        <div class="tabla-envoltura"><table class="tabla mini">
          <caption class="sr-only">Devengado por centro de costo</caption>
          <thead><tr><th scope="col">Centro</th><th scope="col">Nombre</th><th scope="col" class="num">Devengado</th></tr></thead>
          <tbody>${porCentro}</tbody></table></div></div>
    </div>
    ${rep.detalle_individual ? `
    <div class="tarjeta"><h3 style="margin-top:0">Detalle por trabajador (rol Nómina)</h3>
      <p style="color:var(--tinta-suave)">La identidad se descifra solo para su sesión; en la base viaja
        cifrada con AES-256-GCM (Ley 149/2022).</p>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Detalle individual de la nómina</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Trabajador</th><th scope="col">Centro</th>
          <th scope="col" class="num">Devengado</th><th scope="col" class="num">Retenciones</th>
          <th scope="col" class="num">Neto</th><th scope="col">Conceptos</th></tr></thead>
        <tbody>${lineas || '<tr><td colspan="7">Sin líneas.</td></tr>'}</tbody>
      </table></div></div>` : `
    <div class="tarjeta"><h3 style="margin-top:0">Vista agregada</h3>
      <p class="login-nota">Su rol (<b>${esc(SESION.rol)}</b>) ve totales por concepto y centro de costo.
        Los nombres, identidades y salarios individuales requieren el rol <b>Nómina</b> (Ley 149/2022,
        principio de mínimo necesario).</p></div>`}` : ""}
    <div class="tarjeta"><h3 style="margin-top:0">Catálogo de conceptos firmado</h3>
      <div class="tabla-envoltura"><table class="tabla mini">
        <caption class="sr-only">Conceptos salariales y retenciones con su tasa vigente</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Concepto</th><th scope="col">Tipo</th>
          <th scope="col">Tasa vigente</th><th scope="col">Firma</th></tr></thead>
        <tbody>${conceptosCat}</tbody></table></div>
      <p class="login-nota">Las tasas rigen desde su fecha de vigencia y la historia nunca se edita:
        una nómina contabilizada permanece intacta aunque cambie la tasa.</p>
    </div>`;
  const sel = $("#no-mes");
  if (sel) sel.onchange = () => { location.hash = `#nomina/${sel.value}`; };
  const bProcesar = $("#no-procesar");
  if (bProcesar) bProcesar.onclick = async () => {
    try {
      await api("/v1/nomina/procesar", { method: "POST", body: JSON.stringify({ anio, mes }) });
      toast(`Nómina de ${MESES[mes]} procesada con las tasas vigentes.`, "ok");
      enrutador();
    } catch (e) { toast(e.message, "error", e.ayuda); }
  };
  const bCont = $("#no-contabilizar");
  if (bCont) bCont.onclick = () => abrirModal("Aprobar y contabilizar nómina", `
      <p class="login-nota">Emite el comprobante con <b>gastos por centro de costo</b> y
        <b>pasivos por pagar</b> (retenciones + neto). Una nómina contabilizada no se recalcula.</p>
      <p class="login-nota">Período: ${MESES[mes]} ${anio} · devengado ${fmt(rep.total_devengado)} ·
        neto ${fmt(rep.total_neto)} CUP.</p>`,
      async () => {
        const resp = await api(`/v1/nomina/${rep.id}/contabilizar`, { method: "POST", body: "{}" });
        toast(`Nómina contabilizada · asiento ${resp.comprobante_etiqueta}`, "ok");
        enrutador();
      }, "Contabilizar");
  const bTasa = $("#no-tasa");
  if (bTasa) bTasa.onclick = () => abrirModal("Publicar cambio de tasa", `
    <p class="login-nota">La nueva tasa rige <b>desde su fecha de vigencia</b>; la nómina de un mes
      ya contabilizado permanece intacta (escenario 2 del feature).</p>
    <div class="rejilla form-rejilla">
      <label class="campo"><span>Concepto *</span>
        <select id="nt-concepto">${(conceptos.conceptos || []).map((c) =>
          `<option value="${esc(c.codigo)}">${esc(c.codigo)} · ${esc(c.nombre)}</option>`).join("")}</select></label>
      <label class="campo"><span>Vigente desde *</span><input id="nt-desde" type="date" value="${hoy}" required></label>
      <label class="campo"><span>Tasa (%) *</span><input id="nt-tasa" inputmode="decimal" placeholder="6.00" required></label>
      <label class="campo"><span>Fuente</span><input id="nt-fuente" placeholder="Resolución / Gaceta Oficial"></label>
    </div>`,
    async () => {
      await api("/v1/nomina/tasas", { method: "POST", body: JSON.stringify({
        concepto: $("#nt-concepto").value, vigente_desde: $("#nt-desde").value,
        tasa_bp: Math.round(parseFloat(String($("#nt-tasa").value).replace(",", ".")) * 100),
        fuente: $("#nt-fuente").value || "publicación oficial" }) });
      toast("Tasa publicada: rige desde su fecha de vigencia.", "ok");
      enrutador();
    }, "Publicar tasa");
  const bExp = $("#no-exportar");
  if (bExp) bExp.onclick = () => abrirModal("Exportar datos personales (Ley 149/2022)", `
    <p class="login-nota">La entrega sigue el <b>principio de mínimo necesario</b>: identidad enmascarada,
      sin salarios individuales. La finalidad queda registrada en la bitácora encadenada.</p>
    <label class="campo"><span>Finalidad del acceso *</span>
      <input id="nx-finalidad" placeholder="Auditoría anual de nómina para la ONAT (expediente…)" required></label>`,
    async () => {
      const resp = await api("/v1/nomina/exportar-datos", { method: "POST", body: JSON.stringify({
        finalidad: $("#nx-finalidad").value.trim() }) });
      toast(`Exportación registrada: ${resp.registros} trabajadores · Ley 149/2022.`, "ok");
      enrutador();
    }, "Exportar");
  if (rolNomina) await pintarTrabajadores();
};

// pintarTrabajadores — tarjeta solo para el rol Nómina: identidad descifrada
// en sesión y alta de trabajadores con cifrado inmediato en el Core.
async function pintarTrabajadores() {
  const cont = document.createElement("div");
  cont.id = "tarjeta-trabajadores";
  $("#vista").appendChild(cont);
  try {
    const { trabajadores } = await api("/v1/nomina/trabajadores");
    const filas = (trabajadores || []).map((t) => `
      <tr><td class="codigo">${esc(t.codigo)}</td><td>${esc(t.nombre)}</td><td>${esc(t.ci)}</td>
        <td>${esc(t.cargo)}</td><td>${esc(t.centro)}</td>
        <td class="num">${fmt(t.salario_basico)}</td>
        <td>${t.estado === "activo" ? '<span class="chip registrado">activo</span>' : '<span class="chip contrapartido">inactivo</span>'}</td></tr>`).join("");
    cont.innerHTML = `
      <h3 style="margin-top:0">Trabajadores (identidad cifrada en la base)</h3>
      <div class="tabla-envoltura"><table class="tabla">
        <caption class="sr-only">Trabajadores activos con salario básico</caption>
        <thead><tr><th scope="col">Código</th><th scope="col">Nombre</th><th scope="col">CI</th>
          <th scope="col">Cargo</th><th scope="col">Centro</th><th scope="col" class="num">Salario básico</th>
          <th scope="col">Estado</th></tr></thead>
        <tbody>${filas || '<tr><td colspan="7">Sin trabajadores.</td></tr>'}</tbody>
      </table></div>
      <div class="acciones" style="margin-top:12px">
        <button class="btn primario" id="btn-nuevo-trabajador">+ Nuevo trabajador</button>
      </div>`;
    $("#btn-nuevo-trabajador").onclick = () => abrirModal("Nuevo trabajador", `
      <p class="login-nota">El nombre y la carnet de identidad se cifran con AES-256-GCM <b>antes</b> de
        tocar la base: el almacén nunca los ve en claro (Ley 149/2022).</p>
      <div class="rejilla form-rejilla">
        <label class="campo"><span>Código *</span><input id="tb-codigo" placeholder="TRAB-004" required></label>
        <label class="campo"><span>Nombre completo *</span><input id="tb-nombre" placeholder="Nombre y apellidos" required></label>
        <label class="campo"><span>Carnet de identidad (11 dígitos) *</span><input id="tb-ci" inputmode="numeric" placeholder="91012345678" required></label>
        <label class="campo"><span>Cargo</span><input id="tb-cargo" placeholder="Cocinera auxiliar"></label>
        <label class="campo"><span>Centro</span>
          <select id="tb-centro">${CATALOGO.centros.map((c) => `<option value="${esc(c.codigo)}">${esc(c.nombre)}</option>`).join("")}</select></label>
        <label class="campo"><span>Salario básico (CUP) *</span><input id="tb-salario" inputmode="decimal" placeholder="3800.00" required></label>
      </div>`,
      async () => {
        await api("/v1/nomina/trabajadores", { method: "POST", body: JSON.stringify({
          codigo: $("#tb-codigo").value.trim(), nombre: $("#tb-nombre").value.trim(),
          ci: $("#tb-ci").value.trim(), cargo: $("#tb-cargo").value.trim() || "trabajador",
          centro: $("#tb-centro").value, salario_basico: $("#tb-salario").value.trim() }) });
        toast("Trabajador registrado: identidad cifrada en reposo.", "ok");
        enrutador();
      }, "Registrar");
  } catch (e) {
    cont.innerHTML = `<p class="login-nota">Listado de trabajadores disponible solo para el rol Nómina.</p>`;
  }
}

// ═══════════════ VISTA: Ayuda ═══════════════

VISTAS.ayuda = async () => {
  $("#vista").innerHTML = `
  <div class="tarjeta"><h3>Cómo probar todo el MVP (recorrido sugerido, 25 minutos)</h3>
  <ol style="line-height:1.9">
    <li><b>Panel</b>: KPIs del año, ventas del mes, facturas vencidas, gráfico ingresos/gastos, períodos (enero–noviembre cerrados, diciembre abierto), bitácora íntegra.</li>
    <li><b>Nuevo comprobante</b>: intente registrar uno descuadrado — el botón se desactiva y el Core explica (INV-CUADRE). Ponga fecha de noviembre (INV-PERIODO). Agregue una línea en EUR (INV-TASA). Luego cuadre uno real y regístrelo: verá etiqueta CB-2026-XXXX y sello SHA-256.</li>
    <li><b>Nueva factura</b>: elija <b>venta a crédito</b> para el cliente C-0142, agregue líneas del catálogo (el producto autocompleta precio y cuenta) y mire el <b>asiento automático previsto</b>: Dr Cuentas por cobrar, Cr Ingresos. Pruebe con moneda USD (tasa a congelar) o al contado (cae directo a la caja). Emita: la numeración sigue la serie autorizada A01-2026 sin huecos.</li>
    <li><b>Facturas → detalle</b>: abra la factura del 3 de noviembre (5 000,00 CUP, 45 días): saldo 2 000,00 tras el cobro parcial, banda <span class="banda b31">31-60</span>. Pulse <b>Registrar cobro</b> (el medio se limita a la moneda de la factura) y siga el enlace al <b>asiento</b>: la trazabilidad completa factura → asiento → bitácora. Pruebe anular una factura sin cobros: genera contrapartida y el número no se reutiliza.</li>
    <li><b>Cobros y pagos</b>: todos los movimientos de tesorería del año, cada uno con su factura y su asiento a un clic.</li>
    <li><b>Finanzas</b>: la matriz de antigüedad por bandas (0-30 / 31-60 / 61-90 / +90) por cliente y moneda; abajo, la verificación en vivo: <b>facturas pendientes = submayor</b> para las cuentas 11301000, 11302000, 41100000 y 41200000 (escenario 3 de facturacion.feature). Posición de tesorería por caja/banco y moneda, y flujo de efectivo mensual.</li>
    <li><b>Comprobantes → detalle</b>: abra el «utensilios (tercero mal puesto)» y pulse <b>Emitir contrapartida</b>. Intentar borrar un registrado devuelve INV-INMUT.</li>
    <li><b>Mayor</b>: abra 11301000 y vea cada factura y cobro; filtre por tercero C-0142.</li>
    <li><b>Informes</b>: sumas y saldos, balance general (A = P + Pt), estado de resultados y <b>flujo de efectivo</b>. Exporte CSV o imprima a PDF.</li>
    <li><b>Cierre</b>: la lista bloquea con 3 pendientes de diciembre (409). Clasifique las 2 conciliaciones, registre el borrador, cierre diciembre, luego el asistente: cancelación → estados → congelar (aparece el ejercicio 2027).</li>
    <li><b>Tasas</b>: publique una tasa nueva; los movimientos viejos conservan la suya (tasa congelada).</li>
    <li><b>Sincronización · Respaldo · Bitácora</b>: paquete demo firmado (idempotente, rechaza el falsificado), respaldo cifrado, cadena SHA-256 íntegra. Cambie el usuario a <b>marisol (Auditor)</b> y trate de registrar o facturar: Permiso denegado + bitácora.</li>
    <li><b>Validador BDD</b>: dispare cada error canónico, incluidos los de facturación (INV-FACTURA, INV-COBRO), y vea el 422 con el identificador exacto.</li>
  </ol></div>

  <div class="tarjeta" style="margin-top:16px"><h3>Auditoría de usabilidad: las 10 heurísticas de Nielsen, criterio por criterio</h3>
  <div class="aviso">Revisión sistemática del diseño completo (núcleo contable + facturación + finanzas). Cada criterio indica <b>dónde se cumple</b> y qué principio de Norman lo respalda.</div>
  <div class="tabla-envoltura"><table>
  <thead><tr><th style="width:220px">Heurística</th><th>Evidencia en Balanza</th></tr></thead><tbody>
  <tr><td><b>1 · Visibilidad del estado del sistema</b></td><td>Cuadre en vivo con Δ en el editor de comprobantes; totales, líneas y estado «✓ Lista para emitir» en el editor de facturas; toasts con el identificador INV-* de cada acción; chips de estado en factura/comprobante/período; KPI de cartera y vencidas en Panel y Facturas; indicador de outbox pendiente; sello SHA-256 visible tras registrar.</td></tr>
  <tr><td><b>2 · Correspondencia con el mundo real</b></td><td>Lenguaje del contador cubano: comprobante, submayor, mayor, sumas y saldos, contrapartida, cierre, catálogo firmado, serie autorizada A01-2026, antigüedad de saldos. La factura reproduce el documento comercial real (empresa, NIF, cliente, vencimiento) e importa en formato 9 220,00. Ningún término de software sin traducción al dominio.</td></tr>
  <tr><td><b>3 · Control y libertad del usuario</b></td><td>Borradores descartables; contrapartida en vez de edición destructiva (ADR-004); anulación de factura con motivo auditable; cobros parciales; reapertura de período con autorización; «← Volver» y cancelar en todos los modales; re-siembra del escenario para repetir la demo.</td></tr>
  <tr><td><b>4 · Consistencia y estándares</b></td><td>Los mismos chips, tablas, fechas dd/mm/aaaa e importes con separador fino en las 18 vistas; el identificador INV-* es idéntico en UI, API, pruebas BDD y documentación; el patrón «editor con líneas + pie de totales + diagnóstico» se repite en comprobante y factura; los enlaces a asiento aparecen siempre junto a la cifra que originan.</td></tr>
  <tr><td><b>5 · Prevención de errores</b></td><td>El botón Registrar/Emitir se desactiva sin cuadre o con invariantes violadas; débito y crédito se excluyen por línea; el medio de cobro se restringe a la moneda de la factura; el cobro no puede exceder el saldo (INV-COBRO); autocompletado solo con cuentas imputables y productos del catálogo; validación en vivo contra el Core (la misma ruta del registro: prevención, no solo detección).</td></tr>
  <tr><td><b>6 · Reconocimiento antes que recuerdo</b></td><td>Autocompletado de cuentas/terceros/productos con nombre, precio y naturaleza; el editor muestra qué exige cada cuenta (tercero/centro) y qué asiento generará la factura; navegación siempre visible y agrupada por el flujo real (Operar → Vender y cobrar → Analizar → Ciclo contable → Supervisar); las bandas de antigüedad se ven, no se calculan mentalmente.</td></tr>
  <tr><td><b>7 · Flexibilidad y eficiencia</b></td><td><span class="tecla">Ctrl</span>+<span class="tecla">Enter</span> registra el comprobante; Enter agrega líneas; el producto autocompleta el precio; filtros por tipo/estado/tercero/fecha en facturas y comprobantes; drill-down de una clicada: cifra → mayor → asiento → bitácora; CSV para llevarse cualquier informe.</td></tr>
  <tr><td><b>8 · Estética y diseño minimalista</b></td><td>Sin decoración gratuita: una acentuación de color por estado (verde ok, ámbar pendiente, rojo error/vencido, violeta anulado); densidad de información contable con jerarquía tipográfica; cero CDNs, cero fuentes externas (offline-first real); la vista de impresión deja solo el documento. Cumple WCAG 2.2 AA: contraste ≥ 4,5:1 en texto y chips, foco visible en todo control, objetivos de toque ≥ 24 px, diálogo con trampa de foco y cierre por Esc, menú deslizante en móvil.</td></tr>
  <tr><td><b>9 · Ayudar a diagnosticar y recuperar errores</b></td><td>Cada 422 trae el INV-*, el importe exacto del descuadre, el saldo real de la factura y el campo <b>ayuda</b> con QUÉ HACER («publique primero la tasa…», «revierta primero los cobros…»); nada de «error inesperado»; el Validador BDD permite disparar cada error a propósito.</td></tr>
  <tr><td><b>10 · Ayuda y documentación</b></td><td>Esta página: recorrido guiado por el flujo completo, auditoría heurística visible y límites honestos; avisos contextuales en cada vista explican la regla de negocio local (tasa congelada, solo anexión, numeración sin huecos).</td></tr>
  </tbody></table></div></div>

  <div class="tarjeta" style="margin-top:16px"><h3>Principios de diseño de Don Norman en Balanza</h3>
  <div class="tabla-envoltura"><table>
  <thead><tr><th style="width:220px">Principio</th><th>Cómo se aplica</th></tr></thead><tbody>
  <tr><td><b>Visibilidad y retroalimentación</b></td><td>Toda acción tiene respuesta inmediata e informativa: toast + INV-* + re-render con el nuevo estado; las cifras se recalculan en vivo (cuadre, totales, asiento previsto) antes de comprometer nada.</td></tr>
  <tr><td><b>Correspondencia (mapping)</b></td><td>La navegación replica el flujo real de la cafetería (operar → vender → cobrar → analizar → cerrar); el stepper del cierre replica el ritual contable cubano; el asiento previsto muestra la correspondencia factura ↔ libro antes de emitir.</td></tr>
  <tr><td><b>Restricción (constraint)</b></td><td>La estructura del dominio impide el error antes que la UI lo oculte: períodos cerrados, monedas sin tasa, cobros sobre saldos, medios por moneda, cuentas de grupo no imputables. El botón correcto simplemente no se puede pulsar.</td></tr>
  <tr><td><b>Affordance</b></td><td>Los botones primarios invitan a la acción canónica; los enlaces subrayados conducen a la trazabilidad; los chips comunican estado sin leer; los campos deshabilitados (medio/vence según condición) muestran qué aplica.</td></tr>
  <tr><td><b>Modelo conceptual</b></td><td>Uno solo, en todas partes: «el libro es de solo anexión; el documento comercial genera su asiento; todo queda sellado y auditado». La UI nunca contradice el modelo (no existe «editar factura», existe anular con contrapartida).</td></tr>
  </tbody></table></div></div>

  <div class="tarjeta" style="margin-top:16px"><h3>Límites honestos del MVP (frente a la suite D1–D8)</h3>
  <ul style="line-height:1.8">
    <li><b>Autenticación</b>: selector de usuarios sin contraseñas; la producción usa argon2id + sesiones con expiración (D5). Los roles SÍ operan: Auditor de solo lectura, solo Administrador reabre.</li>
    <li><b>Facturación</b>: series A01/C01-2026 con numeración sin huecos, cobros parciales, antigüedad por bandas y cuadre contra submayores. Pendiente de iteración: notas de crédito, plantilla PDF oficial de la ONAT y facturas en USD con ITF/derechos aduanales específicos.</li>
    <li><b>Catálogo</b>: PUC demo coherente con las features; el oficial del MINFP entra como catálogo firmado (ADR-006) sin cambios de código. Precios de catálogo en una sola moneda (el precio se ajusta por línea).</li>
    <li><b>Sync</b>: firma Ed25519 real e idempotencia real; el cifrado del paquete y el ACK firmado quedan para la iteración 2.</li>
    <li><b>Respaldo</b>: AES-256-GCM con KDF SHA-256 simplificada (producción: argon2id); la restauración verifica y no sustituye la base viva en el demo.</li>
    <li><b>Módulos</b>: inventario, nómina y activos (alta/baja) son los siguientes bounded contexts del monolito modular (ADR-001); aquí el núcleo contable + depreciación + facturación/tesorería.</li>
    <li><b>Arquitectura</b>: hexágono real (dominio → puertos → servicios → adaptadores SQLite/HTTP), libro de solo anexión, bitácora encadenada, outbox, proyecciones recalculables, migraciones embebidas: los ADR-001…010 del D3 ejecutándose.</li>
  </ul></div>`;
};

// Identidad: botones Clave y Salir de la cabecera (delegación permanente).
document.addEventListener("click", async (e) => {
  if (e.target.closest("#btn-salir")) { await cerrarSesion(); }
  else if (e.target.closest("#btn-clave")) { location.hash = "#cambioclave"; }
});

// ═══════════════ Arranque ═══════════════
iniciar().catch((e) => {
  document.body.innerHTML = `<div style="padding:40px;font-family:sans-serif">
    <h2>Balanza no pudo iniciar</h2><p>${esc(e.message)}</p>
    <p>¿Está el Core corriendo? Ejecute: <code>./balanza</code> y recargue.</p></div>`;
});
