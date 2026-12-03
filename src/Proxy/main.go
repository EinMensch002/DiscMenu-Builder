// DiscMenu-Proxy: lokaler Proxy für die Web-App, statt des Cloudflare-Workers (Windows 11 und Linux).
// Doppelklick (Windows) bzw. start-proxy.sh (Linux) öffnet ein Fenster. Solange es offen ist, läuft der Proxy unter
// http://localhost:8787. Jede Anfrage erscheint als eine Zeile. Anleitung: docs/steamgriddb.md, Abschnitt "Lokaler Proxy".
//
// Aufruf: DiscMenu-Proxy [Port]   (Standard 8787)
// Optional: Umgebungsvariable ALLOWED_ORIGIN (z. B. https://einmensch002.github.io) beschränkt den Proxy auf bestimmte Seiten,
// mehrere Adressen mit Komma getrennt, wie beim Worker.
package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

// DefaultPort bleibt immer gleich, damit die Proxy-Adresse in der Web-App nicht neu eingetragen werden muss.
const DefaultPort = 8787

var version = "dev" // wird beim Bauen gesetzt (scripts/build.sh)

func main() {
	setupConsole()
	port := DefaultPort
	if len(os.Args) > 1 {
		n, err := strconv.Atoi(os.Args[1])
		if err != nil || n < 1 || n > 65535 {
			fail(fmt.Sprintf("Ungültiger Port %q. Aufruf: DiscMenu-Proxy [Port], ohne Angabe %d.", os.Args[1], DefaultPort))
		}
		port = n
	}
	var origins []string
	for _, o := range strings.Split(os.Getenv("ALLOWED_ORIGIN"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}

	// Nur auf diesem Gerät erreichbar (127.0.0.1 und ::1), nicht aus dem Netzwerk.
	l4, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		fail(fmt.Sprintf("Port %d ist schon belegt oder gesperrt (%v).\nLäuft der Proxy schon in einem anderen Fenster? Sonst mit anderem Port starten, z. B. \"DiscMenu-Proxy 8788\",\nund in der Web-App die Adresse anpassen.", port, err))
	}
	l6, _ := net.Listen("tcp", "[::1]:"+strconv.Itoa(port)) // ohne IPv6 eben nur 127.0.0.1

	addr := fmt.Sprintf("http://localhost:%d/?url={url}", port)
	fmt.Printf("DiscMenu-Proxy %s (Proxy-Version %d)\n\n", version, Version)
	fmt.Println("In der Web-App unter Einstellungen -> Proxy-Adresse eintragen:")
	fmt.Println()
	fmt.Println("    " + addr)
	fmt.Println()
	if len(origins) > 0 {
		fmt.Println("Nur für diese Seiten: " + strings.Join(origins, ", "))
	}
	fmt.Println("Fenster schließen (oder Strg+C) beendet den Proxy.")
	fmt.Println(strings.Repeat("-", 72))

	var mu sync.Mutex
	p := &Proxy{Origins: origins, Log: func(line string) { mu.Lock(); fmt.Println(line); mu.Unlock() }}
	errs := make(chan error, 2)
	go func() { errs <- http.Serve(l4, p) }()
	if l6 != nil {
		go func() { errs <- http.Serve(l6, p) }()
	}
	fail("Der Proxy wurde beendet: " + (<-errs).Error())
}

// fail zeigt den Fehler und wartet auf Enter, damit das Fenster nach einem Doppelklick nicht sofort verschwindet.
func fail(msg string) {
	fmt.Println()
	fmt.Println("FEHLER: " + msg)
	fmt.Println()
	fmt.Print("Enter drücken zum Schließen ...")
	bufio.NewReader(os.Stdin).ReadString('\n')
	os.Exit(1)
}
