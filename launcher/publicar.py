"""Prepara la publicación de una versión del launcher. No sube nada.
Uso: python publicar.py            (después de construir.sh y con la app de macOS en sal/)
Deja docs/launcher/version.json, que es donde los launchers miran si hay uno nuevo,
los manifiestos de winget en sal/winget y los enlaces de descarga del repo al día."""
import datetime, hashlib, json, pathlib, re, sys
L = pathlib.Path(__file__).resolve().parent; R = L.parent; SAL = L / "sal"
REPO = "https://github.com/liln0e/diabolik-lovers-translations"; ID = "liln0e.DLCastellano"
fuente = (L / "actualizar.go").read_text("utf-8")
V = re.search(r'var Version = "(\d+\.\d+\.\d+)"', fuente)[1]; assert f'"{ID}"' in fuente
T = f"launcher-{V}"; BAJA = f"{REPO}/releases/download/{T}/"
NOMBRES = {"windows-amd64": "DL-castellano-Windows.exe", "linux-amd64": "DL-castellano-Linux", "linux-arm64": "DL-castellano-Linux-arm64", "darwin": "DL-castellano-macOS.zip"}
faltan = [n for n in NOMBRES.values() if not (SAL / n).is_file()]
if faltan: sys.exit("Faltan en sal/: " + ", ".join(faltan) + ". La app de macOS sale de GitHub Actions.")
archivos = {}
for s, n in NOMBRES.items():
    b = (SAL / n).read_bytes(); archivos[s] = {"nombre": n, "bytes": len(b), "sha256": hashlib.sha256(b).hexdigest(), "url": BAJA + n}
def escribe(f, t): f.parent.mkdir(parents=True, exist_ok=True); f.write_text(t, "utf-8", newline="\n")
escribe(R / "docs/launcher/version.json", json.dumps({"formato": 1, "version": V, "pagina": f"{REPO}/releases/tag/{T}", "archivos": archivos}, ensure_ascii=False, indent=2) + "\n")

for f in ("README.md", "README.en.md", "docs/index.html", "docs/en/index.html", "docs/instalacion.md"):
    t = (R / f).read_text("utf-8")
    escribe(R / f, re.sub(re.escape(REPO) + r"/releases/download/[^/\s\"]+/(?=DL-castellano-(?:Windows|Linux|macOS))", BAJA, re.sub(re.escape(REPO) + r"/releases/tag/launcher-[\d.]+", f"{REPO}/releases/tag/{T}", t)))

M = "1.28.0"; W = SAL / "winget/manifests/l/liln0e/DLCastellano" / V
def manifiesto(tipo, sufijo, cuerpo):
    escribe(W / f"{ID}{sufijo}.yaml", f"# yaml-language-server: $schema=https://aka.ms/winget-manifest.{tipo}.{M}.schema.json\n\nPackageIdentifier: {ID}\nPackageVersion: {V}\n{cuerpo}ManifestType: {tipo}\nManifestVersion: {M}\n")
manifiesto("version", "", "DefaultLocale: es-ES\n")
w = archivos["windows-amd64"]
manifiesto("installer", ".installer", f"""InstallerType: portable
Commands:
- dl-castellano
ReleaseDate: {datetime.date.today()}
Installers:
- Architecture: x64
  InstallerUrl: {w['url']}
  InstallerSha256: {w['sha256'].upper()}
""")
manifiesto("defaultLocale", ".locale.es-ES", f"""PackageLocale: es-ES
Publisher: liln0e
PublisherUrl: https://github.com/liln0e
PublisherSupportUrl: {REPO}/issues
PackageName: Diabolik Lovers en castellano
PackageUrl: https://liln0e.github.io/diabolik-lovers-translations/
License: MIT
LicenseUrl: {REPO}/blob/main/launcher/LICENSE
ShortDescription: Launcher de una traducción de fans al castellano. Pone, actualiza y quita los parches en tu propia copia del juego.
Tags:
- parche
- ps-vita
- traduccion
- vita3k
ReleaseNotesUrl: {REPO}/releases/tag/{T}
""")
print(f"Launcher {V} preparado. Orden: 1) release {T} con los cuatro archivos, 2) subir main, 3) winget, si toca: {W}")
