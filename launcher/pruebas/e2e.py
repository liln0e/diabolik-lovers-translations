"""Prueba el launcher de principio a fin en un navegador sin ventana.
Uso: python e2e.py <carpeta de preparar.sh> <launcher> [puerto] [canal] [carpeta de fotos]"""
import os, shutil, http.server, threading, sys, subprocess, pathlib, hashlib, time, functools, urllib.request, urllib.error
from playwright.sync_api import sync_playwright, expect
D = pathlib.Path(sys.argv[1]).resolve(); exe = pathlib.Path(sys.argv[2]).resolve()
puerto = int(sys.argv[3]) if len(sys.argv) > 3 else 9123
canal = sys.argv[4] if len(sys.argv) > 4 and sys.argv[4] != "-" else None
fotos = pathlib.Path(sys.argv[5]) if len(sys.argv) > 5 else None
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
srv = http.server.ThreadingHTTPServer(("127.0.0.1", puerto), functools.partial(H, directory=str(D / "web")))
threading.Thread(target=srv.serve_forever, daemon=True).start()
(D / "web/vc/14.9999.1.0").mkdir(parents=True, exist_ok=True); U = f"http://127.0.0.1:{puerto}/"
(D / "web/vc.json").write_text('[{"name":"14.9.1.0"},{"name":"14.9999.1.0"},{"name":"otra cosa"}]'); (D / "web/vc/dañado.exe").write_bytes(b"nada")
(D / "web/vc/14.9999.1.0/Microsoft.VCRedist.2015+.x64.installer.yaml").write_text(f"Installers:\n- Architecture: x64\n  InstallerUrl: {U}vc/da%C3%B1ado.exe\n  InstallerSha256: {'A' * 64}\n")
datos = D / "Vita3K datos"
def igual(j, a, v):
    x = datos / "ux0/app" / j / "data" / a
    assert hashlib.sha256(x.read_bytes()).digest() == hashlib.sha256((D / "esperado" / f"{j}{a}.{v}").read_bytes()).digest(), (j, a, v)
def suelto(j, v):
    x = datos / "ux0/app" / j / "thumbnail"
    assert (x / "save_icon_99.png").read_bytes() == (D / "esperado" / f"{j}suelto.{v}").read_bytes(), (j, v)
    assert (x / "save_icon_99.png.japones").exists() == (v == "es") and len(list(x.iterdir())) == 1 + (v == "es"), list(x.iterdir())
JUEGOS = {f"PCSG9990{i}": ["GAME.cpk"] for i in range(1, 5)} | {"PCSG99905": ["GAME.cpk", "STORY.cpk", "SYSTEM.cpk"], "PCSG99906": ["STORY.cpk", "SYSTEM.cpk"]}
NOMBRES = ["Haunted Dark Bridal", "More, Blood", "Vandead Carnival", "Dark Fate", "Lunatic Parade", "Lost Eden"]
# Casa de mentira: ni lee ni toca los ajustes y descargas de verdad.
casa = D / "casa"; shutil.rmtree(casa, ignore_errors=True); (casa / "Downloads").mkdir(parents=True)
ENV = os.environ | {"USERPROFILE": str(casa), "HOME": str(casa), "APPDATA": str(casa / "conf"), "LOCALAPPDATA": str(casa / "cache"), "XDG_CONFIG_HOME": str(casa / "conf"), "XDG_CACHE_HOME": str(casa / "cache")}
shutil.copy(D / "guardados/mi parche (1).xdelta", casa / "Downloads/lo que sea.xdelta")
sitio = D / "instalado"; shutil.rmtree(sitio, ignore_errors=True); app = "Launcher.app" if sys.platform == "darwin" else exe.name
copia = sitio / app / "Contents/MacOS" / exe.name if sys.platform == "darwin" else sitio / app; copia.parent.mkdir(parents=True); shutil.copy(exe, copia)
def abre(e, **mas): return subprocess.Popen([str(e), "-sin-navegador"], stdout=subprocess.PIPE, text=True, env=ENV | mas)
p = abre(copia)
try:
    url = p.stdout.readline().strip(); assert url.startswith("http://127.0.0.1:"), url
    raiz = url.rsplit("/", 2)[0]
    for u, m, h in [(raiz + "/", "GET", {}), (raiz + "/otra/eventos", "GET", {}), (url + "cancelar", "POST", {}), (url, "GET", {"Host": "malo.example"})]:
        try: urllib.request.urlopen(urllib.request.Request(u, method=m, headers=h)); raise SystemExit("deja pasar " + u)
        except urllib.error.HTTPError as e: assert e.code == 403
    with sync_playwright() as w:
        b = w.chromium.launch(channel=canal); g = b.new_page(viewport={"width": 1120, "height": 860})
        fallos = []; g.on("pageerror", lambda e: fallos.append(str(e))); g.on("console", lambda m: m.type == "error" and fallos.append(m.text))
        g.goto(url); g.wait_for_timeout(1000); print(fallos) if fallos else None; expect(g.locator(".juego")).to_have_count(6)
        g.click("#elegir"); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(D)); g.press(".sitio input", "Enter")
        g.get_by_role("button", name="Vita3K datos").wait_for()
        if fotos: g.screenshot(path=fotos / "elegir.png")
        g.get_by_role("button", name="Usar esta carpeta").click(); time.sleep(.5)
        assert g.locator("dialog[open]").count() == 1          # ahí no hay juegos: lo dice y no se cierra
        g.get_by_role("button", name="Vita3K datos").click(); expect(g.locator(".sitio input")).to_have_value(str(datos))
        g.get_by_role("button", name="Usar esta carpeta").click()
        expect(g.get_by_text("En japonés", exact=True)).to_have_count(6)
        if fotos: g.screenshot(path=fotos / "japones.png", full_page=True)
        for i, (j, l) in enumerate(JUEGOS.items()):
            g.get_by_role("button", name="Instalar " + NOMBRES[i]).click()
            expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000)
            for a in l: igual(j, a, "es")
            if fotos and i == 0: g.screenshot(path=fotos / "listo.png")
            g.get_by_role("button", name="Vale").click()
        expect(g.get_by_text("En castellano", exact=True)).to_have_count(6); suelto("PCSG99902", "jp"); suelto("PCSG99904", "es")
        # quien puso la traducción con un launcher anterior solo tiene el .cpk: se le ofrece terminar
        c = g.locator(".juego").nth(3); x = datos / "ux0/app/PCSG99904/thumbnail/save_icon_99.png"; os.replace(str(x) + ".japones", x); g.reload()
        expect(c.get_by_text("Instalación a medias")).to_be_visible(); expect(c.get_by_text("Tienes la Prueba")).to_be_visible(); c.get_by_role("button", name="Terminar").click()
        expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!"); suelto("PCSG99904", "es"); g.get_by_role("button", name="Vale").click()
        # un dibujo que no es el original se respeta y se avisa
        os.remove(str(x) + ".japones"); x.write_bytes(b"mio"); (datos / "ux0/app/PCSG99904/data/GAME.cpk").write_bytes(b"x"); g.reload(); c.get_by_role("button", name="Instalar").click()
        expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000); expect(g.locator("#cuerpo")).to_contain_text("thumbnail/save_icon_99.png: no es el original japonés")
        if fotos: g.screenshot(path=fotos / "nota.png")
        assert x.read_bytes() == b"mio"; g.get_by_role("button", name="Vale").click(); [y.unlink() for y in (datos / "ux0/app/PCSG99904/data").glob("*.anterior*")]
        shutil.copy(D / "esperado/PCSG99904suelto.jp", x); g.reload(); c.get_by_role("button", name="Terminar").click()
        expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!"); suelto("PCSG99904", "es"); g.get_by_role("button", name="Vale").click(); expect(g.get_by_text("En castellano", exact=True)).to_have_count(6)
        if fotos:
            g.screenshot(path=fotos / "castellano.png", full_page=True)
            g.set_viewport_size({"width": 390, "height": 800}); g.screenshot(path=fotos / "estrecho.png")
            assert g.evaluate("document.documentElement.scrollWidth<=innerWidth"); g.set_viewport_size({"width": 1120, "height": 860})
        # archivo roto: explica y ofrece elegir el original
        r = datos / "ux0/app/PCSG99902/data"; (r / "GAME.cpk").write_bytes(b"x"); (r / "GAME.cpk.japones").rename(D / "guardado.cpk")
        g.reload(); g.get_by_role("button", name="Instalar " + NOMBRES[1]).click()
        expect(g.locator("#titulo")).to_have_text("No he podido seguir")
        if fotos: g.screenshot(path=fotos / "error.png")
        g.get_by_role("button", name="Elegir el original").click(); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(D)); g.press(".sitio input", "Enter")
        g.get_by_role("button", name="Usar guardado.cpk").click()
        expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000); igual("PCSG99902", "GAME.cpk", "es")
        g.get_by_role("button", name="Vale").click()
        # versiones: una vieja que solo está en el ordenador, con otro nombre, y una pre-release más nueva que la estable
        def elige(n, v): g.get_by_label("Versión de la traducción de " + NOMBRES[n]).select_option(v)
        def cambia(n, boton, v, estado):
            c = g.locator(".juego").nth(n); c.get_by_role("button", name=boton).click()
            expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000); igual(f"PCSG9990{n+1}", "GAME.cpk", v)
            g.get_by_role("button", name="Vale").click(); expect(c.get_by_text(estado)).to_be_visible()
        assert g.get_by_label("Versión de la traducción de " + NOMBRES[0]).locator("option").all_inner_texts() == ["Estable: aún no hay", "Beta (en pruebas): Prueba", "Tu archivo (.xdelta): elegir…"]
        assert g.get_by_label("Versión de la traducción de " + NOMBRES[1]).locator("option").all_inner_texts() == ["Estable (recomendada): Prueba", "Beta (en pruebas): Beta", "Tu archivo (.xdelta): elegir…"]
        assert g.get_by_label("Versión de la traducción de " + NOMBRES[2]).locator("option").all_inner_texts()[:2] == ["Estable (recomendada): Prueba", "Beta: ahora no hay"]
        expect(g.get_by_label("Versión de la traducción de " + NOMBRES[0])).to_have_value("pruebas"); expect(g.get_by_label("Versión de la traducción de " + NOMBRES[1])).to_have_value("")
        def suyo(f):
            elige(0, "*"); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(D / "guardados")); g.press(".sitio input", "Enter"); g.get_by_role("button", name=f"Usar {f}").click()
        suyo("mi parche (1).xdelta"); g.locator("#botones").get_by_role("button", name="Ahora no").click(); expect(g.get_by_role("option", name="Tu archivo (.xdelta): Vieja")).to_have_count(1); cambia(0, "Cambiar", "otra", "Tienes la Vieja")
        elige(1, "pruebas"); expect(g.get_by_text("Hay traducción nueva. ")).to_be_visible(); cambia(1, "Actualizar", "otra", "Tienes la Beta"); suelto("PCSG99902", "es")
        elige(1, ""); expect(g.get_by_text("Tienes una más nueva")).to_be_visible()
        elige(0, "pruebas"); expect(g.locator("#novedades").get_by_role("button", name="Actualizar el juego")).to_be_visible()
        if fotos: g.screenshot(path=fotos / "versiones.png", full_page=True)
        # un .xdelta elegido a mano: el bueno deja elegida su versión; uno desconocido no se usa
        (D / "guardados/raro.xdelta").write_bytes(b"nada")
        suyo("raro.xdelta"); expect(g.get_by_text("No reconozco ese parche")).to_be_visible()
        g.get_by_role("button", name="Usar mi parche (1).xdelta").click(); expect(g.locator("#titulo")).to_have_text("Parche reconocido")
        g.locator("#botones").get_by_role("button", name="Ahora no").click(); expect(g.get_by_label("Versión de la traducción de " + NOMBRES[0])).to_have_value("Vieja")
        # con dos atrasados, un solo botón los actualiza
        elige(0, "pruebas"); elige(1, ""); cambia(1, "Cambiar", "es", "Tienes la Prueba"); suelto("PCSG99902", "jp"); elige(1, "pruebas")
        g.get_by_role("button", name="Actualizar los 2 juegos").click(); expect(g.locator("#titulo")).to_have_text("¡Listo, al día!", timeout=60000)
        igual("PCSG99901", "GAME.cpk", "es"); igual("PCSG99902", "GAME.cpk", "otra"); g.get_by_role("button", name="Vale").click()
        # Visual C++, solo en Windows: avisa, no abre una descarga dañada y se puede dejar para otro día
        vc = g.locator(".novedad", has_text="Visual C++"); expect(vc).to_have_count(int(os.name == "nt"))
        if os.name == "nt":
            expect(vc).to_contain_text("ha salido el 14.9999.1.0")
            if fotos: g.screenshot(path=fotos / "vc.png", full_page=True)
            vc.get_by_role("button", name="Actualizarlo").click(); expect(g.locator("#titulo")).to_have_text("Instalar Visual C++")
            if fotos: g.screenshot(path=fotos / "vc2.png")
            g.get_by_role("button", name="Instalar", exact=True).last.click(); expect(g.locator("#titulo")).to_have_text("No he podido instalarlo", timeout=20000)
            expect(g.locator("#cuerpo")).to_contain_text("no se ha descargado bien"); g.get_by_role("button", name="Cerrar").click()
            vc.get_by_role("button", name="Ahora no").click(); expect(vc).to_have_count(0)
        # el launcher se cambia por el nuevo, en la misma ventana, y recuerda lo elegido
        expect(g.get_by_text("Tienes la 1.1.1 y ha salido la 9.9.9.")).to_be_visible(); antes = copia.read_bytes()
        g.get_by_role("button", name="Actualizar el launcher").click(); expect(g.locator("#version")).to_have_text("Launcher 9.9.9.", timeout=60000)
        assert copia.read_bytes() != antes and g.url != url; raiz = g.url.rsplit("/", 2)[0]; p.wait(20); expect(g.locator("#novedades > *")).to_have_count(0)
        g.click("#elegir"); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(datos)); g.press(".sitio input", "Enter"); g.get_by_role("button", name="Usar esta carpeta").click()
        expect(g.get_by_label("Versión de la traducción de " + NOMBRES[1])).to_have_value("pruebas"); expect(g.get_by_text("En castellano", exact=True)).to_have_count(6)
        t = time.time()
        while list(sitio.glob("*.viejo")): assert time.time() - t < 20, "no se borra el launcher viejo"; time.sleep(.5)
        assert [x.name for x in sitio.iterdir()] == [app], list(sitio.iterdir())
        for i, (j, l) in enumerate(JUEGOS.items()):
            g.get_by_role("button", name="Volver al japonés en " + NOMBRES[i]).click()
            expect(g.locator("#titulo")).to_have_text("Vuelve a estar en japonés", timeout=60000)
            for a in l: igual(j, a, "jp")
            g.get_by_role("button", name="Vale").click()
        expect(g.get_by_text("En japonés", exact=True)).to_have_count(6); suelto("PCSG99902", "jp"); suelto("PCSG99904", "jp")
        assert not fallos, fallos
        b.close()
    t = time.time()
    while True:                                                # el nuevo también termina solo: su dirección deja de responder
        try: urllib.request.urlopen(raiz + "/", timeout=2)
        except urllib.error.HTTPError: pass
        except OSError: break
        assert time.time() - t < 30, "el launcher no termina"; time.sleep(.5)
    print("OK. Al cerrar la página, el launcher termina solo en %.0f s." % (time.time() - t))
    if os.name == "nt":                                        # instalado con winget: lo cambia winget, aquí de mentira
        d = casa / "Microsoft/WinGet/Packages/liln0e.DLCastellano_x"; d.mkdir(parents=True); w1 = d / "DL-castellano-Windows.exe"; shutil.copy(exe, w1)
        falso = casa / "falso"; falso.mkdir(); (falso / "winget.cmd").write_text(f'@echo %*> "{casa}\\orden.txt"\n@copy /y "{D}\\testigo.exe" "{w1}" >nul\n', "mbcs")
        p = abre(w1, PATH=str(falso) + os.pathsep + os.environ["PATH"]); url = p.stdout.readline().strip()
        with sync_playwright() as w:
            b = w.chromium.launch(channel=canal); g = b.new_page(); g.goto(url)
            g.get_by_role("button", name="Actualizar el launcher").click(); expect(g.locator("#titulo")).to_have_text("Actualizando con winget"); p.wait(20)
            t = time.time()
            while not (d / (w1.name + ".abierto")).exists(): assert time.time() - t < 30, "no se vuelve a abrir"; time.sleep(.5)
            assert (casa / "orden.txt").read_text().split() == "upgrade --id liln0e.DLCastellano --exact --silent --disable-interactivity".split()
            b.close(); print("OK con winget de mentira.")
finally:
    if p.poll() is None: p.kill()
