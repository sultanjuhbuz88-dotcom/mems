// MEMS launcher: serves the embedded program on localhost and opens it in its own window.
// (c) 2026 Ebrahim Adel Ebrahim Kamel. All rights reserved.
package main

import (
	_ "embed"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

//go:embed index.html
var page []byte

var last int64

func touch() { atomic.StoreInt64(&last, time.Now().Unix()) }

func urlFor(port int) string { return "http://localhost:" + strconv.Itoa(port) + "/" }

// alive reports whether a copy of this program is already serving on the port.
func alive(port int) bool {
	c := http.Client{Timeout: 800 * time.Millisecond}
	r, err := c.Get(urlFor(port) + "ping")
	if err != nil {
		return false
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return string(b) == "ok"
}

func openApp(port int) {
	local := os.Getenv("LOCALAPPDATA")
	args := []string{
		"--app=" + urlFor(port),
		"--user-data-dir=" + filepath.Join(local, "MEMS-Profile"),
		"--no-first-run",
		"--no-default-browser-check",
	}
	pf86 := os.Getenv("ProgramFiles(x86)")
	pf := os.Getenv("ProgramFiles")
	for _, c := range []string{
		pf86 + `\Microsoft\Edge\Application\msedge.exe`,
		pf + `\Microsoft\Edge\Application\msedge.exe`,
		pf + `\Google\Chrome\Application\chrome.exe`,
		pf86 + `\Google\Chrome\Application\chrome.exe`,
		local + `\Google\Chrome\Application\chrome.exe`,
	} {
		if _, err := os.Stat(c); err == nil {
			if exec.Command(c, args...).Start() == nil {
				return
			}
		}
	}
	// last resort: the default browser
	exec.Command("rundll32", "url.dll,FileProtocolHandler", urlFor(port)).Start()
}

func main() {
	for port := 8765; port <= 8775; port++ {
		if alive(port) {
			openApp(port)
			return
		}
		ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err != nil {
			continue
		}
		touch()
		mux := http.NewServeMux()
		mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
			touch()
			w.Header().Set("Cache-Control", "no-store")
			w.Write([]byte("ok"))
		})
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" && r.URL.Path != "/index.html" {
				http.NotFound(w, r)
				return
			}
			touch()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(page)
		})
		go http.Serve(ln, mux)
		openApp(port)
		// the page pings every 5 seconds while it is open; quit 10 minutes after the window is closed
		for {
			time.Sleep(5 * time.Second)
			if time.Now().Unix()-atomic.LoadInt64(&last) > 600 {
				return
			}
		}
	}
}
