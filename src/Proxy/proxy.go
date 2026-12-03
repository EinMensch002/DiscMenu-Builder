package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Version und erlaubte Hosts gelten genauso wie im Cloudflare-Worker (tools/cors-proxy/worker.js). proxy_test.go prüft,
// dass beide gleich sind: Wer den Worker ändert, ändert hier mit. Die Web-App prüft den lokalen Proxy wie den Worker (/?info=1).
const Version = 3

var allowedHosts = []string{
	`^([a-z0-9-]+\.)*steamgriddb\.com$`,
	`^(store|api)\.steampowered\.com$`,
	`^steamcommunity\.com$`,
	`^([a-z0-9-]+\.)*steamstatic\.com$`,
	`^catalog\.gog\.com$`,
	`^api\.gog\.com$`,
	`^store-content(-ipv4)?\.ak\.epicgames\.com$`,
}

var hostRes = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(allowedHosts))
	for i, s := range allowedHosts {
		out[i] = regexp.MustCompile(s)
	}
	return out
}()

func hostAllowed(host string) bool {
	host = strings.ToLower(host)
	for _, re := range hostRes {
		if re.MatchString(host) {
			return true
		}
	}
	return false
}

// Proxy leitet GET-Anfragen an erlaubte Hosts weiter und ergänzt die CORS-Header, wie der Worker.
type Proxy struct {
	Origins []string          // leer: jede Seite darf; sonst nur diese Herkunft(e) (wie ALLOWED_ORIGIN beim Worker)
	Client  *http.Client      // nil: Standard
	Log     func(line string) // eine Zeile je Anfrage für das Fenster; nil: kein Log
	Now     func() time.Time  // für Tests
}

var errRedirect = errors.New("Weiterleitung auf einen nicht erlaubten Host")

func (p *Proxy) client() *http.Client {
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 60 * time.Second}
	}
	cc := *c
	// Nach Weiterleitungen darf das Ziel nicht aus der Liste der erlaubten Hosts herausführen.
	cc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("zu viele Weiterleitungen")
		}
		if req.URL.Scheme != "https" || !hostAllowed(req.URL.Hostname()) {
			return errRedirect
		}
		return nil
	}
	return &cc
}

func (p *Proxy) logf(format string, a ...any) {
	if p.Log == nil {
		return
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	p.Log(now().Format("15:04:05") + "  " + fmt.Sprintf(format, a...))
}

// Pfad für das Log kürzen: ohne Abfrageteil (?…), lange Pfade abgeschnitten. Suchbegriffe im Pfad (z. B. bei SteamGridDB) bleiben sichtbar,
// das Log erscheint nur im Fenster auf diesem Gerät. Der API-Schlüssel steht nie im Log (er kommt als Kopfzeile).
func shortPath(u *url.URL) string {
	s := u.EscapedPath()
	if len(s) > 60 {
		s = s[:57] + "..."
	}
	return s
}

// Kopfzeilen, die nur für eine Verbindung gelten oder die der Proxy selbst setzt.
var dropHeaders = map[string]bool{
	"Connection": true, "Keep-Alive": true, "Proxy-Authenticate": true, "Proxy-Authorization": true,
	"Te": true, "Trailer": true, "Transfer-Encoding": true, "Upgrade": true,
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	allowOrigin := "*"
	if len(p.Origins) > 0 {
		ok := false
		for _, o := range p.Origins {
			if o == origin {
				ok = true
			}
		}
		if !ok {
			p.logf("GESPERRT  Herkunft %q ist nicht erlaubt", origin)
			http.Error(w, "Diese Herkunft ist nicht erlaubt.", http.StatusForbidden)
			return
		}
		allowOrigin = origin
	}
	cors := map[string]string{
		"Access-Control-Allow-Origin":  allowOrigin,
		"Access-Control-Allow-Headers": "Authorization, Content-Type",
		"Access-Control-Allow-Methods": "GET, OPTIONS",
		"Access-Control-Max-Age":       "86400",
		"Vary":                         "Origin",
		// Chrome fragt bei Anfragen einer Webseite an localhost vorher nach (Private Network Access): erlauben
		"Access-Control-Allow-Private-Network": "true",
	}
	reply := func(status int, body string) {
		for k, v := range cors {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}

	if r.Method == http.MethodOptions {
		for k, v := range cors {
			w.Header().Set(k, v)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		reply(http.StatusMethodNotAllowed, "Nur GET ist erlaubt.")
		return
	}

	q := r.URL.Query()
	if q.Has("info") && !q.Has("url") {
		for k, v := range cors {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"name": "discmenu-proxy", "version": Version, "hosts": allowedHosts, "local": true})
		p.logf("INFO      Version %d abgefragt (Verbindung testen)", Version)
		return
	}

	target, err := url.Parse(q.Get("url"))
	if err != nil || q.Get("url") == "" || target.Host == "" {
		reply(http.StatusBadRequest, `Parameter "url" fehlt oder ist ungültig.`)
		return
	}
	if target.Scheme != "https" || !hostAllowed(target.Hostname()) {
		p.logf("GESPERRT  %s (Host nicht erlaubt)", target.Hostname())
		reply(http.StatusForbidden, "Dieser Host ist nicht erlaubt.")
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		reply(http.StatusBadRequest, `Parameter "url" fehlt oder ist ungültig.`)
		return
	}
	req.Header.Set("User-Agent", "DiscMenu-Konfigurator")
	if auth := r.Header.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := p.client().Do(req)
	if err != nil {
		if errors.Is(err, errRedirect) {
			p.logf("GESPERRT  %s (Weiterleitung auf einen nicht erlaubten Host)", target.Hostname())
			reply(http.StatusForbidden, "Weiterleitung auf einen nicht erlaubten Host.")
			return
		}
		p.logf("FEHLER    %s  %s", target.Hostname(), err)
		reply(http.StatusBadGateway, "Das Ziel ist nicht erreichbar: "+err.Error())
		return
	}
	defer resp.Body.Close()

	for k, vs := range resp.Header {
		if dropHeaders[k] || strings.HasPrefix(k, "Access-Control-") {
			continue
		}
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	if resp.Uncompressed { // Go hat entpackt: Länge und Kodierung stimmen nicht mehr
		w.Header().Del("Content-Length")
		w.Header().Del("Content-Encoding")
	}
	for k, v := range cors {
		w.Header().Set(k, v)
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
	mark := "OK  "
	if resp.StatusCode >= 400 {
		mark = "    "
	}
	p.logf("%s %d  %s  %s", mark, resp.StatusCode, target.Hostname(), shortPath(target))
}
