# Uso: bash pruebas/preparar.sh <carpeta de trabajo> [puerto]
# Deja juegos de mentira y un launcher compilado para ellos en cada sistema.
set -e
cd "$(dirname "$0")/.."; [ -f entorno.sh ] && command -v cygpath >/dev/null && . ./entorno.sh
RAIZ="$PWD"; mkdir -p "$1"; D="$(cd "$1" && { pwd -W 2>/dev/null || pwd; })"; N=; P="${2:-9123}"; U="http://127.0.0.1:$P/"
rm -rf "$D/fuente" "$D/Vita3K datos" "$D/esperado" "$D/guardado.cpk" "$D/guardados" "$D/web" "$D/casa"; mkdir -p "$D/fuente"
cp -r go.mod go.sum *.go nucleo vcdiff web "$D/fuente/"
go run ./pruebas/mundo "$D" "$U"
cp "$D/web/catalogo.json" "$D/fuente/web/catalogo.json"
cd "$D/fuente"
for o in ${SISTEMAS:-windows/amd64 linux/amd64 darwin/arm64}; do
  e=; [ "${o%/*}" = windows ] && e=.exe
  X="-s -w -X main.urlCatalogo=${U}catalogo.json -X main.urlVersion=${U}version.json -X main.paginas=$U -X main.urlVC=${U}vc.json -X main.manifVC=${U}vc/ -X main.origenVC=$U -X dlcastellano/nucleo.Origen=$U"
  export GOOS=${o%/*} GOARCH=${o#*/}
  go build -buildvcs=false -ldflags="$X" -o "../launcher-$GOOS$e" .
  go build -buildvcs=false -ldflags="$X -X main.Version=9.9.9" -o "../web/DL-castellano-nuevo-$GOOS$e" .
  [ $GOOS = windows ] && (cd "$RAIZ" && go build -ldflags="-H windowsgui" -o "$D/testigo.exe" ./pruebas/testigo)
  if [ $GOOS = darwin ]; then # en macOS lo que se cambia es la app entera, y llega en un ZIP
    [ "$(uname)" = Darwin ] || continue
    A="$D/nueva/Launcher.app"; mkdir -p "$A/Contents/MacOS"; mv "../web/DL-castellano-nuevo-darwin" "$A/Contents/MacOS/launcher-darwin"
    ditto -c -k --norsrc --keepParent "$A" "../web/DL-castellano-nuevo-macOS.zip"; rm -r "$D/nueva"
    N="$N darwin=DL-castellano-nuevo-macOS.zip"; continue
  fi
  N="$N $GOOS-$GOARCH=DL-castellano-nuevo-$GOOS$e"
done
unset GOOS GOARCH; cd "$RAIZ"
go run ./pruebas/mundo "$D" "$U" $N
