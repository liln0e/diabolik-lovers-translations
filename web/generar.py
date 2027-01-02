"""Genera las dos páginas de la web: docs/index.html (español) y docs/en/index.html (inglés), y docs/sitemap.xml.
Uso: python web/generar.py                 escribe los archivos
     python web/generar.py --comprobar     no escribe: dice si están al día
Las cifras salen de las tablas de README.md (y se comparan con README.en.md); los enlaces del launcher,
de docs/launcher/version.json. Los textos de los dos idiomas están aquí, juntos: t("español", "inglés").
Los estilos están en docs/web.css y el código, en docs/web.js: esos se editan a mano."""
import hashlib, html, json, pathlib, re, sys
R = pathlib.Path(__file__).resolve().parent.parent; D = R / "docs"
REPO = "https://github.com/liln0e/diabolik-lovers-translations"; RAMA = REPO + "/blob/main/"
WEB = "https://liln0e.github.io/diabolik-lovers-translations/"
FECHA = "2027-01-02"  # última modificación, para sitemap.xml: cámbiala al tocar la web
GUIA = RAMA + "docs/instalacion.md"
archivos = json.loads((D / "launcher/version.json").read_text("utf-8"))["archivos"]
huella = lambda f: hashlib.sha256((D / f).read_text("utf-8").encode()).hexdigest()[:8]

def tabla(archivo, titulo):
    """Filas (parte, hechos, total) de la tabla de progreso que va debajo de ese título."""
    trozo = (R / archivo).read_text("utf-8").split(titulo, 1)[1].split("\n###", 1)[0].split("\n## ", 1)[0]
    filas = re.findall(r"^\| ([^|]+?) \| `[█░]+` ([\d.,]+) ?% \| ([\d.,]+) (?:de|/) ([\d.,]+) \|$", trozo, re.M)
    n = lambda s: int(re.sub(r"\D", "", s))
    for parte, p, a, b in filas: assert abs(float(p.replace(",", ".")) - 100 * n(a) / n(b)) < .051, (archivo, parte)
    return [(parte, n(a), n(b)) for parte, p, a, b in filas]
ES = {j: tabla("README.md", f"### 📊 Progreso del juego {j}") for j in (1, 2, 3)}
EN = {j: tabla("README.en.md", f"### 📊 Game {j} progress") for j in (1, 2, 3)}
for j in ES: assert len(ES[j]) > 7 and [f[1:] for f in ES[j]] == [f[1:] for f in EN[j]], f"Los dos README no coinciden en el juego {j}"

def pagina(idioma):
    es = idioma == "es"; t = lambda a, b: a if es else b
    raiz = "" if es else "../"; aqui = WEB + ("" if es else "en/")
    num = lambda n: f"{n:,}".replace(",", ".") if es else f"{n:,}"
    def pct(a, b):
        v = 100 * a / b; s = f"{v:.1f}" if a % b else f"{v:.0f}"
        return s.replace(".", ",") + " %" if es else s + "%"
    def a(url, texto, extra=""): return f'<a href="{url}"{extra}>{texto}</a>'
    dibujo = lambda i, c: f'<svg class="{c}" aria-hidden="true"><use href="#{i}"/></svg>'
    # Un solo dibujo por marco: las dos barras y la esquina, repetida en espejo, para que las líneas encajen con cualquier zoom.
    punta = '<g class="k"><use href="#esquina"/></g>'
    lado = f'<rect class="b"/>{punta}<svg x="100%" overflow="visible"><g transform="scale(-1 1)">{punta}</g></svg>'
    marco = f'<svg class="marco" aria-hidden="true">{lado}<svg y="100%" width="100%" overflow="visible"><g transform="scale(1 -1)">{lado}</g></svg></svg>'
    estrella = dibujo("estrella", "s")
    rojo = lambda url, texto: f'<a class="rojo" href="{url}">{estrella}<span>{texto}</span>{estrella}</a>'
    titulo = lambda texto, ident="": f'<h2{ident and f" id={chr(34)}{ident}{chr(34)}"}>{estrella}<span class="inicial">{texto}</span>{estrella}</h2>'
    tablas = ES if es else EN; elecciones = {"Elecciones", "Choices"}
    def suma(j):
        f = [x for x in tablas[j] if x[0] not in elecciones]
        return sum(x[1] for x in f), sum(x[2] for x in f)
    total = {j: suma(j) for j in tablas}

    # --- Cabecera y portada
    ALT_COMPARTIR = t("Diálogo de Ayato en castellano, en Haunted Dark Bridal", "Ayato speaking Spanish in Haunted Dark Bridal")
    TIT = t("Diabolik Lovers en español: parches para PS Vita y Vita3K", "Diabolik Lovers Spanish patches for PS Vita and Vita3K")
    DES = t("Parches en español castellano de liln0e para los tres primeros juegos de Diabolik Lovers de PS Vita, traducidos del japonés con ayuda de IA. Progreso, capturas y guía de instalación en Vita3K.",
            "Spanish (not English) patches by liln0e for the first three Diabolik Lovers games on PS Vita, translated from Japanese with the help of AI. Progress, screenshots and how to install them in Vita3K.")
    DES2 = t("Prueba en Vita3K los parches en castellano de liln0e para los tres primeros juegos de Diabolik Lovers de PS Vita, traducidos del japonés con ayuda de IA.",
             "Try liln0e's Spanish patches for the first three Diabolik Lovers games on PS Vita in Vita3K. Translated from Japanese into Spanish, not English, with the help of AI.")
    ld = {"@context": "https://schema.org", "@type": "CreativeWork", "name": t("Diabolik Lovers en español castellano", "Diabolik Lovers in Spanish"),
          "alternateName": ["Parche en español de Diabolik Lovers", "Diabolik Lovers Spanish patch"], "description": DES, "url": aqui,
          "image": WEB + "capturas/compartir.jpg", "inLanguage": "es-ES", "isAccessibleForFree": True, "license": "https://creativecommons.org/licenses/by-nc-sa/4.0/",
          "creator": {"@type": "Person", "name": "liln0e", "url": "https://github.com/liln0e"},
          "about": {"@type": "VideoGame", "name": "Diabolik Lovers", "gamePlatform": ["PlayStation Vita"]}}
    nav = "".join(a("#" + i, x) for i, x in [("juegos", t("Juegos", "Games")), ("progreso", t("Progreso", "Progress")), ("capturas", t("Capturas", "Screenshots")), ("instalar", t("Instalar", "Install")), ("hoja-de-ruta", t("Qué falta", "Roadmap"))])
    uno = lambda cod, url, nombre: f'<a href="{url}" lang="{cod}" hreflang="{cod}"' + (' aria-current="true"' if cod == idioma else "") + f' aria-label="{cod.upper()}: {nombre}" data-idioma>{cod.upper()}</a>'
    idiomas = uno("es", "./" if es else "../", "Español") + '<span aria-hidden="true">|</span>' + uno("en", "en/" if es else "./", "English")
    aviso = ('<aside class="aviso" id="aviso" lang="en" hidden><p>This page is also available in English. <a href="en/" hreflang="en" data-idioma>Read it in English</a></p><button type="button" aria-label="Close">×</button></aside>' if es else
             '<aside class="aviso" id="aviso" lang="es" hidden><p>Esta página también está en español. <a href="../" hreflang="es" data-idioma>Leerla en español</a></p><button type="button" aria-label="Cerrar">×</button></aside>')
    otros = " · ".join([a(archivos["darwin"]["url"], "macOS"), a(archivos["linux-amd64"]["url"], "Linux"), a(archivos["linux-arm64"]["url"], "Linux ARM64"), a(raiz + "launcher/", "Android (web)")])
    petalos = "".join(f'<svg class="petalo p{i}"><use href="#petalo"/></svg>' for i in range(1, 8)) + "".join(f'<svg class="murcielago m{i}"><use href="#murcielago"/></svg>' for i in (1, 2, 3))

    # --- Juegos
    vita = "PS Vita"; lim = "PS Vita · Limited V Edition"; PRI = t("Historia principal", "Main story"); FAN = t("Fandisk del", "Fandisc for game")
    juegos = [("I", "Haunted Dark Bridal", PRI, lim, t("El comienzo: Yui y los hermanos Sakamaki.", "The beginning: Yui and the Sakamaki brothers."), "titulo.jpg"),
              ("II", "More, Blood", PRI, lim, t("Sigue al 1 y suma a los hermanos Mukami.", "Follows game 1 and adds the Mukami brothers."), "j2-titulo.jpg"),
              ("III", "Vandead Carnival", FAN + " 2", vita, t("Una feria, minijuegos e historias más ligeras.", "A carnival, minigames and lighter stories."), "j3-titulo.jpg"),
              ("IV", "Dark Fate", PRI, vita, t("Sigue al 2 y suma a los hermanos Tsukinami.", "Follows game 2 and adds the Tsukinami brothers."), ""),
              ("V", "Lunatic Parade", FAN + " 4", vita, t("Un desfile e historias más ligeras.", "A parade and lighter stories."), ""),
              ("VI", "Lost Eden", PRI, vita, t("Sigue al 4 y suma a Kino.", "Follows game 4 and adds Kino."), ""),
              ("VII", "Chaos Lineage", "Spin-off", "Nintendo Switch", t("Otra versión de la historia: parte de los CD de audio del mismo nombre y no continúa Lost Eden.", "A different version of the story, based on the drama CDs of the same name; not a sequel to Lost Eden."), "")]
    UI = {1: t("interfaz al 100 %", "interface at 100%"), 2: t("interfaz hecha", "interface done"), 3: t("interfaz hecha", "interface done")}
    def ficha(j, x):
        rom, nom, tipo, con, que, img = x
        c = f'<li class="juego{"" if img else " nada"}">{marco}'
        if img: c += f'<img class="tapa" src="{raiz}capturas/{img}" width="960" height="540" alt="" loading="lazy">'
        c += f'<p class="numero">{t("Juego", "Game")} {rom} · {tipo}</p><h3 class="inicial">{nom}</h3><p class="sub">{con}</p><p class="que">{que}</p>'
        if not img: return c + f'<p class="estado"><b>{t("Sin empezar", "Not started")}</b></p></li>'
        a_, b_ = total[j]
        return c + (f'<p class="estado pone"><b>{t("Versión de prueba: pre-release 3", "Test version: pre-release 3")}</b><span>{t("Texto", "Text")} {pct(a_, b_)} · {UI[j]}</span></p>'
                    f'<progress max="{b_}" value="{a_}" aria-label="{nom}: {pct(a_, b_)}"></progress>'
                    f'<p class="dos">{a(f"#progreso-{j}", t("Por personajes", "By character"), f""" aria-label="{t("Progreso por personajes de", "Progress by character:")} {nom}" """.rstrip())}{a(f"{REPO}/releases/tag/dl{j}-prerelease3", t("Notas de la versión", "Release notes (in Spanish)"), f""" aria-label="{t("Notas de la versión de", "Release notes in Spanish:")} {nom}" """.rstrip())}</p></li>')
    fichas = "\n".join(ficha(j, x) for j, x in enumerate(juegos, 1))
    fichas += f'''
<li class="juego nada ancha">{marco}<p class="numero">{t("Recopilatorios y otras consolas", "Collections and other consoles")}</p><h3 class="inicial">{t("Más adelante", "Later on")}</h3>
<p><b>Nintendo Switch.</b> {t("Grand Edition (juegos 1 y 2), Chaos Lineage y Lunatic Fate Grand Edition (juegos 4 y 5), sin empezar. Irán después de los seis de PS Vita.", "Grand Edition (games 1 and 2), Chaos Lineage and Lunatic Fate Grand Edition (games 4 and 5). Not started: they come after the six PS Vita games.")}</p>
<p><b>PSP {t("y", "and")} PS4.</b> {t("Haunted Dark Bridal y More, Blood en PSP, y Grand Edition en PS4, en estudio: estoy mirando si se puede, no es una promesa.", "Haunted Dark Bridal and More, Blood on PSP, and Grand Edition on PS4. I am looking into whether it can be done; it is not a promise.")}</p></li>'''
    clase = {1: "pri", 2: "pri", 3: "fan", 4: "pri", 5: "fan", 6: "pri", 7: "spin"}
    orden = "".join(f'<li class="{clase[j]}"><span class="sello">{x[0]}</span><b>{x[1]}</b><small>{x[2]}</small></li>' for j, x in enumerate(juegos, 1))

    # --- Progreso
    UNI = t("mensajes", "messages"); DE = t("de", "of")
    FALTA = {(1, "Laito"): t("Faltan 452 mensajes de escenas para adultos, que traduciré al final", "452 messages from adult scenes are left; I will translate them last"),
             (1, "Subaru"): t("Faltan 370 mensajes de escenas para adultos, que traduciré al final", "370 messages from adult scenes are left; I will translate them last"),
             (3, "Sleeping Vampire"): t("De momento, este modo está entero en japonés", "For now, this mode is entirely in Japanese")}
    for (j, p), frase in FALTA.items():
        h, tot = next(x[1:] for x in tablas[j] if x[0] == p); assert h == 0 or str(tot - h) in frase, p
    mas = a("#hoja-de-ruta", t("Más abajo explico qué pasa con ellas", "More about them below"))
    INTRO = {1: t("Los 822 mensajes que faltan son escenas para adultos de las rutas de Laito y Subaru, y de momento salen en japonés.", "The 822 missing messages are adult scenes in the Laito and Subaru routes, and still appear in Japanese."),
             2: t("Los 10.071 mensajes que faltan son escenas sexuales, o mordiscos y besos con esa carga, y de momento salen en japonés.", "The 10,071 missing messages are sexual scenes, or bites and kisses with sexual overtones, and still appear in Japanese."),
             3: t("De los 3.622 que faltan, 2.356 son del modo Sleeping Vampire, que de momento está entero en japonés, y 1.266, de escenas sexuales, o de mordiscos y besos con esa carga.", "Of the 3,622 that are missing, 2,356 belong to Sleeping Vampire, a mode that is still entirely in Japanese, and 1,266 to sexual scenes, or bites and kisses with sexual overtones.")}
    for j in INTRO: assert num(total[j][1] - total[j][0]) in INTRO[j], j
    NOTA = {1: t("Datos de la pre-release 3, del 25 de diciembre de 2026. La interfaz está al 100 %: las 32 imágenes que tenían texto japonés. También puedes escribir tu nombre con minúsculas, tildes y eñe.", "Figures for pre-release 3, from 25 December 2026. The interface is at 100%: all 32 images that had Japanese text. You can also type your name with lowercase letters, accents and ñ."),
            2: t("Datos de la pre-release 3, del 26 de diciembre de 2026. La interfaz está en castellano: 62 imágenes y 3 animaciones.", "Figures for pre-release 3, from 26 December 2026. The interface is in Spanish: 62 images and 3 animations."),
            3: t("Datos de la pre-release 3, del 26 de diciembre de 2026. La cifra de cada personaje junta su ruta y sus historias secundarias. La interfaz está en castellano: 72 imágenes y 4 animaciones, con los tutoriales de los diez minijuegos.", "Figures for pre-release 3, from 26 December 2026. Each character's figure covers both the main route and the side stories. The interface is in Spanish: 72 images and 4 animations, including the tutorials of the ten minigames.")}
    def progreso(j):
        nom = juegos[j - 1][1]; h, tot = total[j]; s = f'''<details class="plegable" name="progreso" id="progreso-{j}">
<summary><span class="linea"><b>{juegos[j - 1][0]} · {nom}</b><span>{pct(h, tot)}</span></span><progress max="{tot}" value="{h}" aria-label="{nom}, {t("en total", "overall")}: {pct(h, tot)}"></progress></summary>
<p>{t("Van", "Translated so far:")} {num(h)} {DE} {num(tot)} {UNI}. {INTRO[j]} {mas}.</p>
<ul class="rutas">'''
        for p, x, y in tablas[j]:
            extra = f"<small>{FALTA[j, p]}</small>" if (j, p) in FALTA else ""
            uni = t("elecciones", "choices") if p in elecciones else UNI
            s += f'\n<li><div class="linea"><b>{p}</b><span>{pct(x, y)}</span></div><progress max="{y}" value="{x}" aria-label="{p}, {t("juego", "game")} {j}: {pct(x, y)}"></progress><small>{num(x)} {DE} {num(y)} {uni}</small>{extra}</li>'
        return s + f'\n</ul>\n<p class="nota">{NOTA[j]}</p>\n</details>'
    progresos = "\n".join(progreso(j) for j in (1, 2, 3))

    # --- Capturas: archivo, pie, texto alternativo
    FOTOS = {1: [("dialogo-ayato.jpg", t("Un diálogo con Ayato", "A dialogue with Ayato"), t("Ayato en el museo de cera: «¡Ja, ja, ja, ja! ¡Es que eres la leche! ¡Has reaccionado mejor de lo que esperaba!»", "Ayato in the wax museum, laughing in Spanish at how well Yui has reacted")),
                 ("titulo.jpg", t("La pantalla del título", "The title screen"), t("Pantalla del título con «Pulsa start»", "Title screen with “Press start” in Spanish")),
                 ("elegir-capitulo.jpg?v=3", t("Elegir capítulo", "Chapter select"), t("Pantalla «Elige capítulo» de la ruta de Ayato", "Chapter select screen for Ayato's route, in Spanish")),
                 ("perfil-kanato.jpg", t("El perfil de Kanato", "Kanato's profile"), t("Perfil de Kanato con su edad, comida favorita y aficiones en castellano", "Kanato's profile with his age, favourite food and hobbies in Spanish")),
                 ("extras.jpg", t("Los extras", "The extras"), t("Menú de extras: Escenario Heaven, Galería, Música, Vídeos y Perfiles", "Extras menu in Spanish: Heaven scenarios, gallery, music, videos and profiles")),
                 ("opciones.jpg", t("Las opciones", "The options"), t("Opciones del juego en castellano", "Game options in Spanish"))],
             2: [("j2-titulo.jpg", t("La pantalla del título", "The title screen"), t("Título de More, Blood con «Pulsa Start»", "More, Blood title screen with “Press Start” in Spanish")),
                 ("j2-dialogo-shuu.jpg", t("Yui, en la mansión", "Yui in the mansion"), t("Yui piensa: «Aún está atardeciendo… Shuu seguirá dormido, claro»", "Yui thinks, in Spanish, that the sun is still setting and Shuu must be asleep")),
                 ("j2-elegir-capitulo.jpg", t("Elegir capítulo", "Chapter select"), t("Pantalla «Elige capítulo» de Azusa", "Chapter select screen for Azusa, in Spanish")),
                 ("j2-eleccion.jpg", t("Una elección", "A choice"), t("Elección entre «Descansar» y «Levantarme»", "A choice in Spanish between resting and getting up"))],
             3: [("j3-titulo.jpg", t("La pantalla del título", "The title screen"), t("Título de Vandead Carnival con su menú: Historia, Cargar, Opciones y Extras", "Vandead Carnival title screen with its menu in Spanish: story, load, options and extras")),
                 ("j3-dialogo.jpg", t("Ayato, en la feria", "Ayato at the carnival"), t("Ayato habla con Yui en la avenida del castillo: «¡Pues claro! ¿No ves que les he ganado la partida a todos esos?»", "Ayato tells Yui, in Spanish, that of course he has beaten everyone else")),
                 ("j3-elegir-historia.jpg", t("Elegir historia", "Story select"), t("Pantalla «Elige historia»", "Story select screen in Spanish")),
                 ("j3-extras.jpg", t("Los extras", "The extras"), t("Menú de extras: Minijuegos, Galería, Música, Vídeos y Perfiles", "Extras menu in Spanish: minigames, gallery, music, videos and profiles"))]}
    galeria = ""
    for j, l in FOTOS.items():
        galeria += f'\n<h3 class="inicial" id="capturas-{j}">{juegos[j - 1][1]}</h3>\n<ul class="fotos f{len(l)}">'
        for f, pie, alt in l: galeria += f'\n<li><a class="foto" href="{raiz}capturas/{f}"><img loading="lazy" src="{raiz}capturas/{f}" width="960" height="540" alt="{html.escape(alt)}"><span>{pie}</span></a></li>'
        galeria += "\n</ul>"

    # --- Instalar y hoja de ruta
    fases = [(t("Juegos 1, 2 y 3 de PS Vita", "PS Vita, games 1, 2 and 3"), t("Ya hay versiones de prueba. Falta jugar enteros el 2 y el 3 y probar los tres en una PS Vita real.", "Test versions are out. I still have to play games 2 and 3 all the way through and test all three on a real PS Vita."), t("En pruebas", "Testing")),
             (t("Juegos 4, 5 y 6 de PS Vita", "PS Vita, games 4, 5 and 6"), "Dark Fate, Lunatic Parade " + t("y", "and") + " Lost Eden.", t("Sin empezar", "Not started")),
             (t("Escenas para adultos", "Adult scenes"), t("De momento salen en japonés, pero no se van a quedar así. Las traduciré al final, las de los seis juegos juntas, cuando el resto esté hecho.", "They are still in Japanese, but they won't stay that way. I'll translate them last, for all six games together, once everything else is done."), t("Al final", "At the end")),
             (t("Versiones estables", "Stable releases"), t("Cada juego de PS Vita al 100 %: texto, interfaz y escenas. Hasta entonces, solo publicaré versiones de prueba.", "Every PS Vita game at 100%: text, interface and scenes. Until then, I'll only publish test versions."), t("Objetivo", "Goal")),
             ("Nintendo Switch", "Grand Edition, Chaos Lineage " + t("y", "and") + " Lunatic Fate Grand Edition.", t("Después de PS Vita", "After PS Vita")),
             (t("Otras consolas", "Other consoles"), t("PSP y PS4.", "PSP and PS4."), t("En estudio", "Looking into it"))]
    ruta = "\n".join(f'<li><h3>{x}</h3><span class="chapa">{z}</span><p>{y}</p></li>' for x, y, z in fases)
    sp = t("", " (in Spanish)")
    instalar = t(f'''<li><b>Descarga el launcher</b> de tu sistema. En Android, abre la {a("launcher/", "versión web")}.</li>
<li><b>Cierra Vita3K</b> y abre el launcher.</li>
<li><b>Pulsa «Instalar».</b> Para deshacerlo, pulsa «Volver al japonés».</li>''',
f'''<li><b>Download the launcher</b> for your system. On Android, open the {a("../launcher/", "web version")}. The desktop launcher is in Spanish.</li>
<li><b>Close Vita3K</b> and open the launcher.</li>
<li><b>Click “Instalar”</b> (install). To undo it, click “Volver al japonés” (back to Japanese).</li>''')
    ayuda = [(t("Windows o macOS me avisan al abrirlo", "Windows or macOS shows a warning"),
              t(f"El launcher no lleva firma digital. En Windows, si sale «Windows protegió su PC», pulsa <b>Más información</b> y <b>Ejecutar de todas formas</b>. En macOS, ve a <b>Ajustes del Sistema</b> → <b>Privacidad y seguridad</b> y pulsa <b>Abrir igualmente</b>. {a(GUIA + '#avisos', 'Aquí explico por qué avisan')}.",
                f"The launcher is not digitally signed. On Windows, click <b>More info</b> and then <b>Run anyway</b>. On macOS, go to <b>System Settings</b> → <b>Privacy &amp; Security</b> and click <b>Open Anyway</b>. {a(GUIA + '#avisos', 'Why this happens')}{sp}.")),
             (t("Actualizar y volver al japonés", "Updating and going back to Japanese"),
              t(f"El launcher guarda tu juego original y tiene un botón para volver al japonés. Al abrirlo te avisa si hay una versión nueva de la traducción o del propio launcher, y con «Actualizar» lo hace todo. También puedes {a(GUIA + '#versiones', 'elegir otra versión')}.",
                f"The launcher keeps your original game and has a button to go back to Japanese. When you open it, it tells you if there is a new version of the translation or of the launcher itself: click “Actualizar” (update). You can also {a(GUIA + '#versiones', 'pick another version')}{sp}.")),
             (t("Vita3K no abre en Windows: Visual C++", "Vita3K won't open on Windows: Visual C++"),
              t(f"Vita3K necesita {a('https://aka.ms/vc14/vc_redist.x64.exe', 'Visual C++ v14 (x64)')}, de Microsoft. El launcher comprueba si lo tienes y lo instala si falta. {a(GUIA + '#visual-c', 'Más formas de ponerlo')}.",
                f"Vita3K needs {a('https://aka.ms/vc14/vc_redist.x64.exe', 'Visual C++ v14 (x64)')}, from Microsoft. The launcher checks whether you have it and installs it if it is missing. {a(GUIA + '#visual-c', 'Other ways to get it')}{sp}.")),
             (t("PS Vita o instalación a mano", "PS Vita, or installing by hand"),
              t(f"En PS Vita se instala {a(GUIA + '#a-mano', 'a mano')}. En Vita3K también puedes hacerlo así, si lo prefieres. Estoy desarrollando una app para poner el parche desde la propia PS Vita: la he probado en Vita3K con el juego 1 y falta probarla en una consola real.",
                f"On PS Vita you install it {a(RAMA + 'README.en.md#-installation', 'by hand')}. You can do the same in Vita3K if you prefer. I'm developing an app to apply the patch on the PS Vita itself: I have tried it in Vita3K with game 1, and it has yet to be tested on a real console.")),
             (t("Pantalla negra, no guarda o vengo del parche inglés", "Black screen, saving problems or coming from the English patch"),
              t(f"{a(GUIA + '#pantalla-negra', 'Mira la ayuda')} y los {a(RAMA + 'PROBLEMAS_CONOCIDOS.md', 'problemas conocidos')}. Si no está ahí, {a(REPO + '/issues', 'avísame del fallo')}.",
                f"In the save screen, ✕ accepts and ○ cancels. For anything else, see the {a(GUIA + '#pantalla-negra', 'help page')} and the {a(RAMA + 'PROBLEMAS_CONOCIDOS.md', 'known issues')}, both in Spanish, or {a(REPO + '/issues', 'open an issue')}. English is fine."))]
    ayudas = "\n".join(f'<details class="plegable"><summary><b>{x}</b></summary><p>{y}</p></details>' for x, y in ayuda)
    botones = " ".join(a(u, n, ' class="claro"') for n, u in [("Windows", archivos["windows-amd64"]["url"]), ("macOS", archivos["darwin"]["url"]), ("Linux", archivos["linux-amd64"]["url"]), ("Linux ARM64", archivos["linux-arm64"]["url"]), ("Android (web)", raiz + "launcher/")])
    creditos = a(RAMA + ("CREDITS.md" if es else "CREDITS.md"), t("créditos", "credits"))

    return f'''<!DOCTYPE html>
<!-- Página generada con web/generar.py: los textos se cambian allí. -->
<html lang="{idioma}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{TIT}</title>
<meta name="description" content="{DES}">
<link rel="canonical" href="{aqui}">
<link rel="alternate" hreflang="es" href="{WEB}">
<link rel="alternate" hreflang="en" href="{WEB}en/">
<link rel="alternate" hreflang="x-default" href="{WEB}">
<meta property="og:type" content="website">
<meta property="og:locale" content="{t("es_ES", "en_US")}">
<meta property="og:locale:alternate" content="{t("en_US", "es_ES")}">
<meta property="og:site_name" content="{t("Diabolik Lovers en castellano", "Diabolik Lovers in Spanish")}">
<meta property="og:title" content="{TIT}">
<meta property="og:description" content="{DES2}">
<meta property="og:url" content="{aqui}">
<meta property="og:image" content="{WEB}capturas/compartir.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="{ALT_COMPARTIR}">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="{TIT}">
<meta name="twitter:description" content="{DES2}">
<meta name="twitter:image" content="{WEB}capturas/compartir.jpg">
<meta name="twitter:image:alt" content="{ALT_COMPARTIR}">
<script type="application/ld+json">{json.dumps(ld, ensure_ascii=False)}</script>
<meta name="color-scheme" content="dark light">
<meta name="theme-color" content="#140c0e">
<script>/* Antes de pintar: el modo elegido a mano, si lo hay. */
{{const h=document.documentElement;h.classList.add("js");try{{const m=localStorage.getItem("dl-modo");if(m==="claro"||m==="oscuro")h.dataset.modo=m}}catch{{}}}}</script>
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='6' fill='%23140c0e'/%3E%3Cpath d='M16 4c5 8 8 11 8 16a8 8 0 0 1-16 0c0-5 3-8 8-16z' fill='%23c22b3d'/%3E%3C/svg%3E">
<link rel="stylesheet" href="{raiz}web.css?v={huella("web.css")}">
</head>
<body>
<svg width="0" height="0" class="oculto" aria-hidden="true">
<symbol id="mancha" viewBox="0 0 200 200"><path d="M96 22c10-14 26-10 27 5 1 12 14 9 24 2 15-10 28 4 20 19-6 12 3 17 15 18 17 2 19 20 4 26-13 5-10 15 0 23 13 11 5 27-11 23-13-3-17 6-15 19 3 17-13 24-23 11-8-10-15-6-19 7-5 17-22 17-25 0-2-13-11-15-21-7-14 11-28-1-21-16 6-12 0-18-13-18-17 0-21-17-6-25 12-6 11-14 1-23-12-12-2-26 13-21 13 4 18-2 16-16-2-17 16-23 25-10 4 6 6 3 9-17z"/><circle cx="24" cy="60" r="8"/><circle cx="10" cy="92" r="4"/><circle cx="38" cy="170" r="9"/><circle cx="126" cy="190" r="6"/><circle cx="60" cy="16" r="5"/></symbol>
<g id="esquina"><path d="M16 0H8C0 0-5.700 4.500-5.700 12h2C-3.700 7 0 4 8 4h8v-.5h2v-3h-2z"/><path d="M-4.700 12c0 5.850 3.900 9.100 7.800 8.450 3.900-.65 5.200-5.200 2.600-7.150-1.950-1.300-4.550 0-3.900 1.950M-4.700 12c0 6.500 1.950 14.300.65 24.700" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></g>
<symbol id="estrella" viewBox="0 0 20 20"><path d="M10 0c1 7 3 9 10 10-7 1-9 3-10 10-1-7-3-9-10-10 7-1 9-3 10-10z"/></symbol>
<symbol id="gotita" viewBox="0 0 32 32"><path d="M16 4c5 8 8 11 8 16a8 8 0 0 1-16 0c0-5 3-8 8-16z"/></symbol>
<symbol id="petalo" viewBox="0 0 24 24"><path d="M12 1c7 5 10 10 8 16-2 5-7 7-10 5C4 19 2 9 12 1z"/></symbol>
<symbol id="murcielago" viewBox="0 0 100 50"><path d="M50 14l-4-8-1 7C38 12 30 8 22 2 20 12 10 18 0 18c8 6 10 14 10 22 6-8 14-10 20-6 6-4 14 0 20 12 6-12 14-16 20-12 6-4 14-2 20 6 0-8 2-16 10-22-10 0-20-6-22-16-8 6-16 10-23 11l-1-7z"/></symbol>
<symbol id="luna" viewBox="0 0 24 24"><path d="M20 14.500A8.500 8.500 0 0 1 9.500 4a8.500 8.500 0 1 0 10.500 10.500z"/></symbol>
<symbol id="sol" viewBox="0 0 24 24"><circle cx="12" cy="12" r="5"/><path d="M12 1v4M12 19v4M1 12h4M19 12h4M4.200 4.200L7 7M17 17l2.800 2.800M4.200 19.800L7 17M17 7l2.800-2.800" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></symbol>
</svg>
<a class="salta" href="#contenido">{t("Ir al contenido", "Skip to content")}</a>
<header class="barra"><div class="ancho">
<a class="marca" href="#inicio">{dibujo("gotita", "g")}Diabolik Lovers</a>
<nav aria-label="{t("Apartados", "Sections")}">{nav}</nav>
<div class="mandos"><div class="idiomas" role="group" aria-label="{t("Idioma", "Language")}">{idiomas}</div>
<button type="button" id="modo" data-claro="{t("Cambiar al modo claro", "Switch to light mode")}" data-oscuro="{t("Cambiar al modo oscuro", "Switch to dark mode")}">{dibujo("sol", "sol")}{dibujo("luna", "luna")}</button></div>
</div></header>
{aviso}
<main id="contenido">
<section class="portada" id="inicio">
<div class="volando" aria-hidden="true">{petalos}</div>
{dibujo("mancha", "gota g1")}{dibujo("mancha", "gota g2")}
<div class="ancho">
<div class="texto">
<h1 class="inicial">{t("<b>Diabolik Lovers</b> en castellano", "<b>Diabolik Lovers</b> in Spanish")}</h1>
{"" if es else '<p class="ojo"><b>The patches translate the games into Spanish, not into English.</b> This page is for anyone who wants to follow the project.</p>'}
<p class="lema">{t("Ya puedes probar en Vita3K las traducciones de <b>Haunted Dark Bridal</b>, <b>More, Blood</b> y <b>Vandead Carnival</b>, hechas directamente del japonés con ayuda de IA.", "You can already try <b>Haunted Dark Bridal</b>, <b>More, Blood</b> and <b>Vandead Carnival</b> in Vita3K, translated directly from Japanese into Spanish with the help of AI.")}</p>
{rojo(archivos["windows-amd64"]["url"], t("Descargar para Windows", "Download for Windows"))}
<p class="otros">{t("También para", "Also for")} {otros}</p>
<p class="nota">{t("Son versiones de prueba para PS Vita, y aún no las he probado en una consola real. Hace falta tu propia copia del juego japonés.", "These are test versions for PS Vita, and I haven't tried them on a real console yet. You need your own copy of the Japanese game.")} {t(a(GUIA, "Guía paso a paso"), a(RAMA + "README.en.md#-installation", "Step-by-step guide"))}.</p>
</div>
<figure class="cuadro">{marco}<img src="{raiz}capturas/dialogo-ayato.jpg" width="960" height="540" fetchpriority="high" alt="{html.escape(FOTOS[1][0][2])}"></figure>
</div>
</section>
<div class="chorreo" aria-hidden="true"><svg class="cae"><use href="#gotita"/></svg></div>
<div class="cuerpo">
{dibujo("mancha", "fondo f1")}{dibujo("mancha", "fondo f2")}{dibujo("mancha", "fondo f3")}{dibujo("mancha", "fondo f4")}
<section id="juegos" class="ancho">
{titulo(t("Los juegos", "The games"))}
<ul class="juegos">
{fichas}
</ul>
</section>
<section id="orden" class="ancho">
{titulo(t("En qué orden jugarlos", "What order to play them in"))}
<p class="centro">{t("Por número, que es también el orden en que salieron. Si solo quieres la historia principal, son el 1, el 2, el 4 y el 6. Un fandisk es un juego extra, pensado para quien ya conoce a los personajes.", "By number, which is also their release order. For the main story only, play 1, 2, 4 and 6. A fandisc is an extra game for people who already know the characters.")}</p>
<ol class="orden">{orden}</ol>
</section>
<section id="progreso" class="ancho">
{titulo(t("Progreso", "Progress"))}
<p class="centro">{t("Cuánto texto está ya en castellano. Cada mensaje es un bloque de texto que aparece en pantalla. Las elecciones y la interfaz se cuentan aparte. Selecciona un juego para ver el progreso por personaje.", "How much of the text is already in Spanish. Each message is a block of text shown on screen. Choices and interface are counted separately. Select a game to see its progress by character.")}</p>
{progresos}
</section>
<section id="capturas" class="ancho">
{titulo(t("Capturas", "Screenshots"))}
<p class="centro">{t("Todas con el parche puesto, en Vita3K. Selecciona una para verla en grande.", "All taken in Vita3K with the patch applied. Select one to enlarge it.")}</p>{galeria}
</section>
<section id="instalar" class="ancho">
{titulo(t("Instalarlo en Vita3K", "Installing it in Vita3K"))}
<div class="instalar"><div>
<ol class="pasos">
{instalar}
</ol>
<p class="botones">{botones}</p>
<p class="nota">{t("Juego 1: probado en Vita3K para Windows y en un Android virtual (no en un móvil real). Juegos 2 y 3: solo en Vita3K para Windows y por muestras. En PS Vita y en iPhone todavía no está probado.", "Game 1: tested in Vita3K for Windows and on a virtual Android device (not a real phone). Games 2 and 3: only in Vita3K for Windows, and only parts of them. Not tested yet on PS Vita or iPhone.")}</p>
</div>
<figure><a class="foto" href="{raiz}capturas/launcher.png?v=2"><img loading="lazy" src="{raiz}capturas/launcher.png?v=2" width="640" height="666" alt="{t("Ventana del launcher con los siete juegos. En los tres primeros se ve el selector de versión y el botón Instalar", "The launcher window, in Spanish, with the seven games. The first three show the version selector and the install button")}"><span>{t("El launcher", "The launcher")}</span></a>
<figcaption>{t("Ejemplo del selector de versiones. La opción estable y el archivo propio son simulados: de momento, todas las traducciones son versiones de prueba. La versión web ya tiene este selector; el launcher de ordenador lo tendrá en la próxima versión.", "Example of the version selector. The stable option and the custom file are simulated: for now, all the translations are test versions. The web version already has this selector; the desktop launcher will get it in its next version.")}</figcaption></figure>
</div>
<h3 class="inicial">{t("Ayuda", "Help")}</h3>
{ayudas}
</section>
<section id="hoja-de-ruta" class="ancho">
{titulo(t("Qué falta", "Roadmap"))}
<ol class="fases">
{ruta}
</ol>
<p class="centro">{t("No hay fechas: lo hago en mi tiempo libre y el resto de los juegos llegará si sale bien.", "There are no dates: I work on this in my free time, and the other games will follow if it goes well.")}</p>
</section>
<section id="proyecto" class="ancho">
{titulo(t("El proyecto", "The project"))}
<div class="carta">{marco}
<p>{t("Soy liln0e, fan de Diabolik Lovers. Creé este proyecto y lo llevo yo sola. Uso Claude, una herramienta de IA, para traducir directamente del japonés al castellano, crear la interfaz y desarrollar el código. Yo fijo los criterios, resuelvo las dudas, reviso los resultados y decido qué se publica.", "I'm liln0e, a Diabolik Lovers fan. I started this project and run it on my own. I use Claude, an AI tool, to translate directly from Japanese into European Spanish, create the interface graphics and write the code. I set the guidelines, resolve ambiguities, review the results and decide what to release.")}</p>
<p>{t(f"Las fuentes que consulto están en los {creditos}. La traducción, los parches y las guías tienen licencia {a(RAMA + 'LICENSE', 'CC BY-NC-SA 4.0')}; el código del launcher, {a(RAMA + 'launcher/LICENSE', 'MIT')}.", f"The sources I consult are listed in the {creditos} (in Spanish). The translation, the patches and the guides are under {a(RAMA + 'LICENSE', 'CC BY-NC-SA 4.0')}; the launcher code, under {a(RAMA + 'launcher/LICENSE', 'MIT')}.")}</p>
<p class="gracias">{t("Gracias a mi amigo: sin su apoyo no habría podido hacer este proyecto.", "Thank you to my friend: I couldn't have done this project without their support.")}</p>
</div>
</section>
</div>
</main>
<footer><div class="ancho">
<p class="enlaces">{a(REPO, t("Repositorio en GitHub", "GitHub repository"))} {a(REPO + "/issues", t("Avisar de un fallo", "Report a problem"))} {a(RAMA + "PROBLEMAS_CONOCIDOS.md", t("Problemas conocidos", "Known issues (in Spanish)"))} {a(RAMA + "CREDITS.md", t("Créditos", "Credits (in Spanish)"))}</p>
<p>{t(f"Proyecto personal de {a('https://github.com/liln0e', 'liln0e')}, gratuito, no oficial y sin ánimo de lucro. No tengo relación con Rejet ni con Idea Factory. No incluye archivos del juego. El juego y las imágenes que se ven de él son de sus titulares.", f"A personal, free, unofficial, non-profit project by {a('https://github.com/liln0e', 'liln0e')}. I'm not affiliated with Rejet or Idea Factory. It contains no game files. The game and the images shown from it belong to their respective rights holders.")}</p>
</div></footer>
<dialog id="visor" aria-label="{t("Captura ampliada", "Enlarged screenshot")}">
<img alt=""><p id="pie" aria-live="polite"></p>
<div><button type="button" class="claro" data-ir="-1">{t("Anterior", "Previous")}</button><button type="button" class="claro" data-ir="1">{t("Siguiente", "Next")}</button><button type="button" class="claro" data-ir="0">{t("Cerrar", "Close")}</button></div>
</dialog>
<script src="{raiz}web.js?v={huella("web.js")}"></script>
</body>
</html>
'''

def mapa():
    otras = "".join(f'<xhtml:link rel="alternate" hreflang="{h}" href="{WEB}{u}"/>' for h, u in [("es", ""), ("en", "en/"), ("x-default", "")])
    return ('<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n'
            + "".join(f"  <url><loc>{WEB}{u}</loc><lastmod>{FECHA}</lastmod>{otras}</url>\n" for u in ("", "en/")) + "</urlset>\n")

salida = {"index.html": pagina("es"), "en/index.html": pagina("en"), "sitemap.xml": mapa()}
if "--comprobar" in sys.argv:
    viejas = [f for f, x in salida.items() if not (D / f).is_file() or (D / f).read_text("utf-8") != x]
    sys.exit("Sin actualizar: " + ", ".join(viejas) + ". Ejecuta python web/generar.py" if viejas else None)
for f, x in salida.items(): (D / f).parent.mkdir(exist_ok=True); (D / f).write_text(x, "utf-8", newline="\n")
print("Escritos:", ", ".join(salida))
