# Launcher

Pone y quita los parches de Diabolik Lovers en Vita3K. Es el mismo programa para
Windows, Linux y macOS, y hay una versión web para Android.

- **App:** un solo archivo hecho en Go. Abre una ventana del navegador que solo habla con tu equipo, busca los juegos, descarga el parche que toque y comprueba el SHA-256 de todo. Si algo falla, el juego se queda como estaba.
- **Web:** el mismo motor en WebAssembly. Los archivos se leen y se crean en tu dispositivo, no se suben.
- **Internet:** la app mira en la web del proyecto si hay catálogo o launcher nuevos (`catalogo.json` y `version.json`) y baja los parches de las releases. No envía nada. Sin conexión, deja el `.xdelta` junto al launcher.
- **Actualizarse:** solo cuando la persona pulsa el botón. Comprueba el SHA-256, se cambia por el nuevo y lo abre; si no arranca, vuelve el anterior. Si lo instaló winget, se lo pide a winget.

- **Visual C++ (solo Windows):** el launcher no lo usa, pero Vita3K sí. Lee del registro la versión instalada, la compara con la última del [catálogo público de winget](https://github.com/microsoft/winget-pkgs/tree/master/manifests/m/Microsoft/VCRedist/2015%2B/x64) y, si se lo pides, baja el instalador de Microsoft, comprueba su SHA-256 y lo abre.

| Carpeta | Qué hay |
|---|---|
| `vcdiff/` | Lector de parches xdelta (VCDIFF, sin compresión secundaria o con LZMA) |
| `nucleo/` | Catálogo, búsqueda de juegos, instalar y volver al japonés |
| `wasm/`, `web/` | Versión web e interfaz común |
| `pruebas/` | Juegos de mentira y pruebas de principio a fin |

Para compilarlo hace falta Go 1.27: `bash construir.sh`. Los parches se crean con
`xdelta3 -e -9 -S none -A -B 1073741824`.

**Añadir una versión.** `python version_nueva.py` la pone en el catálogo a partir de los parches y del juego japonés, y
copia los parches a la web. Si cambian antes de publicar, se ejecuta otra vez con los nuevos. Sin argumentos explica cómo se usa.

**El catálogo por dentro.** Es `web/catalogo.json`. Para añadir un juego, ponle antes su ficha a mano:

- `subtitulo` lleva la consola y, si la tiene, la edición. Un juego de otra consola, sin `archivos`, sale como «Sin traducir todavía».
- `tipo` es la etiqueta que sale junto al número: `Historia principal`, `Fandisk` o `Spin-off`.
- `idioma` es opcional y, si falta, es castellano. Las versiones en otro idioma no salen en este launcher: se pueden añadir al catálogo sin que se mezclen.
- `versiones` va de la más nueva a la más vieja. Cada una lleva su `canal`: `estable` o `pre`.
- Una versión que ya no se descarga lleva la `url` vacía: solo la ve quien tenga su parche. `a-mano` es la huella del `.xdelta` normal.
- `version` y `archivos`, arriba, repiten la versión recomendada: la estable más nueva o, si no hay, la pre-release más nueva. Es lo que leen los launchers anteriores al 1.1. `go test .` avisa si no coinciden.
- Todas las versiones de un juego tienen que cambiar los mismos archivos. Las que no, no se ofrecen.
- `sueltos` lleva los archivos que van fuera de los `.cpk`, como una miniatura. En el juego se pone su ruta y su original; en cada versión, su resultado y su parche. Una versión que no lo nombra lo deja en japonés. Si no se puede cambiar, el launcher avisa y el resto se instala igual. Los launchers anteriores al 1.1.1 no lo ven y ponen solo los `.cpk`.
- Los parches con `url` van también en `docs/launcher/parches/`, que es de donde los lee la web.

**Añadir otra consola.** Su `plataforma` va en `nucleo/catalogo.go`, y las carpetas de su emulador, en
`nucleo/buscar.go`. Los launchers que no la conocen se la saltan.

**Publicar un launcher nuevo.** Sube `Version` en `actualizar.go`, compila y ejecuta `python publicar.py`, que prepara
`version.json`, los enlaces y los manifiestos de winget. Primero la release y después `main`, para que nadie vea un aviso sin descarga.

Licencia [MIT](LICENSE), solo para el launcher. La traducción y los parches siguen con
[CC BY-NC-SA 4.0](../LICENSE).
