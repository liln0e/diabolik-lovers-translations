# Compila la app con la imagen oficial de VitaSDK en Docker. Sale en sal/.
# construir.sh [catalogo.json]
set -e
cd "$(dirname "$0")"
mkdir -p sal
cp "${1:-../docs/launcher/catalogo.json}" sal/catalogo.json
docker run --rm -v "$PWD":/v -w /v vitasdk/vitasdk:latest sh -ec '
  mkdir -p /tmp/b; cp sal/catalogo.json /tmp/b/
  cp "$(for f in /etc/ssl/certs/ca-certificates.crt /etc/ssl/cert.pem; do [ -f $f ] && echo $f && break; done)" /tmp/b/cacert.pem
  cmake -S . -B /tmp/b >/tmp/log 2>&1 || { cat /tmp/log; exit 1; }
  cmake --build /tmp/b -j4 >/tmp/log 2>&1 || { cat /tmp/log; exit 1; }; grep -E "src|motor" /tmp/log | grep -iE "warning" || true
  cp /tmp/b/DL-castellano-Vita.vpk sal/'
ls -l sal
