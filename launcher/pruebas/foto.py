"""Hace docs/capturas/launcher.png con la interfaz de verdad y el catálogo actual: los juegos con parche salen listos para instalar.
Los tres primeros enseñan las tres opciones de versión: estable, beta y archivo propio. Lo que aún no exista se simula, y el pie de la imagen lo dice.
Uso, desde launcher/: python pruebas/foto.py [canal del navegador, p. ej. chrome]"""
import json, pathlib, re, sys
from playwright.sync_api import sync_playwright
W = pathlib.Path(__file__).resolve().parents[1] / "web"
VER = re.search(r'var Version = "([^"]+)', (W.parent / "actualizar.go").read_text("utf-8"))[1]
juegos = []
for j in json.loads((W / "catalogo.json").read_text("utf-8"))["juegos"]:
    r = "ux0/app/" + j["id"] if j.get("archivos") else ""
    juegos.append({"id": j["id"], "numero": j["numero"], "nombre": j["nombre"], "subtitulo": j.get("subtitulo", ""), "tipo": j.get("tipo", ""), "version": j.get("version", ""), "elegida": "", "puesta": "",
                   "versiones": [{"nombre": v["nombre"], "canal": v["canal"], "enLinea": True, "local": False} for v in j.get("versiones", []) if v["archivos"][0]["parche"]["url"]],
                   "estado": "japones" if r else "sin-parche", "originales": False, "ruta": r, "rutas": [r] if r else []})
uno, _, tres = juegos[:3]
if not any(v["canal"] == "estable" for v in uno["versiones"]): uno["versiones"].insert(0, {"nombre": "1.0", "canal": "estable", "enLinea": True, "local": False})
suya = "Pre-release 2"; tres["elegida"] = suya; tres["versiones"].append({"nombre": suya, "canal": "pre", "enLinea": False, "local": True})
V = json.dumps({"modo": "app", "sistema": "windows", "buscando": False, "juegos": juegos, "trabajo": None, "launcher": {"version": VER}}, ensure_ascii=False)
def sirve(r):
    n = r.request.url.rsplit("/", 1)[1] or "index.html"
    if n == "eventos": return r.fulfill(content_type="text/event-stream", body=f"data: {V}\n\n")
    r.fulfill(path=W / {"motor.js": "motor-app.js"}.get(n, n))
with sync_playwright() as p:
    b = p.chromium.launch(channel=sys.argv[1] if len(sys.argv) > 1 else None)
    g = b.new_page(viewport={"width": 1120, "height": 800}, device_scale_factor=1.5)
    g.route("**/*", sirve); g.goto("http://launcher.test/"); g.wait_for_selector(".juego")
    alto = g.evaluate("Math.ceil(document.querySelector('footer').getBoundingClientRect().bottom+scrollY)"); g.set_viewport_size({"width": 1120, "height": alto}); g.wait_for_timeout(300)
    print("Medidas para el HTML: 640 x", round(640 * alto / 1120)); g.screenshot(path=W.parents[1] / "docs/capturas/launcher.png"); b.close()
print("Con parche:", ", ".join(j["nombre"] for j in juegos if j["ruta"]))
