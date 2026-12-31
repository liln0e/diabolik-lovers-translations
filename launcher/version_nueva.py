"""Pone una versión de un juego en el catálogo del launcher. No sube nada.
Uso: python version_nueva.py <id del juego> <nombre> <pre|estable> <release> <carpeta del juego japonés> archivo=parche[,parche a mano] ...
Ejemplo, con un .cpk y un dibujo suelto:
  python version_nueva.py PCSG00476 "Pre-release 4" pre dl2-prerelease4 "D:/juegos/PCSG00476" GAME.cpk=P4-launcher.xdelta,P4-GAME.xdelta thumbnail/save_icon_99.png=P4-miniatura.xdelta
- La carpeta es la que tiene dentro «data», con los archivos japoneses originales.
- Un .cpk se busca en data. Cualquier otro archivo lleva su ruta dentro de la carpeta del juego.
- Aplica cada parche con xdelta3 (en el PATH o en la variable XDELTA3) para saber cómo queda el archivo.
Si la versión ya está, la cambia: sirve para poner otros parches antes de publicar. Se puede repetir.
Solo se descargan la versión más nueva y la estable más nueva: a las demás les quita el enlace.
Deja al día web/catalogo.json y docs/launcher (catálogo y parches)."""
import hashlib, json, os, pathlib, re, shutil, subprocess, sys, tempfile
L = pathlib.Path(__file__).resolve().parent; WEB = L.parent / "docs/launcher"; CAT = L / "web/catalogo.json"
BAJA = "https://github.com/liln0e/diabolik-lovers-translations/releases/download/"

def huella(f):
    with open(f, "rb") as x: return {"bytes": os.path.getsize(f), "sha256": hashlib.file_digest(x, "sha256").hexdigest()}

def main():
    if len(sys.argv) < 7: sys.exit(__doc__)
    tid, nombre, canal, release, carpeta, *pares = sys.argv[1:]; carpeta = pathlib.Path(carpeta)
    if canal not in ("pre", "estable"): sys.exit("El canal es pre o estable.")
    cat = json.loads(CAT.read_text("utf-8")); j = next((x for x in cat["juegos"] if x["id"] == tid), None)
    if not j: sys.exit(f"{tid} no está en el catálogo: añade antes su ficha, sin archivos.")
    v = {"nombre": nombre, "canal": canal, "archivos": [], "sueltos": []}; usa = {}
    base = {g: {a["nombre"]: a["original"] for a in j.get(g, [])} for g in ("archivos", "sueltos")}
    for par in pares:
        ruta, _, l = par.partition("="); l = [pathlib.Path(x) for x in l.split(",")]
        g = "archivos" if ruta.endswith(".cpk") else "sueltos"; original = carpeta / ("data/" + ruta if g == "archivos" else ruta); o = huella(original)
        if base[g].setdefault(ruta, o) != o: sys.exit(f"{original} no es el japonés original del catálogo.")
        with tempfile.TemporaryDirectory() as t:
            sale = []
            for i, x in enumerate(l):
                f = pathlib.Path(t) / str(i)
                subprocess.run([os.environ.get("XDELTA3", "xdelta3"), "-d", "-B", "1073741824", "-s", original, x, f], check=True); sale.append(huella(f))
        if any(s != sale[0] for s in sale): sys.exit(f"Los parches de {ruta} no dan el mismo archivo.")
        c = {"nombre": ruta, "resultado": sale[0], "parche": {"nombre": l[0].name, **huella(l[0]), "url": f"{BAJA}{release}/{l[0].name}"}}
        if len(l) > 1: c["a-mano"] = huella(l[1])
        v[g].append(c); usa[l[0].name] = l[0]; print(f"{ruta}: {sale[0]['bytes']} bytes, {sale[0]['sha256']}")
    if not v["archivos"]: sys.exit("Falta algún .cpk.")
    vs = j.get("versiones", []); i = next((i for i, x in enumerate(vs) if x["nombre"] == nombre), None)
    if i is None: vs.insert(0, v)
    else: vs[i] = v
    ultima = next((x for x in vs if x["canal"] == "estable"), vs[0])
    for x in vs:
        if not x.get("sueltos"): x.pop("sueltos", None)
        if x is not vs[0] and x is not ultima:
            for c in x["archivos"] + x.get("sueltos", []): c["parche"]["url"] = ""
    # Arriba va la recomendada, que es lo único que leen los launchers anteriores al 1.1. Todo lo demás cuenta como anterior.
    antes = {a["nombre"]: [a["resultado"], *a.get("anteriores", [])] for a in j.get("archivos", [])}
    arriba = []
    for c in ultima["archivos"]:
        otras = [h for h in [y["resultado"] for x in vs for y in x["archivos"] if y["nombre"] == c["nombre"]] + antes.get(c["nombre"], []) if h != c["resultado"]]
        arriba.append({"nombre": c["nombre"], "original": base["archivos"][c["nombre"]], "resultado": c["resultado"], "parche": c["parche"], "anteriores": [h for k, h in enumerate(otras) if h not in otras[:k]]})
    j.update(version=ultima["nombre"], archivos=arriba); j.pop("versiones", None); j.pop("sueltos", None)
    if base["sueltos"]: j["sueltos"] = [{"nombre": n, "original": o} for n, o in base["sueltos"].items()]
    j["versiones"] = vs
    t = json.dumps(cat, ensure_ascii=False, indent=2) + "\n"
    for f in (CAT, WEB / "catalogo.json"): f.write_text(t, "utf-8", newline="\n")
    (WEB / "parches").mkdir(exist_ok=True)
    for n, f in usa.items(): shutil.copy(f, WEB / "parches" / n)
    vivos = {c["parche"]["nombre"] for x in cat["juegos"] for y in x.get("versiones", []) for c in y["archivos"] + y.get("sueltos", []) if c["parche"]["url"]}
    for f in (WEB / "parches").glob("*.xdelta"):
        if f.name not in vivos: f.unlink(); print("Quitado de la web:", f.name)
    print(f"{j['nombre']}: {nombre} puesta. Sube los parches a la release {release} antes que main, y comprueba con: go test . ./nucleo")

main()
