# App para PS Vita

En desarrollo, sin probar todavía en una consola.

Descarga la traducción de las releases, lee el juego original instalado en la
Vita y crea en `ux0:rePatch` el archivo en castellano. No escribe nunca en la
carpeta del juego, comprueba el resultado y puede volver al japonés.

- **Lista de versiones:** la misma que usa el launcher de PC.
- **Hace falta:** una Vita con HENkaku o Ensō, las aplicaciones no seguras activadas, rePatch reLoaded y tu copia original del juego.
- **Parches a mano:** los `.xdelta` del launcher se pueden dejar en `ux0:data/DLCASTELLANO/parches`.

| Carpeta | Qué hay |
|---|---|
| `motor/` | Lector de xdelta, catálogo e instalación; se prueba también en el PC |
| `src/` | Pantallas, red y lo propio de la consola |
| `pruebas/` | Juego de mentira y pruebas del motor |
| `terceros/` | cJSON |

Para compilarla: `bash construir.sh` (Docker, con la imagen oficial de VitaSDK).
Para probar el motor: `bash pruebas/prueba.sh`.

Licencia [MIT](../launcher/LICENSE), solo para la app. La traducción y los parches
siguen con [CC BY-NC-SA 4.0](../LICENSE).
