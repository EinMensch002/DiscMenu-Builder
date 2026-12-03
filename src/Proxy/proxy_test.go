package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Der lokale Proxy und der Cloudflare-Worker müssen dieselbe Version und dieselben Hosts haben.
func TestGleichWieWorker(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "tools", "cors-proxy", "worker.js"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	m := regexp.MustCompile(`const VERSION = (\d+);`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("VERSION im Worker nicht gefunden")
	}
	if v, _ := strconv.Atoi(m[1]); v != Version {
		t.Fatalf("Worker hat Version %d, der lokale Proxy %d: beide gleich halten", v, Version)
	}
	block := src[strings.Index(src, "const ALLOWED_HOSTS = ["):strings.Index(src, "];")]
	var hosts []string
	for _, mm := range regexp.MustCompile(`(?m)^\s*/(\^.*\$)/,`).FindAllStringSubmatch(block, -1) {
		hosts = append(hosts, mm[1])
	}
	if strings.Join(hosts, "\n") != strings.Join(allowedHosts, "\n") {
		t.Fatalf("Erlaubte Hosts weichen vom Worker ab:\nWorker: %v\nlokal:  %v", hosts, allowedHosts)
	}
}

func TestHosts(t *testing.T) {
	for _, h := range []string{"www.steamgriddb.com", "cdn2.steamgriddb.com", "store.steampowered.com", "api.steampowered.com", "steamcommunity.com",
		"cdn.akamai.steamstatic.com", "shared.akamai.steamstatic.com", "catalog.gog.com", "api.gog.com", "store-content.ak.epicgames.com", "STORE.steampowered.com"} {
		if !hostAllowed(h) {
			t.Errorf("%s sollte erlaubt sein", h)
		}
	}
	for _, h := range []string{"evil.example", "steamgriddb.com.evil.example", "steampowered.com.evil.example", "evilsteamstatic.com", "gog.com"} {
		if hostAllowed(h) {
			t.Errorf("%s darf nicht erlaubt sein", h)
		}
	}
}

// fakeTransport antwortet statt des echten Dienstes.
type fakeTransport func(*http.Request) *http.Response

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func resp(status int, body string, h map[string]string) *http.Response {
	r := &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
	for k, v := range h {
		r.Header.Set(k, v)
	}
	return r
}

func call(p *Proxy, method, target string, h map[string]string) *httptest.ResponseRecorder {
	u := "http://localhost:8787/?url=" + url.QueryEscape(target)
	if target == "" {
		u = "http://localhost:8787/"
	}
	r := httptest.NewRequest(method, u, nil)
	for k, v := range h {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	return w
}

func TestGrundregeln(t *testing.T) {
	var log []string
	p := &Proxy{Log: func(l string) { log = append(log, l) }, Now: func() time.Time { return time.Date(2026, 1, 1, 16, 58, 12, 0, time.UTC) }}
	// Vorabfrage des Browsers: 204 mit CORS und Erlaubnis für Anfragen an localhost (Chrome)
	w := call(p, http.MethodOptions, "https://store.steampowered.com/", map[string]string{"Access-Control-Request-Private-Network": "true"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatalf("OPTIONS: %d %v", w.Code, w.Header())
	}
	if w := call(p, http.MethodPost, "https://store.steampowered.com/", nil); w.Code != 405 {
		t.Errorf("POST: %d", w.Code)
	}
	for _, u := range []string{"https://evil.example/", "http://store.steampowered.com/", "https://steamgriddb.com.evil.example/"} {
		if w := call(p, http.MethodGet, u, nil); w.Code != 403 || !strings.Contains(w.Body.String(), "Host ist nicht erlaubt") {
			t.Errorf("%s: %d %s", u, w.Code, w.Body.String())
		}
	}
	if w := call(p, http.MethodGet, "", nil); w.Code != 400 {
		t.Errorf("ohne url: %d", w.Code)
	}
	if len(log) == 0 || !strings.HasPrefix(log[0], "16:58:12  GESPERRT  evil.example") {
		t.Errorf("Log: %v", log)
	}
}

func TestInfo(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://localhost:8787/?info=1&t=1", nil)
	w := httptest.NewRecorder()
	(&Proxy{}).ServeHTTP(w, r)
	var info struct {
		Name    string   `json:"name"`
		Version int      `json:"version"`
		Hosts   []string `json:"hosts"`
		Local   bool     `json:"local"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
		t.Fatal(err, w.Body.String())
	}
	if info.Name != "discmenu-proxy" || info.Version != Version || len(info.Hosts) != len(allowedHosts) || !info.Local || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("%+v", info)
	}
	// Die Web-App prüft die Hosts mit JavaScript-RegExp: hier dieselben Ausdrücke, also auch in Go gültig
	for _, h := range info.Hosts {
		regexp.MustCompile(h)
	}
}

func TestWeiterleiten(t *testing.T) {
	var seen *http.Request
	p := &Proxy{Client: &http.Client{Transport: fakeTransport(func(r *http.Request) *http.Response {
		seen = r
		if r.URL.Path == "/weiter" {
			return resp(302, "", map[string]string{"Location": "https://evil.example/"})
		}
		return resp(200, `{"ok":true}`, map[string]string{"Content-Type": "application/json", "Access-Control-Allow-Origin": "https://falsch.example", "Connection": "close"})
	})}}
	w := call(p, http.MethodGet, "https://www.steamgriddb.com/api/v2/x", map[string]string{"Authorization": "Bearer k"})
	if w.Code != 200 || w.Body.String() != `{"ok":true}` || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%d %s %v", w.Code, w.Body.String(), w.Header())
	}
	if seen.Header.Get("Authorization") != "Bearer k" || seen.Header.Get("User-Agent") != "DiscMenu-Konfigurator" {
		t.Errorf("Kopfzeilen ans Ziel: %v", seen.Header)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Header().Get("Connection") != "" {
		t.Errorf("Kopfzeilen zurück: %v", w.Header())
	}
	if w := call(p, http.MethodGet, "https://store.steampowered.com/weiter", nil); w.Code != 403 || !strings.Contains(w.Body.String(), "Weiterleitung") {
		t.Errorf("Weiterleitung: %d %s", w.Code, w.Body.String())
	}
}

func TestHerkunft(t *testing.T) {
	p := &Proxy{Origins: []string{"https://a.example", "https://b.example"}, Client: &http.Client{Transport: fakeTransport(func(r *http.Request) *http.Response { return resp(200, "ok", nil) })}}
	if w := call(p, http.MethodGet, "https://store.steampowered.com/", map[string]string{"Origin": "https://x.example"}); w.Code != 403 {
		t.Errorf("fremde Herkunft: %d", w.Code)
	}
	if w := call(p, http.MethodGet, "https://store.steampowered.com/", nil); w.Code != 403 {
		t.Errorf("ohne Herkunft: %d", w.Code)
	}
	w := call(p, http.MethodGet, "https://store.steampowered.com/", map[string]string{"Origin": "https://b.example"})
	if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "https://b.example" {
		t.Errorf("erlaubte Herkunft: %d %v", w.Code, w.Header())
	}
}
