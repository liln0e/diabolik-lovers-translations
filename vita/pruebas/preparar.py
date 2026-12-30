"""Crea un juego de mentira, sus parches y un catalogo: preparar.py CARPETA"""
import hashlib, json, os, random, subprocess, sys
m = sys.argv[1]
for d in ("app/PCSG00001/data", "red", "bien"):
    os.makedirs(f"{m}/{d}", exist_ok=True)
r = random.Random(7)
def huella(b): return {"bytes": len(b), "sha256": hashlib.sha256(b).hexdigest()}
def mover(b):  # inserta, borra, repite y cambia de sitio trozos
    b = bytearray(b)
    for _ in range(400):
        i, n = r.randrange(len(b)), r.randrange(1, 9000)
        k = r.randrange(5)
        if k == 0: b[i:i] = r.randbytes(n)
        elif k == 1: del b[i:i + n]
        elif k == 2: b[i:i + n] = r.randbytes(n)
        elif k == 3: b[i:i] = bytes([r.randrange(256)]) * n
        else:
            o = r.randrange(len(b)); b[i:i] = b[o:o + n * 9]
    return bytes(b)
arch, vers = [], []
for nombre, parche, tam in (("GAME.cpk", "uno.xdelta", 30 << 20), ("STORY.cpk", "dos.xdelta", 300 << 10)):
    a = b"CPK " + r.randbytes(tam); b = mover(a)
    o, s, x = f"{m}/app/PCSG00001/data/{nombre}", f"{m}/bien/{nombre}", f"{m}/red/{parche}"
    open(o, "wb").write(a); open(s, "wb").write(b)
    subprocess.run(["xdelta3", "-f", "-e", "-9", "-S", "none", "-A", "-B", "1073741824", "-s", o, s, x], check=True)
    p = huella(open(x, "rb").read()) | {"nombre": parche, "url": "https://github.com/liln0e/diabolik-lovers-translations/releases/download/x/" + parche}
    arch.append({"nombre": nombre, "original": huella(a), "resultado": huella(b), "parche": p})
json.dump({"formato": 1, "juegos": [
    {"numero": 1, "plataforma": "switch", "id": "0100", "nombre": "De otra consola"},
    {"numero": 1, "plataforma": "vita3k", "id": "PCSG00001", "nombre": "De mentira", "archivos": arch,
     "versiones": [{"nombre": "Pre-release 2", "canal": "pre", "archivos": arch}]}]}, open(f"{m}/catalogo.json", "w"))
