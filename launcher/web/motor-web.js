// Versión web: todo ocurre en el navegador. Los archivos del juego no se suben a ningún sitio.
"use strict";
const motor = (() => {
  const puede = "showDirectoryPicker" in window;
  const android = /Android/.test(navigator.userAgent);
  const NOTA = android
    ? "En Android, elige el ZIP de tu copia descifrada del juego. Te doy otro ZIP en castellano, y ese lo instalas en Vita3K con + → Archive (ZIP/VPK). Todo se hace en tu móvil, no se sube nada."
    : "Todo se hace en tu equipo, no se sube nada. En el ordenador va mejor la app: encuentra el juego sola." + (puede ? " Aquí, cierra Vita3K y elige su carpeta. Si el navegador no te deja, usa la app." : "");
  let cat, cambio = () => {}, trabajo = null, obrero = null, elegidos = {};
  const dirs = {}, huellas = {}, locales = {};
  // Se recuerda en este navegador: la versión elegida y la última que se ha creado aquí de cada juego.
  const lee = k => { try { return JSON.parse(localStorage.getItem("dl-" + k)) || {}; } catch { return {}; } };
  const guarda = (k, v) => { try { localStorage.setItem("dl-" + k, JSON.stringify(v)); } catch {} };
  const quiere = lee("version"), hecha = lee("hecha");

  // Solo se ofrecen las versiones que se pueden descargar y las que la persona trae en un .xdelta.
  const enLinea = v => v.archivos.every(a => a.parche.url);
  const local = (j, v, a) => locales[[j.id, v.nombre, a.nombre].join("|")];
  const versiones = j => (j.versiones || (j.archivos ? [{nombre: j.version, canal: /^pre/i.test(j.version) ? "pre" : "estable", archivos: j.archivos}] : [])).filter(v => (v.idioma || "es") === "es" && (enLinea(v) || v.archivos.every(a => local(j, v, a))));
  const estable = j => versiones(j).find(v => v.canal === "estable" && enLinea(v)), nueva = j => versiones(j).find(enLinea);
  // Lo que vale de lo elegido: el nombre de una versión solo cuenta si no es ya la estable ni la beta de ahora.
  const elegida = j => {
    const q = quiere[j.id] || "", v = versiones(j).find(x => x.nombre === q), es = x => x?.nombre === q;
    return q === "pruebas" ? q : !v || es(estable(j) || nueva(j)) ? "" : es(nueva(j)) ? "pruebas" : v.archivos.every(a => local(j, v, a)) ? q : "";
  };
  const toca = j => { const q = elegida(j); return versiones(j).find(v => v.nombre === q) || q !== "pruebas" && estable(j) || nueva(j); };
  // El juego preparado para esa versión: las demás cuentan como «anteriores».
  // Los archivos sueltos van detrás; si la versión no cambia alguno, su resultado es el original.
  const con = (j, v) => ({...j, versiones: undefined, sueltos: undefined, version: v.nombre, archivos: [...j.archivos.map(a => ({...a, ruta: "data/" + a.nombre})), ...(j.sueltos || []).map(a => ({...a, ruta: a.nombre, suelto: true, resultado: a.original}))].map(a => {
    const suyo = x => [...x.archivos, ...(x.sueltos || [])].find(y => y.nombre === a.nombre), c = suyo(v) || {resultado: a.original};
    const otras = [a.resultado, ...(j.versiones || []).map(x => suyo(x)?.resultado), ...(a.anteriores || [])].filter(h => h?.sha256 !== a.original.sha256);
    return {...a, resultado: c.resultado, parche: c.parche, aMano: c["a-mano"], local: local(j, v, a), anteriores: otras.filter((h, i) => h && h.sha256 !== c.resultado.sha256 && otras.findIndex(x => x?.sha256 === h.sha256) === i)};
  })});

  const datos = async () => {
    const juegos = [];
    for (const j of cat.juegos) {
      const v = {id: j.id, numero: j.numero, nombre: j.nombre, subtitulo: j.subtitulo || "", tipo: j.tipo || "", version: "", elegida: elegida(j), puesta: "", versiones: versiones(j).map(x => ({nombre: x.nombre, canal: x.canal, enLinea: enLinea(x), local: x.archivos.every(a => local(j, x, a))})), ruta: dirs[j.id] ? "sí" : "", rutas: [], originales: false, estado: "falta"};
      if (!j.archivos?.length) v.estado = "sin-parche";
      else if (dirs[j.id]) Object.assign(v, await mira(j, toca(j), dirs[j.id]));
      else {
        v.estado = "archivo";
        // La web no ve lo que hay instalado en Vita3K: solo sabe lo que ha creado ella.
        const l = j.versiones || [], n = x => l.findIndex(y => y.nombre === x);
        if (n(hecha[j.id]) >= 0) { v.hecha = hecha[j.id]; if (n(v.hecha) > n(toca(j).nombre)) v.estado = "archivo-nuevo"; }
      }
      juegos.push(v);
    }
    return {modo: "web", buscando: false, nota: NOTA, juegos, trabajo};
  };
  const pinta = async () => cambio(await datos());

  // Varias versiones pueden medir lo mismo: entonces hace falta la huella, que tarda unos segundos.
  function huella(f) {
    const k = [f.name, f.size, f.lastModified].join("|");
    return huellas[k] ||= new Promise(r => {
      const w = new Worker("obrero.js"), fin = x => { w.terminate(); r(x); };
      w.onerror = () => fin("");
      w.onmessage = ({data}) => { if (data.fin) fin(data.huella || ""); };
      w.postMessage({accion: "huella", archivo: f});
    });
  }

  async function mira(original, v, dir) {
    const j = con(original, v);
    const lee = async r => { try { const p = r.split("/"), n = p.pop(); let d = dir; for (const x of p) d = await d.getDirectoryHandle(x); return await (await d.getFileHandle(n)).getFile(); } catch { return null; } };
    const tam = async n => (await lee(n))?.size ?? -1;
    const l = [];
    let originales = true;
    let falta = false;
    for (const a of j.archivos) {
      const f = await lee(a.ruta), t = f?.size ?? -1;
      const todas = [[a.original, "japones"], [a.resultado, "castellano"], ...a.anteriores.map(h => [h, "anterior"])].filter(([h]) => h.bytes === t);
      const e = t < 0 ? "falta" : !todas.length ? "desconocido" : new Set(todas.map(x => x[1])).size === 1 ? todas[0][1]
        : await huella(f).then(s => todas.find(([h]) => h.sha256 === s)?.[1] || "desconocido");
      const quieto = a.resultado.sha256 === a.original.sha256;
      if (a.suelto) {
        if (e === "japones" ? !quieto && a.parche?.url : e === "anterior" && (quieto || a.parche?.url) && await tam(a.ruta + ".japones") === a.original.bytes) falta = true;
        continue;
      }
      l.push(e);
      if (e !== "japones" && await tam(a.ruta + ".japones") !== a.original.bytes) originales = false;
    }
    const n = e => l.filter(x => x === e).length;
    if (falta && n("castellano") === l.length) return {estado: "a-medias", originales, puesta: v.nombre};
    const estado = n("desconocido") ? "desconocido" : n("falta") ? "falta" : n("japones") === l.length ? "japones" : n("castellano") === l.length ? "castellano" : n("anterior") && !n("japones") ? "anterior" : "a-medias";
    if (estado !== "castellano" && estado !== "anterior") return {estado, originales};
    const todas = original.versiones || [], es = async x => {
      for (const a of x.archivos) { const f = await lee("data/" + a.nombre); if (f?.size !== a.resultado.bytes || await huella(f) !== a.resultado.sha256) return false; }
      return true;
    };
    if (estado === "castellano") return {estado, originales, puesta: v.nombre};
    for (const [i, x] of todas.entries()) if (await es(x)) return {estado: i < todas.findIndex(y => y.nombre === v.nombre) ? "posterior" : estado, originales, puesta: x.nombre};
    return {estado, originales};
  }

  // Acepta la carpeta de datos de Vita3K, ux0, app o la del juego. Devuelve la del juego.
  async function busca(raiz) {
    const entra = async (d, ruta) => { try { for (const n of ruta) d = await d.getDirectoryHandle(n); return d; } catch { return null; } };
    const res = {};
    for (const j of cat.juegos) {
      if (j.plataforma !== "vita3k") continue;
      const rutas = [["ux0", "app", j.id], ["app", j.id], [j.id], ["fs", "ux0", "app", j.id], ["portable", "fs", "ux0", "app", j.id], ["vita", "ux0", "app", j.id], ["files", "vita", "ux0", "app", j.id], ["Vita3K", "ux0", "app", j.id]];
      if (raiz.name === j.id) rutas.push([]);
      for (const r of rutas) { const d = await entra(raiz, r); if (d && await entra(d, ["data"])) { res[j.id] = d; break; } }
    }
    return res;
  }

  function encarga(datosObrero, id) {
    return new Promise(resuelve => {
      obrero = new Worker("obrero.js");
      const fin = r => { obrero?.terminate(); obrero = trabajo = null; pinta().then(() => resuelve(r)); };
      obrero.onerror = () => fin({texto: "El navegador se ha quedado sin memoria o ha cerrado el proceso. El juego sigue como estaba. Prueba con la app."});
      obrero.onmessage = async ({data}) => {
        if (!data.fin) { trabajo = {id, accion: datosObrero.accion, paso: data.paso, pct: data.pct}; cambio({...ultima, trabajo}); return; }
        if (data.salen) for (const s of data.salen) {
          const u = URL.createObjectURL(s.archivo);
          Object.assign(document.createElement("a"), {href: u, download: s.nombre}).click();
          await new Promise(r => setTimeout(r, 1500));
        }
        if (data.salen) { hecha[id] = datosObrero.juego.version; guarda("hecha", hecha); }
        if (data.fin.tipo) console.warn(data.fin.tipo);
        fin(data.salen ? {bien: true, texto: `${data.salen[0].nombre.endsWith(".zip") ? "Se está descargando el ZIP. Cuando acabe, en Vita3K pulsa + → Archive (ZIP/VPK) y elígelo. Si ya tienes el juego instalado, copia antes tus partidas." : "Se está descargando el archivo. Cuando acabe, guarda el original de la carpeta «data» del juego con otro nombre y pon este en su sitio."}${data.fin.texto ? "\n\n" + data.fin.texto : ""}`} : data.fin);
      };
      obrero.postMessage(datosObrero);
    });
  }
  let ultima;

  // Mira de qué versión es un .xdelta elegido a mano. Los que no reconoce no se usan.
  async function reconoce(j, f) {
    const s = await huella(f);
    for (const x of cat.juegos) for (const v of x.versiones || []) for (const a of [...v.archivos, ...(v.sueltos || [])]) {
      if (!s || (v.idioma || "es") !== "es" || s !== a.parche.sha256 && s !== a["a-mano"]?.sha256) continue;
      if (x.id !== j.id) return {texto: `Ese parche es de otro juego: ${x.nombre}.`};
      locales[[j.id, v.nombre, a.nombre].join("|")] = f;
      quiere[j.id] = v.nombre; quiere[j.id] = elegida(x); guarda("version", quiere);
      await pinta();
      return {bien: true, texto: `Es la ${v.nombre}. La he dejado elegida.`};
    }
    return {texto: "No reconozco ese parche: no es de ninguna versión publicada o está dañado. No lo uso, porque podría estropear el juego."};
  }

  const pideArchivos = () => new Promise(r => {
    const i = Object.assign(document.createElement("input"), {type: "file", multiple: true});
    if (android) i.accept = "application/zip,application/octet-stream,.zip,.cpk"; // sin esto, Chrome pide la cámara
    i.onchange = () => r([...i.files]); i.oncancel = () => r([]);
    i.click();
  });

  const hazlo = async (id, accion) => {
    const j = cat.juegos.find(x => x.id === id), juego = con(j, toca(j));
    if (!dirs[id]) {
      const l = await pideArchivos();
      if (!l.length) return {texto: "Cancelado. No he cambiado nada."};
      return encarga({accion: "descargar", juego, elegidos: l}, id);
    }
    const dir = dirs[id];
    if (await dir.requestPermission({mode: "readwrite"}) !== "granted") return {texto: "Sin ese permiso no puedo escribir en la carpeta. El juego sigue como estaba."};
    return encarga({accion, juego, dir, elegidos: elegidos[id]}, id);
  };

  return {
    async escucha(f) {
      cambio = v => { ultima = v; f(v); };
      const trae = async () => {
        const c = await (await fetch("catalogo.json", {cache: "no-cache"})).json();
        c.juegos = c.juegos.filter(j => j.plataforma === "vita3k" || !j.archivos?.length);
        cat = c;
      };
      await trae();
      // Si la página lleva rato abierta, al volver a ella se mira si ha salido algo nuevo.
      let vez = Date.now();
      document.addEventListener("visibilitychange", () => {
        if (document.hidden || trabajo || Date.now() - vez < 600000) return;
        vez = Date.now(); trae().then(pinta).catch(() => {});
      });
      document.getElementById("elegir").hidden = !puede || android;
      pinta();
      addEventListener("beforeunload", e => { if (trabajo) e.preventDefault(); });
    },
    hacer: hazlo,
    async version(id, que) { quiere[id] = que; guarda("version", quiere); await pinta(); return {bien: true}; },
    cancelar: () => obrero?.postMessage({accion: "cancelar"}),
    async elegir(j, hacer, cuadro, cierra, parche) {
      const b = (t, c, f) => Object.assign(document.createElement("button"), {type: "button", className: c, textContent: t, onclick: f});
      if (parche) {
        cuadro("", "Usar un parche tuyo", "Elige el .xdelta que tengas guardado. Compruebo de qué versión es antes de usarlo.", b("Elegir el .xdelta", "claro", async () => {
          const [f] = await pideArchivos();
          if (!f) return;
          const r = await reconoce(j, f);
          cuadro("", r.bien ? "Parche reconocido" : "No puedo usarlo", r.texto, ...(r.bien ? [b("Seguir", "claro", () => hacer(j, "instalar"))] : []), b("Cerrar", "claro", cierra));
        }), b("Cancelar", "claro", cierra));
        return;
      }
      if (j) {
        const l = await pideArchivos();
        if (l.length) { elegidos[j.id] = l; hacer(j, "instalar"); }
        return;
      }
      let d;
      try { d = await showDirectoryPicker({mode: "readwrite", id: "vita3k"}); } catch { return; }
      const r = await busca(d);
      Object.assign(dirs, r);
      if (Object.keys(r).length) return pinta();
      cuadro("", "Ahí no hay ningún juego", "Elige la carpeta de datos de Vita3K, la que tiene dentro «ux0».", b("Cerrar", "claro", cierra));
    },
  };
})();
