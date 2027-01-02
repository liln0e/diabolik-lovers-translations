// Modo claro u oscuro, idioma, desplegables y capturas. Sin JavaScript, la página se lee igual.
"use strict";
{
  const raiz = document.documentElement, guarda = {
    lee(k) { try { return localStorage.getItem(k); } catch { return null; } },
    pon(k, v) { try { localStorage.setItem(k, v); } catch {} }
  };

  // Modo: manda la elección manual; si no la hay, el dispositivo, y si no se sabe, el oscuro (ver web.css).
  const claro = matchMedia("(prefers-color-scheme: light)"), boton = document.getElementById("modo");
  const actual = () => raiz.dataset.modo || (claro.matches ? "claro" : "oscuro");
  const nombra = () => { boton.title = actual() === "claro" ? boton.dataset.oscuro : boton.dataset.claro; boton.setAttribute("aria-label", boton.title); };
  boton.addEventListener("click", () => { raiz.dataset.modo = actual() === "claro" ? "oscuro" : "claro"; guarda.pon("dl-modo", raiz.dataset.modo); nombra(); });
  claro.addEventListener("change", nombra);
  addEventListener("storage", e => { if (e.key === "dl-modo" && e.newValue) { raiz.dataset.modo = e.newValue; nombra(); } });
  nombra();

  // Idioma: al cambiar, se abre en el mismo apartado.
  const apartados = [...document.querySelectorAll("main section[id]")];
  for (const a of document.querySelectorAll("a[data-idioma]")) a.addEventListener("click", () => {
    const s = apartados.filter(x => x.getBoundingClientRect().top < innerHeight / 2).pop();
    const d = s && s.id === "progreso" && s.querySelector("details[open]");
    a.hash = !s || s.id === "inicio" ? "" : (d || s).id;
  });
  const aviso = document.getElementById("aviso"), navegador = (navigator.language || "").slice(0, 2).toLowerCase();
  if (navegador && !guarda.lee("dl-aviso") && (raiz.lang === "es" ? !["es", "ca", "gl", "eu"].includes(navegador) : navegador === "es")) aviso.hidden = false;
  const cierra = () => guarda.pon("dl-aviso", "no");
  aviso.querySelector("button").addEventListener("click", () => { cierra(); aviso.hidden = true; });
  aviso.querySelector("a").addEventListener("click", cierra);

  // Progreso: un solo juego abierto a la vez y siempre a la vista.
  const juegos = [...document.querySelectorAll("#progreso details")];
  for (const d of juegos) d.addEventListener("toggle", () => {
    if (!d.open) return;
    for (const x of juegos) if (x !== d) x.open = false; // para navegadores sin <details name>
    requestAnimationFrame(() => {
      const r = d.firstElementChild.getBoundingClientRect();
      if (r.top < 60 || r.bottom > innerHeight) d.scrollIntoView({block: "start"});
    });
  });
  const abre = () => { const d = juegos.find(x => "#" + x.id === location.hash); if (d) d.open = true; };
  addEventListener("hashchange", abre); abre();

  // Capturas: se amplían en la misma página; flechas para pasar y Escape para cerrar.
  const visor = document.getElementById("visor"), img = visor.querySelector("img"), pie = document.getElementById("pie"), fotos = [...document.querySelectorAll("a.foto")];
  let n = 0;
  const muestra = i => {
    n = (i + fotos.length) % fotos.length;
    const f = fotos[n].querySelector("img"); img.src = fotos[n].href; img.alt = f.alt;
    pie.textContent = `${fotos[n].textContent.trim()} (${n + 1}/${fotos.length})`;
  };
  if (visor.showModal) for (const [i, f] of fotos.entries()) f.addEventListener("click", e => {
    if (e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault(); muestra(i); visor.showModal();
  });
  visor.addEventListener("click", e => {
    const b = e.target.closest("button");
    if (e.target === visor || b?.dataset.ir === "0") visor.close(); else if (b) muestra(n + +b.dataset.ir);
  });
  visor.addEventListener("keydown", e => { const p = {ArrowLeft: -1, ArrowRight: 1}[e.key]; if (p) { e.preventDefault(); muestra(n + p); } });
  visor.addEventListener("close", () => fotos[n].focus());
}
