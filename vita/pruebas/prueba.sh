# Prueba el motor en Linux. Hacen falta gcc, python3 y xdelta3.
set -e
cd "$(dirname "$0")"; T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
python3 preparar.py "$T/m"
gcc -std=gnu11 -O1 -g -Wall -Werror -fsanitize=address,undefined -o "$T/prueba" prueba.c ../motor/{vcdiff,sha256,catalogo,instalar,archivos_pc}.c ../terceros/cJSON.c
"$T/prueba" "$T/m" "$T/m/catalogo.json"
cmp "$T/m/bien/GAME.cpk" "$T/m/rePatch/PCSG00001/data/GAME.cpk"
cmp "$T/m/bien/STORY.cpk" "$T/m/rePatch/PCSG00001/data/STORY.cpk"
