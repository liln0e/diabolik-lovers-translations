// Trabajo pesado de la versión web, fuera de la página para que no se congele.
"use strict";
const listo = new Promise(r => { self.dlListo = r; });
let cancelado = false;
const aviso = t => Object.assign(new Error(t), {name: "Aviso"});

async function arranca() {
  if (!self.dlSha) {
    importScripts("wasm_exec.js");
    const go = new Go();
    const m = await WebAssembly.instantiateStreaming(fetch("motor.wasm"), go.importObject);
    go.run(m.instance);
  }
  await listo;
}
const lector = f => {
  const l = new FileReaderSync();
  return (pos, n) => new Uint8Array(l.readAsArrayBuffer(f.slice(pos, pos + n)));
};
const corta = () => { if (cancelado) throw aviso("Cancelado. El juego sigue como estaba."); };
const sha = (f, av) => dlSha(lector(f), f.size, n => { corta(); av(n); });
const archivo = async (d, n) => { try { return await (await d.getFileHandle(n)).getFile(); } catch (e) { if (e.name === "NotFoundError") return null; throw e; } };

// De una ruta dentro de la carpeta del juego, su carpeta y su nombre.
async function sitio(dir, ruta) {
  const p = ruta.split("/"), n = p.pop();
  try { for (const x of p) dir = await dir.getDirectoryHandle(x); return [dir, n]; }
  catch (e) { if (e.name === "NotFoundError") return [null, n]; throw e; }
}
let nota = "";
const anota = (a, porque) => { nota += (nota ? "" : "El juego está listo, pero hay algo que se queda como estaba:") + `\n\n${a.nombre}: ${porque}`; };

// Escribe un archivo entero. Hasta close() el que hubiera no cambia.
async function escribe(d, n, hazlo) {
  const w = await (await d.getFileHandle(n, {create: true})).createWritable();
  try { await hazlo(w); await w.close(); }
  catch (e) { try { await w.abort(); } catch {} throw e; }
}

async function parche(a, av) {
  let r;
  if (a.local) { // un .xdelta de la persona: el del launcher o el normal
    const t = new Uint8Array(await a.local.arrayBuffer()), h = await dlSha(lector(a.local), a.local.size, () => {});
    if (h !== a.parche.sha256 && h !== a.aMano?.sha256) throw aviso("Tu parche ha cambiado o está dañado. Elígelo otra vez. El juego sigue como estaba.");
    return t;
  }
  try { r = await fetch("parches/" + a.parche.nombre); if (!r.ok) throw 0; }
  catch { throw aviso("No he podido descargar el parche. Comprueba la conexión y prueba otra vez. El juego sigue como estaba."); }
  const x = new Uint8Array(a.parche.bytes), l = r.body.getReader();
  let n = 0;
  for (;;) {
    const {done, value} = await l.read();
    if (done) break;
    corta();
    if (n + value.length > x.length) { n = -1; break; }
    x.set(value, n); n += value.length; av(n);
  }
  const h = n === x.length ? [...new Uint8Array(await crypto.subtle.digest("SHA-256", x))].map(b => b.toString(16).padStart(2, "0")).join("") : "";
  if (h !== a.parche.sha256) throw aviso("El parche no se ha descargado bien. Prueba otra vez dentro de un rato. El juego sigue como estaba.");
  return x;
}

async function aplica(a, original, x, w, av) {
  let n = 0;
  const [h, crc] = await dlParche(lector(original), original.size, x, async t => { corta(); await w.write(t); n += t.length; av(n); });
  if (n !== a.resultado.bytes || h !== a.resultado.sha256) throw aviso("El archivo creado no coincide con el esperado, así que lo he descartado. Tu juego sigue como estaba.");
  return crc;
}

const JP = ".japones";
const version = (a, h) => h === a.original.sha256 ? "japones" : h === a.resultado.sha256 ? "castellano" : (a.anteriores || []).some(x => x.sha256 === h) ? "anterior" : "desconocido";

// Archivos sueltos: son pequeños, así que se hacen en memoria. Si uno no se puede cambiar, se avisa y lo demás sigue.
const entero = async f => new Uint8Array(await f.arrayBuffer());
const huella = async f => dlSha(lector(f), f.size, () => {});
const quieto = a => a.resultado.sha256 === a.original.sha256;
async function crea(a, original) {
  let x;
  try { x = await parche(a, () => {}); }
  catch (e) { if (e.name !== "Aviso" || cancelado) throw e; anota(a, "no he podido conseguir su parche. Prueba otra vez más tarde."); return null; }
  const l = [], crc = await aplica(a, original, x, {write: async t => { l.push(t.slice()); }}, () => {});
  return {datos: new Blob(l), crc};
}
async function suelto(a, dir, volver) {
  const [d, n] = await sitio(dir, a.ruta), f = d && await archivo(d, n);
  if (!f) return;
  const e = version(a, await huella(f)), quiero = volver || quieto(a) ? "japones" : "castellano";
  if (e === quiero || quiero === "japones" && e === "desconocido") return;
  const g = await archivo(d, n + JP), copia = g && await huella(g) === a.original.sha256;
  if (!copia && e !== "japones") return anota(a, volver ? "no encuentro el original japonés guardado." : "no es el original japonés y no encuentro una copia.");
  corta();
  if (quiero === "japones") {
    const t = await entero(g);
    await escribe(d, n, w => w.write(t));
    return d.removeEntry(n + JP);
  }
  const nuevo = await crea(a, copia ? g : f);
  if (!nuevo) return;
  if (!copia) {
    if (g) return anota(a, `hay un ${n + JP} dañado a su lado.`);
    const t = await entero(f);
    await escribe(d, n + JP, w => w.write(t));
  }
  await escribe(d, n, w => w.write(nuevo.datos));
}

async function instalar({juego, dir: raiz, elegidos}, avance) {
  const dir = await raiz.getDirectoryHandle("data"), sueltos = juego.archivos.filter(a => a.suelto);
  juego = {...juego, archivos: juego.archivos.filter(a => !a.suelto)};
  const total = juego.archivos.reduce((s, a) => s + 4 * a.original.bytes + a.resultado.bytes, 0);
  let hecho = 0;
  const av = paso => n => avance(paso, 100 * (hecho + n) / total);
  for (const a of juego.archivos) {
    const base = hecho, O = a.original.bytes, f = await archivo(dir, a.nombre);
    const e = f ? version(a, await sha(f, av("Comprobando tu juego"))) : "falta";
    hecho = base + O;
    if (e !== "castellano") {
      const guardado = await archivo(dir, a.nombre + JP);
      let copia = guardado && guardado.size === O && await sha(guardado, av("Comprobando el original guardado")) === a.original.sha256;
      hecho = base + 2 * O;
      const fuente = copia ? null : e === "japones" ? f : (elegidos || []).find(x => x.size === O);
      if (!copia && !fuente) throw aviso(`Tu ${a.nombre} no es el japonés original de la versión 01.00: puede llevar otro parche o estar dañado. No he cambiado nada.\n\nSi guardaste el original, elígelo con el botón. Si no, reinstala el juego japonés en Vita3K, pero copia antes tus partidas: están en ux0/user/00/savedata/${juego.id}.`);
      const x = await parche(a, () => avance("Descargando el parche", 100 * hecho / total));
      if (!copia) {
        // La web no puede cambiar nombres con garantías, así que copia el original.
        const o = await archivo(dir, a.nombre + JP);
        if (o) throw aviso(`Hay un ${a.nombre + JP} dañado en la carpeta del juego. Cámbiale el nombre y prueba otra vez.`);
        await escribe(dir, a.nombre + JP, async w => {
          const lee = lector(fuente);
          for (let p = 0; p < O; p += 4 << 20) { corta(); await w.write(lee(p, Math.min(4 << 20, O - p))); av("Guardando tu original")(p); }
        });
        hecho = base + 3 * O;
        if (await sha(await archivo(dir, a.nombre + JP), av("Comprobando la copia")) !== a.original.sha256) {
          await dir.removeEntry(a.nombre + JP);
          throw aviso(fuente === f ? "El original no se ha copiado bien. No he cambiado nada." : `El archivo que has elegido no es el ${a.nombre} japonés original de la versión 01.00. No he cambiado nada.`);
        }
      }
      hecho = base + 4 * O;
      const original = await archivo(dir, a.nombre + JP);
      await escribe(dir, a.nombre, w => aplica(a, original, x, w, av("Creando la versión en castellano")));
    }
    hecho = base + 4 * O + a.resultado.bytes;
  }
  for (const a of sueltos) await suelto(a, raiz);
}

async function restaurar({juego, dir: raiz}, avance) {
  const dir = await raiz.getDirectoryHandle("data"), sueltos = juego.archivos.filter(a => a.suelto);
  juego = {...juego, archivos: juego.archivos.filter(a => !a.suelto)};
  const total = juego.archivos.reduce((s, a) => s + 3 * a.original.bytes, 0);
  let hecho = 0;
  const av = paso => n => avance(paso, 100 * (hecho + n) / total);
  for (const a of juego.archivos) {
    const base = hecho, O = a.original.bytes, f = await archivo(dir, a.nombre);
    if (!f || f.size !== O || await sha(f, av("Comprobando tu juego")) !== a.original.sha256) {
      hecho = base + O;
      const g = await archivo(dir, a.nombre + JP);
      if (!g) throw aviso(`No encuentro el ${a.nombre} original guardado.`);
      if (g.size !== O || await sha(g, av("Comprobando el original guardado")) !== a.original.sha256) throw aviso("El original guardado está dañado, así que no lo he usado. El juego sigue como estaba.");
      hecho = base + 2 * O;
      await escribe(dir, a.nombre, async w => {
        const lee = lector(g);
        for (let p = 0; p < O; p += 4 << 20) { corta(); await w.write(lee(p, Math.min(4 << 20, O - p))); av("Volviendo a poner el original")(p); }
      });
      await dir.removeEntry(a.nombre + JP);
    }
    hecho = base + 3 * O;
  }
  for (const a of sueltos) await suelto(a, raiz, true);
}

// ---- sin acceso a carpetas: entra un archivo y sale otro para descargar ----

const ZIP_RARO = "No puedo leer ese ZIP. Tiene que ser una copia descifrada del juego, sin contraseña.";

// Índice de un ZIP sin contraseña. Lee también ZIP64: algunos programas lo usan
// desde 2 GB. El que se crea es siempre normal, así que no puede pasar de 4 GB.
function indice(z) {
  const lee = lector(z), cola = Math.min(z.size, 65557), c = lee(z.size - cola, cola), v = new DataView(c.buffer);
  let p = cola - 22;
  while (p >= 0 && v.getUint32(p, true) !== 0x06054b50) p--;
  if (p < 0) throw aviso(ZIP_RARO);
  let n = v.getUint16(p + 10, true), t = v.getUint32(p + 12, true), o = v.getUint32(p + 16, true);
  const u8 = (w, q) => Number(w.getBigUint64(q, true));
  if (p >= 20 && v.getUint32(p - 20, true) === 0x07064b50) {
    const f = new DataView(lee(u8(v, p - 12), 56).buffer);
    if (f.byteLength < 56 || f.getUint32(0, true) !== 0x06064b50) throw aviso(ZIP_RARO);
    n = u8(f, 32); t = u8(f, 40); o = u8(f, 48);
  }
  if (o + t > z.size || t > 1 << 26) throw aviso(ZIP_RARO);
  const d = lee(o, t), w = new DataView(d.buffer), l = [];
  for (let i = 0, q = 0; i < n; i++) {
    if (w.getUint32(q, true) !== 0x02014b50) throw aviso(ZIP_RARO);
    const ln = w.getUint16(q + 28, true), le = w.getUint16(q + 30, true), lc = w.getUint16(q + 32, true);
    const e = {banderas: w.getUint16(q + 8, true), metodo: w.getUint16(q + 10, true), fecha: w.getUint32(q + 12, true), crc: w.getUint32(q + 16, true),
      comp: w.getUint32(q + 20, true), tam: w.getUint32(q + 24, true), atrib: w.getUint32(q + 38, true), sitio: w.getUint32(q + 42, true), crudo: d.slice(q + 46, q + 46 + ln)};
    e.nombre = new TextDecoder().decode(e.crudo);
    for (let x = q + 46 + ln, fin = x + le; x + 4 <= fin; x += 4 + w.getUint16(x + 2, true)) {
      if (w.getUint16(x, true) !== 1) continue;
      let y = x + 4;
      for (const c of ["tam", "comp", "sitio"]) if (e[c] === 0xffffffff) { e[c] = u8(w, y); y += 8; }
    }
    if (e.banderas & 1 || e.sitio + 30 > z.size) throw aviso(ZIP_RARO);
    const h = new DataView(lee(e.sitio, 30).buffer);
    e.dato = e.sitio + 30 + h.getUint16(26, true) + h.getUint16(28, true);
    l.push(e);
    q += 46 + ln + le + lc;
  }
  return l;
}

function cabecera(e, sitio) {
  const central = sitio !== undefined, k = central ? 46 : 30, b = new Uint8Array(k + e.crudo.length), v = new DataView(b.buffer);
  let p = 0;
  const u2 = x => { v.setUint16(p, x, true); p += 2; }, u4 = x => { v.setUint32(p, x, true); p += 4; };
  u4(central ? 0x02014b50 : 0x04034b50);
  if (central) u2(20);
  u2(20); u2(e.banderas & 0x800); u2(e.metodo); u4(e.fecha); u4(e.crc); u4(e.comp); u4(e.tam); u2(e.crudo.length); u2(0);
  if (central) { u2(0); u2(0); u2(0); u4(e.atrib); u4(sitio); }
  b.set(e.crudo, k);
  return b;
}

const abreSalida = async (raiz, nombre) => {
  const h = await raiz.getFileHandle(nombre, {create: true}), s = await h.createSyncAccessHandle();
  s.truncate(0);
  let n = 0;
  return {h, get sitio() { return n; }, write(t) { for (let p = 0; p < t.length;) { const k = s.write(t.subarray(p), {at: n}); p += k; n += k; } }, cierra() { s.flush(); s.close(); }, close: () => s.close()};
};

async function comprueba(a, f, av) {
  if (f.size !== a.original.bytes || await sha(f, av) !== a.original.sha256) throw aviso(`El ${a.nombre} no es el japonés original de la versión 01.00: puede llevar otro parche.`);
}

async function descargar({juego, elegidos}, avance) {
  const sueltos = juego.archivos.filter(a => a.suelto && !quieto(a));
  juego = {...juego, archivos: juego.archivos.filter(a => !a.suelto)};
  const raiz = await navigator.storage.getDirectory(), abiertos = [];
  for await (const n of raiz.keys()) if (/^dl-/.test(n)) await raiz.removeEntry(n).catch(() => {});
  const zip = elegidos.length === 1 && new DataView(lector(elegidos[0])(0, 4).buffer).getUint32(0, true) === 0x04034b50 ? elegidos[0] : null;
  const suma = juego.archivos.reduce((s, a) => s + 2 * a.original.bytes + a.resultado.bytes, 0), total = suma;
  let hecho = 0;
  const av = paso => n => avance(paso, 100 * (hecho + n) / total);
  const abre = async n => { const s = await abreSalida(raiz, "dl-" + n); abiertos.push(s); return s; };
  try {
    if (!zip) {
      const salen = [];
      for (const a of juego.archivos) {
        const f = elegidos.find(x => x.size === a.original.bytes);
        if (!f) throw aviso(`Falta el ${a.nombre} japonés original de la versión 01.00.`);
        await comprueba(a, f, av("Comprobando tu juego"));
        hecho += 2 * a.original.bytes;
        const s = await abre(a.nombre);
        await aplica(a, f, await parche(a, () => {}), s, av("Creando la versión en castellano"));
        s.cierra(); hecho += a.resultado.bytes;
        salen.push({nombre: a.nombre, archivo: await s.h.getFile()});
      }
      if (sueltos.length) nota = "Hay además algún dibujo que va fuera de los .cpk. Para tenerlo también, elige el ZIP del juego entero o usa la app de ordenador.";
      return salen;
    }
    // El ZIP nuevo se compone con trozos del viejo, sin copiarlos: en el móvil
    // solo hace falta sitio para el archivo cambiado y para la descarga.
    const l = indice(zip), partes = [], central = [];
    let sitio = 0;
    const pon = (...x) => x.forEach(p => { partes.push(p); sitio += p.size ?? p.length; });
    const suyo = (e, a) => e.nombre.endsWith(`${juego.id}/${a.ruta}`) || e.nombre === a.ruta;
    if (juego.archivos.some(a => !l.some(e => suyo(e, a)))) throw aviso(`En ese ZIP no está ${juego.nombre} (${juego.id}).`);
    for (const e of l) {
      corta();
      const a = juego.archivos.find(x => suyo(e, x)), aqui = sitio;
      let datos = zip.slice(e.dato, e.dato + e.comp);
      if (a) {
        const base = hecho;
        if (e.metodo === 8) {
          const t = await abre("jp"), r = datos.stream().pipeThrough(new DecompressionStream("deflate-raw")).getReader();
          for (;;) { const {done, value} = await r.read(); if (done) break; corta(); t.write(value); av("Abriendo el ZIP")(t.sitio); }
          t.cierra(); datos = await t.h.getFile();
        } else if (e.metodo) throw aviso(ZIP_RARO);
        hecho = base + a.original.bytes;
        await comprueba(a, datos, av("Comprobando tu juego"));
        hecho = base + 2 * a.original.bytes;
        const s = await abre(a.nombre);
        e.crc = await aplica(a, datos, await parche(a, () => {}), s, av("Creando la versión en castellano"));
        s.cierra();
        e.metodo = 0; e.comp = e.tam = a.resultado.bytes; datos = await s.h.getFile();
        hecho = base + 2 * a.original.bytes + a.resultado.bytes;
      }
      const p = sueltos.find(x => suyo(e, x));
      if (p && e.tam < 1 << 26 && (e.metodo === 0 || e.metodo === 8)) {
        const o = e.metodo ? await new Response(datos.stream().pipeThrough(new DecompressionStream("deflate-raw"))).blob() : datos;
        const v = version(p, await huella(o)), nuevo = v === "japones" ? await crea(p, o) : null;
        if (v !== "japones" && v !== "castellano") anota(p, "el que hay en ese ZIP no es el original japonés.");
        if (nuevo) { datos = nuevo.datos; e.crc = nuevo.crc; e.metodo = 0; e.comp = e.tam = p.resultado.bytes; }
      }
      pon(cabecera(e), datos);
      central.push(cabecera(e, aqui));
    }
    const ini = sitio;
    pon(...central);
    if (sitio > 0xffffffff) throw aviso(ZIP_RARO);
    const f = new DataView(new ArrayBuffer(22));
    f.setUint32(0, 0x06054b50, true); f.setUint16(8, l.length, true); f.setUint16(10, l.length, true); f.setUint32(12, sitio - ini, true); f.setUint32(16, ini, true);
    pon(new Uint8Array(f.buffer));
    return [{nombre: juego.id + "-castellano.zip", archivo: new Blob(partes, {type: "application/zip"})}];
  } catch (e) { abiertos.forEach(s => s.close()); throw e; }
}

self.onmessage = async ({data}) => {
  if (data.accion === "cancelar") { cancelado = true; return; }
  cancelado = false; nota = "";
  let ult = "";
  const avance = (paso, pct) => { const p = Math.max(0, Math.min(99, Math.floor(pct))); if (paso + p !== ult) { ult = paso + p; postMessage({paso, pct: p}); } };
  try {
    await arranca();
    if (data.accion === "huella") return postMessage({fin: {bien: true}, huella: await sha(data.archivo, () => {})});
    const salen = await {instalar, restaurar, descargar}[data.accion](data, avance);
    postMessage({fin: {bien: true, texto: nota}, salen});
  } catch (e) {
    const t = e.name === "Aviso" ? e.message
      : e.name === "QuotaExceededError" ? "No queda espacio suficiente. Libera sitio y prueba otra vez. El juego sigue como estaba."
      : e.name === "NoModificationAllowedError" ? "Otro programa está usando los archivos del juego. Cierra Vita3K y prueba otra vez."
      : e.name === "NotAllowedError" ? "El navegador no me deja escribir en esa carpeta. Elígela otra vez y acepta el permiso."
      : e.name === "UnknownError" || e.name === "SecurityError" ? "Este navegador no me deja guardar archivos grandes. Si es una ventana privada, prueba en una normal."
      : "Ha fallado algo que no esperaba. El juego sigue como estaba.";
    postMessage({fin: {texto: /Cancelado/.test(e.message) ? "Cancelado. El juego sigue como estaba." : t, tipo: e.name + ": " + e.message}});
  }
};
