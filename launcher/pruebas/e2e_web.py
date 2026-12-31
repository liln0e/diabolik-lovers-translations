"""Prueba la versión web sin ventana. La carpeta del juego es una carpeta interna del navegador.
Uso: python e2e_web.py <carpeta de preparar.sh> <sal/web> [navegador: chromium|firefox|webkit] [canal]"""
import zipfile, http.server, threading, sys, pathlib, functools, json, hashlib, shutil, tempfile, time
from playwright.sync_api import sync_playwright, expect
D = pathlib.Path(sys.argv[1]); W = pathlib.Path(sys.argv[2]); nav = sys.argv[3] if len(sys.argv) > 3 else "chromium"; canal = sys.argv[4] if len(sys.argv) > 4 else None
s = pathlib.Path(tempfile.mkdtemp()); 
for f in W.iterdir(): f.is_file() and shutil.copy(f, s)
shutil.copy(D / "web/catalogo.json", s); shutil.copytree(D / "web/p", s / "parches")
shutil.copytree(D / "Vita3K datos", s / "datos")
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(H, directory=str(s)))
threading.Thread(target=srv.serve_forever, daemon=True).start()
url = f"http://127.0.0.1:{srv.server_port}/index.html"
cat = json.loads((D / "web/catalogo.json").read_text("utf-8"))["juegos"]
# La ruta de cada archivo dentro del juego, y su huella con cada versión.
def rutas(j): return ["data/" + a["nombre"] for a in j["archivos"]] + [a["nombre"] for a in j.get("sueltos", [])]
def quiere(j, k=None):
    """k: índice de versión; sin él, el original."""
    r = {"data/" + a["nombre"]: a["original"]["sha256"] for a in j["archivos"]} | {a["nombre"]: a["original"]["sha256"] for a in j.get("sueltos", [])}
    if k is None: return r
    v = j["versiones"][k] if j.get("versiones") else j
    return r | {"data/" + a["nombre"]: a["resultado"]["sha256"] for a in v["archivos"]} | ({a["nombre"]: a["resultado"]["sha256"] for a in v.get("sueltos", [])} if j.get("versiones") else {})
def estable(j): return next((i for i, v in enumerate(j.get("versiones", [])) if v["canal"] == "estable"), 0)
LEE = """async([id,n])=>{let d=await navigator.storage.getDirectory();const p=n.split('/');n=p.pop();for(const x of ['ux0','app',id,...p])d=await d.getDirectoryHandle(x);
 const f=await(await d.getFileHandle(n)).getFile();return [...new Uint8Array(await crypto.subtle.digest('SHA-256',await f.arrayBuffer()))].map(b=>b.toString(16).padStart(2,'0')).join('')}"""
with sync_playwright() as w:
    b = getattr(w, nav).launch_persistent_context(tempfile.mkdtemp(), channel=canal, viewport={"width": 1120, "height": 860}, accept_downloads=True); g = b.pages[0]
    fallos = []; g.on("pageerror", lambda e: fallos.append(str(e))); g.on("console", lambda m: m.type in ("error", "warning") and fallos.append(m.text))
    t = time.time(); g.on("console", lambda m: print(m.type, m.text)); g.on("pageerror", lambda e: print(e))
    if nav == "chromium":
        g.goto(url)
        g.evaluate("""async l=>{const r=await navigator.storage.getDirectory();for(let [id,n] of l){let d=r;const p=n.split('/');n=p.pop();for(const x of ['ux0','app',id,...p])d=await d.getDirectoryHandle(x,{create:true});
          const w=await(await d.getFileHandle(n,{create:true})).createWritable();await(await fetch(`datos/ux0/app/${id}/${p.join('/')}/${n}`)).body.pipeTo(w)}
          window.showDirectoryPicker=async()=>r;FileSystemHandle.prototype.requestPermission=async()=>'granted'}""", [[j["id"], a] for j in cat for a in rutas(j)])
        def esta(j, k=None):
            for n, h in quiere(j, k).items(): assert g.evaluate(LEE, [j["id"], n]) == h, (j["id"], n, k)
        g.click("#elegir"); expect(g.get_by_text("En japonés", exact=True)).to_have_count(6)
        for accion, fin, v in (("Instalar ", "¡Listo, en castellano!", "resultado"), ("Volver al japonés en ", "Vuelve a estar en japonés", "original")):
            for j in cat:
                g.get_by_role("button", name=accion + j["nombre"]).click()
                expect(g.locator("#titulo")).to_have_text(fin, timeout=60000)
                esta(j, estable(j) if v == "resultado" else None)
                g.get_by_role("button", name="Vale").click()
            if v == "resultado":                               # otra versión del juego 2, y vuelta a la estable
                for que, boton, k in (("pruebas", "Actualizar", 0), ("", "Cambiar", 1)):
                    c = g.locator(".juego").nth(1); c.locator("select").select_option(que); c.get_by_role("button", name=boton).click()
                    expect(g.locator("#titulo")).to_have_text(fin, timeout=60000)
                    esta(cat[1], k)
                    g.get_by_role("button", name="Vale").click()
    # un .xdelta propio de una versión que ya no se descarga; uno que no se conoce no se usa. Después, aviso de versión nueva
    g.goto(url); uno = cat[0]; sel = g.locator(".juego").first.locator("select")
    def trae(boton, f):
        with g.expect_file_chooser() as c: g.get_by_role("button", name=boton).click()
        c.value.set_files(f)
    raro = s / "raro.xdelta"; raro.write_bytes(b"nada"); sel.select_option("*"); trae("Elegir el .xdelta", str(raro)); expect(g.locator("#titulo")).to_have_text("No puedo usarlo")
    g.get_by_role("button", name="Cerrar").click(); sel.select_option("*"); trae("Elegir el .xdelta", str(D / "guardados/mi parche (1).xdelta"))
    expect(g.locator("#titulo")).to_have_text("Parche reconocido"); expect(sel).to_have_value("Vieja")
    with g.expect_download() as x: trae("Seguir", str(D / "Vita3K datos/ux0/app" / uno["id"] / "data/GAME.cpk"))
    expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000)
    assert pathlib.Path(x.value.path()).read_bytes() == (D / "esperado" / f"{uno['id']}GAME.cpk.otra").read_bytes()
    g.reload(); expect(g.get_by_text("Hay traducción nueva. ")).to_be_visible(); expect(g.get_by_text("Aquí hiciste la Vieja")).to_be_visible()
    g.locator(".juego").nth(1).locator("select").select_option("pruebas"); g.reload(); expect(g.locator(".juego").nth(1).locator("select")).to_have_value("pruebas")
    # quien eligió una versión concreta en la web anterior sigue en la que toca
    for n, guardado, vale in ((0, "Prueba", "pruebas"), (1, "Prueba", ""), (1, "Beta", "pruebas"), (0, "Vieja", "pruebas")):
        g.evaluate("([i,v])=>localStorage.setItem('dl-version',JSON.stringify({[i]:v}))", [cat[n]["id"], guardado]); g.reload()
        expect(g.locator(".juego").nth(n).locator("select")).to_have_value(vale)
    assert g.locator(".juego").nth(2).locator("option").all_inner_texts() == ["Estable (recomendada): Prueba", "Beta: ahora no hay", "Tu archivo (.xdelta): elegir…"]
    g.evaluate("localStorage.clear()")
    # sin carpeta: con los .cpk sueltos, con un ZIP sin comprimir y con uno comprimido
    g.goto(url)
    for modo in ("cpk", "zip64", zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
        for j in cat:
            base = D / "Vita3K datos/ux0/app" / j["id"]
            entran = [str(base / "data" / a["nombre"]) for a in j["archivos"]]
            if modo != "cpk":
                z = s / "juego.zip"
                zipfile.ZIP64_LIMIT = 1000 if modo == "zip64" else (1 << 31) - 1
                with zipfile.ZipFile(z, "w", 0 if modo == "zip64" else modo) as q:
                    q.writestr(j["id"] + "/sce_sys/param.sfo", "param")
                    for n in rutas(j): q.write(base / n, f'{j["id"]}/{n}')
                    q.writestr(j["id"] + "/data/ñ.txt", "fin")
                entran = [str(z)]
            baja = []; g.on("download", baja.append)
            with g.expect_file_chooser() as c: g.get_by_role("button", name="Elegir archivo " + j["nombre"]).click()
            c.value.set_files(entran)
            expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000)
            g.wait_for_timeout(500); g.remove_listener("download", baja.append)
            bien = {n.split("/")[-1]: h for n, h in quiere(j, estable(j)).items() if modo != "cpk" or n.startswith("data/")}
            if j["id"] == "PCSG99904": expect(g.locator("#cuerpo")).to_contain_text("fuera de los .cpk") if modo == "cpk" else expect(g.locator("#cuerpo")).not_to_contain_text("se queda como estaba")
            if modo == "cpk": sale = {x.suggested_filename: pathlib.Path(x.path()).read_bytes() for x in baja}
            else:
                assert [x.suggested_filename for x in baja] == [j["id"] + "-castellano.zip"]
                with zipfile.ZipFile(baja[0].path()) as q:
                    assert q.testzip() is None
                    sale = {n.split("/")[-1]: q.read(n) for n in q.namelist()}
                    assert sale.pop("param.sfo") == b"param" and sale.pop("ñ.txt") == b"fin"
            assert {n: hashlib.sha256(v).hexdigest() for n, v in sale.items()} == bien
            g.get_by_role("button", name="Vale").click()
    assert not fallos, fallos
    b.close(); print("OK web en", nav, "%.0f s" % (time.time() - t))
shutil.rmtree(s, ignore_errors=True)
