// Interfaz común de la app y de la web. `motor` es distinto en cada una.
"use strict";
const $ = id => document.getElementById(id);
const crea = (tipo, datos = {}, ...hijos) => {
  const e = document.createElement(tipo);
  for (const [k, v] of Object.entries(datos)) k in e ? e[k] = v : e.setAttribute(k, v);
  e.append(...hijos.filter(h => h != null && h !== false));
  return e;
};
const dibujo = (id, clase) => {
  const s = document.createElementNS("http://www.w3.org/2000/svg", "svg"), u = document.createElementNS(s.namespaceURI, "use");
  u.setAttribute("href", "#" + id); s.append(u); s.setAttribute("aria-hidden", "true");
  if (clase) s.setAttribute("class", clase);
  return s;
};
const boton = (texto, clase, alPulsar) => crea("button", {type: "button", className: clase, onclick: alPulsar}, texto);
const rojo = (texto, alPulsar) => { const b = boton("", "rojo", alPulsar); b.append(dibujo("estrella"), texto, dibujo("estrella")); return b; };
const ROMANO = ["", "I", "II", "III", "IV", "V", "VI", "VII"];

let vista = null, foto = "", enCuadro = "", ajeno = false;

const TEXTOS = {
  "japones": ["En japonés", "Cierra Vita3K y pulsa el botón. Tu original se guarda al lado."],
  "castellano": ["En castellano", "Todo listo. Abre Vita3K y a jugar."],
  "anterior": ["Hay una versión nueva", "Puedes actualizar sin perder nada."],
  "posterior": ["Tienes una más nueva", "Puedes cambiar a la elegida o dejarlo así."],
  "a-medias": ["Instalación a medias", "Pulsa el botón y la termino."],
  "desconocido": ["Con otro parche", "Pulsa el botón y busco tu original japonés."],
  "sin-parche": ["Sin traducir todavía", "Cuando salga, aparecerá aquí solo."],
  "archivo": ["Hay traducción", "Elige el ZIP del juego o sus archivos .cpk japoneses."],
  "archivo-nuevo": ["Hay una versión nueva", "Elige tu ZIP japonés o sus .cpk y te doy la nueva."],
  "falta": ["No lo encuentro", "Elige la carpeta de Vita3K."],
};

// Lista para elegir versión: la estable, la beta o un archivo de la persona.
function versiones(j) {
  const l = j.versiones || [];
  if (!l.length) return null;
  const estable = l.find(v => v.canal === "estable" && v.enLinea), nueva = l.find(v => v.enLinea);
  const beta = nueva?.canal === "pre" && nueva; // solo si es más nueva que la estable
  // Mientras no hay estable, la beta es lo que sale por defecto, y al llegar la estable se pasa a ella.
  const suya = j.elegida !== "pruebas" && j.elegida, marcada = suya || (beta && (j.elegida || !estable) ? "pruebas" : "");
  const op = (value, texto, disabled) => crea("option", {value, disabled, selected: value === marcada}, texto);
  const s = crea("select", {className: "version", disabled: !!vista.trabajo, ariaLabel: "Versión de la traducción de " + j.nombre, onchange: async e => {
      if (e.target.value === "*") { e.target.value = marcada; return elegir(j, true); }
      const r = await motor.version(j.id, estable ? e.target.value : "");
      if (!r.bien) { cuadro("", "No he podido seguir", r.texto, boton("Cerrar", "claro", cierra)); e.target.value = marcada; }
    }},
    op("", estable ? `Estable (recomendada): ${estable.nombre}` : "Estable: aún no hay", !estable),
    op("pruebas", beta ? `Beta (en pruebas): ${beta.nombre}` : "Beta: ahora no hay", !beta),
    suya && op(suya, `Tu archivo (.xdelta): ${suya}`),
    op("*", `Tu archivo (.xdelta): elegir${suya ? " otro" : ""}…`));
  s.dataset.id = j.id + "version";
  return crea("label", {className: "elige"}, "Versión", s);
}

function tarjeta(j) {
  const [titulo, texto] = j.estado === "falta" && vista.buscando ? ["Buscando…", "Miro los sitios donde suele estar Vita3K."] : TEXTOS[j.estado];
  const instala = ["japones", "anterior", "posterior", "a-medias", "desconocido", "archivo", "archivo-nuevo"].includes(j.estado);
  const vuelve = ["castellano", "anterior", "posterior", "a-medias", "desconocido"].includes(j.estado) && j.originales;
  const li = crea("li", {className: "juego" + (j.estado === "sin-parche" ? " nada" : j.estado === "castellano" ? " pone" : "")},
    ...["e1", "e2", "e3", "e4"].map(c => dibujo("esquina", "e " + c)),
    crea("p", {className: "numero"}, ["Juego " + (ROMANO[j.numero] || j.numero), j.tipo].filter(Boolean).join(" · ")),
    crea("h3", {className: "inicial"}, j.nombre),
    crea("p", {className: "sub"}, [j.subtitulo, j.puesta && "Tienes la " + j.puesta, j.hecha && "Aquí hiciste la " + j.hecha].filter(Boolean).join(" · ")),
    crea("p", {className: "estado"}, crea("b", {}, titulo), texto), versiones(j));
  if (j.rutas.length > 1 && j.estado !== "sin-parche")
    li.append(crea("select", {ariaLabel: "Carpeta de " + j.nombre, onchange: e => motor.carpeta(e.target.value)},
      ...j.rutas.map(r => crea("option", {value: r, selected: r === j.ruta}, r))));
  const suyo = b => { b.dataset.id = j.id + b.textContent; b.disabled = !!vista.trabajo; return b; };
  if (instala) {
    const b = suyo(rojo(j.estado === "anterior" ? "Actualizar" : j.estado === "posterior" ? "Cambiar" : j.estado === "a-medias" ? "Terminar" : j.estado.startsWith("archivo") ? "Elegir archivo" : "Instalar", () => hacer(j, "instalar")));
    b.ariaLabel = b.textContent + " " + j.nombre;
    li.append(b);
  }
  if (vuelve) {
    const b = suyo(boton("Volver al japonés", instala ? "enlace" : "claro", () => hacer(j, "restaurar")));
    b.ariaLabel = "Volver al japonés en " + j.nombre;
    li.append(b);
  }
  return li;
}

// Avisos de arriba: launcher nuevo y traducciones nuevas.
function novedades(v) {
  const l = [], n = v.launcher, aviso = (texto, ...b) => l.push(crea("div", {className: "novedad"}, crea("p", {}, texto), ...b));
  const quieto = b => { b.disabled = !!v.trabajo; return b; };
  if (n?.nueva) {
    const enlace = t => crea("a", {className: n.modo === "mano" ? "claro" : "", href: n.pagina, target: "_blank", rel: "noopener noreferrer"}, t);
    aviso(crea("span", {}, crea("b", {}, "Hay una versión nueva del launcher. "), `Tienes la ${n.version} y ha salido la ${n.nueva}. `, n.modo !== "mano" && enlace("Qué cambia")),
      n.modo === "mano" ? enlace("Descargar") : quieto(rojo("Actualizar el launcher", nuevoLauncher)));
  }
  const j = v.juegos.filter(x => x.estado === "anterior");
  if (j.length) aviso(crea("span", {}, crea("b", {}, "Hay traducción nueva. "), new Intl.ListFormat("es").format(j.map(x => x.nombre)) + "."),
    quieto(rojo(j.length > 1 ? `Actualizar los ${j.length} juegos` : "Actualizar el juego", () => todos(j))));
  const w = v.juegos.filter(x => x.estado === "archivo-nuevo");
  if (w.length) aviso(crea("span", {}, crea("b", {}, "Hay traducción nueva. "), new Intl.ListFormat("es").format(w.map(x => x.nombre)) + ". Elige abajo tu juego japonés y te la preparo."));
  if (v.vc) {
    const hay = v.vc.tienes;
    aviso(crea("span", {}, crea("b", {}, hay ? "Hay un Visual C++ más nuevo. " : "Falta Visual C++. "),
      hay ? `Tienes el ${hay} y ha salido el ${v.vc.nueva}. Conviene tenerlo al día, pero no corre prisa.` : "Es un componente gratuito de Microsoft y Vita3K no se abre sin él."),
      crea("div", {className: "dos"}, quieto(hay ? boton("Actualizarlo", "claro", visualCpp) : rojo("Instalarlo", visualCpp)), hay && quieto(boton("Ahora no", "enlace", () => motor.vc(true)))));
  }
  $("novedades").replaceChildren(...l);
  $("version").textContent = n ? `Launcher ${n.version}.` : "";
}

const deMicrosoft = (href, t, className = "") => crea("a", {className, href, target: "_blank", rel: "noopener noreferrer"}, t);
const PAGINA_VC = "https://learn.microsoft.com/es-es/cpp/windows/latest-supported-vc-redist";

function visualCpp() {
  const {nueva} = vista.vc;
  if (!nueva) return cuadro("", "Descárgalo de Microsoft", "No he podido preguntar cuál es la última versión. Este enlace descarga siempre la más reciente. Ábrelo, instálalo y vuelve a abrir el launcher.",
    deMicrosoft("https://aka.ms/vc14/vc_redist.x64.exe", "Descargar", "claro"), boton("Cerrar", "claro", cierra));
  cuadro("", "Instalar Visual C++", [crea("p", {}, `Descargo de Microsoft el paquete v14 para x64, versión ${nueva}, y abro su instalador. Windows te pedirá permiso. Cierra antes Vita3K.`),
    crea("p", {}, "Al instalarlo aceptas sus condiciones, que están en la ", deMicrosoft(PAGINA_VC, "página de Microsoft"), ".")],
    rojo("Instalar", async () => {
      progreso({accion: "vc", paso: "Preparando", pct: 0});
      let r;
      try { r = await motor.vc(); } catch { r = {texto: "El launcher se ha cerrado. Ábrelo otra vez."}; }
      if (r.bien) cuadro("", "Visual C++ instalado", r.texto, rojo("Vale", cierra));
      else cuadro("", /^Cancelado/.test(r.texto) ? "Cancelado" : "No he podido instalarlo", r.texto, deMicrosoft(PAGINA_VC, "Página de Microsoft", "claro"), boton("Cerrar", "claro", cierra));
    }), boton("Ahora no", "claro", cierra));
}

async function todos(l) {
  for (const j of l) if (!await hacer(j, "instalar", false, null, l.length > 1)) return;
  if (l.length > 1) cuadro("", "¡Listo, al día!", `He actualizado ${l.length} juegos. Tus partidas siguen ahí.`, rojo("Vale", cierra));
}

async function nuevoLauncher() {
  const winget = vista.launcher.modo === "winget";
  progreso({accion: "launcher", paso: "Preparando", pct: 0});
  let r;
  try { r = await motor.actualizar(); } catch { r = {texto: "El launcher se ha cerrado. Ábrelo otra vez."}; }
  if (r.bien && r.ir) { enCuadro = "fin"; location.replace(r.ir); }
  else if (r.bien) cuadro("fin", "Actualizando con winget", "Este launcher se cierra y winget pone el nuevo. Se abrirá solo en otra ventana: ya puedes cerrar esta.");
  else cuadro("", /^Cancelado/.test(r.texto) ? "Cancelado" : "No he podido actualizar", r.texto,
    ...(winget ? [] : [crea("a", {className: "claro", href: vista.launcher.pagina, target: "_blank", rel: "noopener noreferrer"}, "Ver la descarga")]), boton("Cerrar", "claro", cierra));
}

function pinta(v) {
  const primera = !vista, t = v.trabajo;
  vista = v;
  // Al recargar la página se retoma el progreso; si no, un aviso atrasado no reabre el cuadro.
  if (t && primera) { ajeno = true; progreso(t); }
  else if (t && enCuadro === "trabajo") progreso(t);
  else if (!t && ajeno) { ajeno = false; if (enCuadro === "trabajo") cierra(); }
  const n = JSON.stringify([v.juegos, v.buscando, v.nota, v.launcher, v.vc, !!t]);
  if (n === foto) return;
  foto = n;
  const foco = document.activeElement?.dataset?.id;
  novedades(v);
  $("juegos").replaceChildren(...v.juegos.map(tarjeta));
  if (foco) document.querySelector(`[data-id="${CSS.escape(foco)}"]`)?.focus();
  const hay = v.juegos.filter(j => j.ruta).length;
  $("resumen").textContent = hay ? (hay === 1 ? "He encontrado 1 juego." : `He encontrado ${hay} juegos.`)
    : v.buscando ? "Buscando tus juegos…" : v.modo === "web" ? "Elige tu juego:" : "No he encontrado Vita3K. Elige tú la carpeta.";
  $("nota").hidden = !v.nota;
  $("nota").textContent = v.nota || "";
}

// ---- cuadros ----------------------------------------------------------------

function cuadro(que, titulo, cuerpo, ...botones) {
  enCuadro = que;
  $("titulo").textContent = titulo;
  $("cuerpo").replaceChildren(...[cuerpo].flat());
  $("botones").replaceChildren(...botones);
  if (!$("cuadro").open) $("cuadro").showModal();
}
const cierra = () => { enCuadro = ""; $("cuadro").close(); };
$("cuadro").addEventListener("cancel", e => { if (enCuadro === "trabajo" || enCuadro === "fin") e.preventDefault(); else enCuadro = ""; });

function progreso(t) {
  if (enCuadro === "trabajo") {
    $("paso").textContent = t.paso + "…";
    $("cifra").textContent = t.pct + " %";
    $("avance").value = t.pct;
    if (t.accion === "vc" && t.pct >= 85) $("botones").replaceChildren(); // ya manda el instalador de Microsoft
    return;
  }
  const j = vista.juegos.find(x => x.id === t.id);
  cuadro("trabajo", (t.accion === "vc" ? "Instalando Visual C++" : t.accion === "launcher" ? "Actualizando el launcher" : t.accion === "restaurar" ? "Volviendo al japonés" : t.accion === "descargar" ? "Preparando" : "Instalando") + (j ? ": " + j.nombre : ""),
    [crea("p", {id: "paso", role: "status"}, t.paso + "…"), crea("progress", {id: "avance", max: 100, value: t.pct, ariaLabel: "Progreso"}), crea("p", {id: "cifra"}, t.pct + " %")],
    boton("Cancelar", "claro", e => { e.target.disabled = true; motor.cancelar(); }));
}

// Devuelve si ha salido bien. Con «sigue» no enseña el cuadro final, porque viene otro juego detrás.
async function hacer(j, accion, admin, original, sigue) {
  progreso({id: j.id, accion, paso: "Preparando", pct: 0});
  let r;
  try { r = await (original ? motor.original(j.id, original) : motor.hacer(j.id, accion, admin)); }
  catch { r = {texto: "El launcher se ha cerrado. Ábrelo otra vez: si algo quedó a medias, lo arregla solo."}; }
  if (r.bien) {
    if (sigue) return true;
    cuadro("", accion === "restaurar" ? "Vuelve a estar en japonés" : "¡Listo, en castellano!",
      r.texto || (accion === "restaurar" ? "He dejado tu archivo original en su sitio. Tus partidas siguen ahí." : "Abre Vita3K y a jugar. Tus partidas siguen ahí. Desde aquí puedes volver al japonés cuando quieras."),
      rojo("Vale", cierra));
    return true;
  }
  const b = [];
  if (r.admin) b.push(rojo("Dar permiso y seguir", () => hacer(j, accion, true)));
  else if (/original/.test(r.texto) && !/descartado/.test(r.texto)) b.push(rojo("Elegir el original", () => elegir(j)));
  cuadro("", r.admin ? "Hace falta un permiso" : /^Cancelado/.test(r.texto) ? "Cancelado" : "No he podido seguir", r.texto, ...b, boton("Cerrar", "claro", cierra));
}

// Elegir una carpeta, el archivo original de un juego (si se pasa j) o un parche suyo.
async function elegir(j, parche) {
  if (motor.elegir) return motor.elegir(j, hacer, cuadro, cierra, parche);
  const campo = crea("input", {type: "text", ariaLabel: "Dirección de la carpeta", spellcheck: false});
  const lista = crea("ul", {className: "lista"});
  const aviso = crea("p", {role: "status"});
  let turno = 0;
  const ve = async dir => {
    const mio = ++turno, l = await motor.listar(dir, j?.id, parche);
    if (mio !== turno) return;
    aviso.textContent = l.texto || "";
    if (l.texto) return;
    campo.value = l.dir;
    const une = n => l.dir.replace(/[\\/]$/, "") + (l.dir.includes("\\") ? "\\" : "/") + n;
    const fila = (t, f, c = "") => crea("li", {}, boton(t, c, f));
    lista.replaceChildren(...[
      ...(l.archivos || []).map(n => fila("Usar " + n, () => parche ? usaParche(une(n)) : hacer(j, "instalar", false, une(n)), "bueno")),
      l.padre && fila("↑ Carpeta de arriba", () => ve(l.padre)),
      ...l.sitios.filter(s => s !== l.dir && !l.dir.startsWith(s)).map(s => fila("⌂ " + s, () => ve(s))),
      ...(l.carpetas || []).map(n => fila(n, () => ve(une(n)))),
    ].filter(Boolean));
    lista.scrollTop = 0;
  };
  const usaParche = async f => {
    aviso.textContent = "Comprobando el parche…";
    const r = await motor.parche(j.id, f);
    if (!r.bien) aviso.textContent = r.texto;
    else cuadro("", "Parche reconocido", r.texto + " La he dejado elegida.", rojo("Instalar", () => hacer(j, "instalar")), boton("Ahora no", "claro", cierra));
  };
  campo.onkeydown = e => { if (e.key === "Enter") ve(campo.value.trim()); };
  const usar = rojo("Usar esta carpeta", async () => {
    const r = await motor.carpeta(campo.value.trim());
    r.bien ? cierra() : aviso.textContent = r.texto;
  });
  cuadro("elegir", parche ? "Elige el parche" : j ? "Busca el original japonés" : "Elige la carpeta de Vita3K",
    [crea("p", {}, parche ? "Entra en la carpeta donde guardaste el .xdelta. Compruebo de qué versión es antes de usarlo." : j ? "Entra en la carpeta donde lo guardaste. Los archivos que pueden valer salen en rojo." : "Vale la carpeta de Vita3K o la que tiene dentro «ux0»."),
      crea("div", {className: "sitio"}, campo, boton("Ir", "claro", () => ve(campo.value.trim()))), lista, aviso],
    ...(j ? [] : [usar]), boton("Cancelar", "claro", cierra));
  ve("");
}

$("elegir").onclick = () => elegir();
motor.escucha(pinta, () => cuadro("fin", "El launcher se ha cerrado", "Cierra esta ventana. Para seguir, vuelve a abrir el launcher."));
