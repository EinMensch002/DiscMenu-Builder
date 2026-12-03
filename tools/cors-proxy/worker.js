// Kleiner CORS-Proxy für den DiscMenu-Konfigurator (Cloudflare Worker).
// Leitet nur GET-Anfragen an erlaubte Hosts weiter und ergänzt die CORS-Header.
// Optional: Die Variable ALLOWED_ORIGIN (z. B. https://einmensch002.github.io) beschränkt
// den Proxy auf bestimmte Seiten. Mehrere Adressen werden mit Komma getrennt.
// Anleitung: docs/steamgriddb.md
//
// VERSION: Die Web-App (Menü und Hülle) fragt mit /?info=1 nach der Version und der Liste der erlaubten Hosts und zeigt unter
// "Verbindung testen", ob dieser Worker aktuell ist. Wer diese Datei ändert, erhöht VERSION hier und WORKER_VERSION in app/online.js
// (ein Test prüft, dass beide gleich sind und der Worker alle Hosts erlaubt).
const VERSION = 3;

const ALLOWED_HOSTS = [
  /^([a-z0-9-]+\.)*steamgriddb\.com$/,
  // Steam: Shop (Suche, Spieldaten), api (Bildadressen neuerer Spiele, #72), Community (Workshop, für später) und die Bild-Server
  /^(store|api)\.steampowered\.com$/,
  /^steamcommunity\.com$/,
  /^([a-z0-9-]+\.)*steamstatic\.com$/,
  /^catalog\.gog\.com$/,
  /^api\.gog\.com$/,
  /^store-content(-ipv4)?\.ak\.epicgames\.com$/,
];

const isAllowed = (host) => ALLOWED_HOSTS.some((re) => re.test(host));

export default {
  async fetch(request, env = {}) {
    const origins = String(env.ALLOWED_ORIGIN || '').split(',').map((s) => s.trim()).filter(Boolean);
    const origin = request.headers.get('Origin') || '';
    let allowOrigin = '*';
    if (origins.length) {
      if (!origins.includes(origin)) return new Response('Diese Herkunft ist nicht erlaubt.', { status: 403 });
      allowOrigin = origin;
    }
    const CORS = {
      'Access-Control-Allow-Origin': allowOrigin,
      'Access-Control-Allow-Headers': 'Authorization, Content-Type',
      'Access-Control-Allow-Methods': 'GET, OPTIONS',
      'Access-Control-Max-Age': '86400',
      'Vary': 'Origin',
    };
    const reply = (body, status) => new Response(body, { status, headers: CORS });

    if (request.method === 'OPTIONS') return new Response(null, { status: 204, headers: CORS });
    if (request.method !== 'GET') return reply('Nur GET ist erlaubt.', 405);

    const params = new URL(request.url).searchParams;
    if (params.has('info') && !params.has('url')) {
      return new Response(JSON.stringify({ name: 'discmenu-proxy', version: VERSION, hosts: ALLOWED_HOSTS.map((re) => re.source) }), { status: 200, headers: { ...CORS, 'Content-Type': 'application/json' } });
    }

    let target;
    try {
      target = new URL(new URL(request.url).searchParams.get('url'));
    } catch (e) {
      return reply('Parameter "url" fehlt oder ist ungültig.', 400);
    }
    if (target.protocol !== 'https:' || !isAllowed(target.hostname)) {
      return reply('Dieser Host ist nicht erlaubt.', 403);
    }

    const headers = new Headers({ 'User-Agent': 'DiscMenu-Konfigurator' });
    const auth = request.headers.get('Authorization');
    if (auth) headers.set('Authorization', auth);

    const upstream = await fetch(target, { headers });
    // Nach Weiterleitungen darf das Ziel nicht aus der Liste der erlaubten Hosts herausführen.
    if (upstream.url && !isAllowed(new URL(upstream.url).hostname)) {
      return reply('Weiterleitung auf einen nicht erlaubten Host.', 403);
    }

    const out = new Headers(upstream.headers);
    for (const [k, v] of Object.entries(CORS)) out.set(k, v);
    return new Response(upstream.body, { status: upstream.status, headers: out });
  },
};
