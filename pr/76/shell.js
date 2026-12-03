/* Gemeinsame Seite: Leiste und Umschalten zwischen Menü (#viewMenu) und Hülle (#viewCover), ohne die Seite zu wechseln.
   Die Ansicht steht in der Adresse (#menue oder #huelle), damit Lesezeichen und Neuladen dort weitermachen.
   Sichtbarkeit regelt nur das Attribut data-view am <body> (Regeln in style.css): Elemente mit data-view="menu" bzw. "cover"
   erscheinen nur in ihrer Ansicht. */
(function () {
  'use strict';
  const HASH = { menu: '#menue', cover: '#huelle' };
  const fromHash = () => (/^#(huelle|cover)$/i.test(location.hash) ? 'cover' : /^#(menue|menu)$/i.test(location.hash) ? 'menu' : null);
  const STORE = 'discmenu-view';
  const tabs = [...document.querySelectorAll('.views [data-go]')];

  /* Höhe der Leiste als CSS-Variable --top-h: Darunter kleben Sprungleiste und Vorschau der Hülle. Auf schmalen Bildschirmen (Tablet) bricht die
     Leiste in mehrere Zeilen um und wird höher, ein fester Wert ließe sie dann die erste Zeile der Sprungleiste verdecken (#60). */
  const topBar = document.querySelector('header.top');
  if (topBar) {
    const setTopH = () => document.documentElement.style.setProperty('--top-h', Math.round(topBar.getBoundingClientRect().height) + 'px');
    setTopH();
    if (window.ResizeObserver) new ResizeObserver(setTopH).observe(topBar); else window.addEventListener('resize', setTopH);
  }

  function show(view) {
    if (view !== 'menu' && view !== 'cover') view = 'menu';
    const changed = document.body.dataset.view !== view;
    document.body.dataset.view = view;
    for (const b of tabs) b.setAttribute('aria-selected', String(b.dataset.go === view));
    if (location.hash !== HASH[view]) history.replaceState(null, '', HASH[view]);
    try { localStorage.setItem(STORE, view); } catch (e) { /* egal */ }
    document.querySelectorAll('details.menu[open]').forEach((d) => { d.open = false; });
    // Die Vorschau der Hülle misst ihre Breite: war sie versteckt, nach dem Einblenden neu einpassen
    if (changed && view === 'cover') requestAnimationFrame(() => window.dispatchEvent(new Event('resize')));
  }
  for (const b of tabs) b.addEventListener('click', () => show(b.dataset.go));
  window.addEventListener('hashchange', () => { const v = fromHash(); if (v) show(v); });

  // Knöpfe der Leiste, deren Dialog im Bereich "Menü" liegt: erst dorthin wechseln
  document.querySelectorAll('[data-switch]').forEach((b) => b.addEventListener('click', () => show(b.dataset.switch), true));

  let start = fromHash();
  if (!start) { try { start = localStorage.getItem(STORE); } catch (e) { start = null; } }
  show(start || 'menu');
  window.DiscMenuShell = { show, view: () => document.body.dataset.view };
})();
