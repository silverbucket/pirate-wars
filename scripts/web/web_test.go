package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The harness plays the packaged game in a frame by sending it key events, and
// reads the save out of localStorage. It reports once per scenario.
const harness = `<!doctype html><body style="margin:0"><script>
const wait = ms => new Promise(r => setTimeout(r, ms));
let frame;
async function until(what, test) {
	for (let i = 0; i < 1200; i++) { const v = test(); if (v) return v; await wait(50); }
	throw new Error("timed out waiting for " + what);
}
async function open(src) {
	frame?.remove();
	frame = document.createElement("iframe");
	frame.style = "border:0;width:1280px;height:800px";
	frame.src = src;
	document.body.append(frame);
	await ready();
}
async function ready() {
	await until("the title", () => frame.contentDocument?.querySelector("canvas") && frame.contentDocument.getElementById("status")?.hidden);
	await wait(500);
}
async function reload() {
	frame.contentDocument.body.dataset.old = "1";
	frame.contentWindow.location.reload();
	await until("the reload", () => frame.contentDocument?.body && !frame.contentDocument.body.dataset.old);
	await ready();
}
async function keys(...codes) {
	for (const code of codes) {
		const canvas = frame.contentDocument.querySelector("canvas");
		if (!canvas) throw new Error("the game stopped before " + code);
		for (const type of ["keydown", "keyup"]) {
			canvas.dispatchEvent(new frame.contentWindow.KeyboardEvent(type, { code, key: code, bubbles: true, cancelable: true }));
			await wait(120);
		}
	}
}
const file = name => localStorage.getItem("pirate-wars/" + name);
const careers = () => Object.fromEntries(Object.entries(localStorage).filter(([k]) => k.includes("career-")).sort());
const play = {
	async sail() {
		await open("/");
		await keys("F1", "KeyM", "Escape", "Enter", "Enter"); // A first career, then its captain.
		await until("the first career save", () => Object.keys(localStorage).some(k => k.endsWith("-current.sav")));
		// Ebitengine limits catch-up on slow frames. Count at most 50 ms
		// per frame so software rendering can't use up the sailing time.
		let last = await new Promise(requestAnimationFrame);
		for (let remaining = 3000; remaining > 0;) {
			const now = await new Promise(requestAnimationFrame);
			remaining -= Math.min(now - last, 50);
			last = now;
		}
		// Leave without saving. The page's own farewell has to do it.
		await reload();
		const first = careers();
		await keys("Enter", "KeyV", "KeyS");
		return { first, again: careers(), settings: file("settings.json") };
	},
	async resume() {
		const first = careers();
		await open("/");
		await keys("Enter", "KeyV", "KeyS");
		return { first, again: careers(), settings: file("settings.json") };
	},
	async blocked() {
		await open("/blocked");
		await keys("Enter", "Enter");
		await wait(1000);
		await keys("KeyV", "KeyS", "KeyV", "KeyR", "KeyR", "F1", "KeyM", "Escape");
		await wait(500);
		if (!frame.contentDocument.getElementById("status").hidden) throw new Error("the game stopped");
		return {};
	},
};
play[location.hash.slice(1)]().then(r => r, e => ({ error: String(e) }))
	.then(r => fetch("/report", { method: "POST", body: JSON.stringify(r) }));
</script>`

type report struct {
	First, Again    map[string]string
	Settings, Error string
}

func findChrome() string {
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome", "google-chrome-stable", "chromium",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// tick reads the voyage's clock from the one current save.
func tick(t *testing.T, saves map[string]string) int {
	t.Helper()
	found := -1
	for name, save := range saves {
		if !strings.HasSuffix(name, "-current.sav") {
			continue
		}
		if found >= 0 {
			t.Fatal("reloading split the career")
		}
		data, err := base64.StdEncoding.DecodeString(save)
		if err != nil {
			t.Fatal(err)
		}
		z, err := gzip.NewReader(bytes.NewReader(bytes.SplitN(data, []byte("\n"), 4)[3]))
		if err != nil {
			t.Fatal(err)
		}
		var s struct{ Tick int }
		if err := json.NewDecoder(z).Decode(&s); err != nil {
			t.Fatal(err)
		}
		found = s.Tick
	}
	return found
}

// Run with make test-web, which packages the game first.
func TestSaveSurvivesReloadAndRestart(t *testing.T) {
	archive := os.Getenv("PIRATE_WARS_WEB")
	if archive == "" {
		t.Skip("run make test-web")
	}
	chrome := findChrome()
	if chrome == "" {
		t.Fatal("install Chrome or set CHROME to its path")
	}
	game, err := serveZip(archive)
	if err != nil {
		t.Fatal(err)
	}
	reports := make(chan report, 1)
	mux := http.NewServeMux()
	mux.Handle("/", game)
	mux.HandleFunc("/harness", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, harness) })
	mux.HandleFunc("/report", func(w http.ResponseWriter, r *http.Request) {
		var got report
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			got.Error = err.Error()
		}
		reports <- got
	})
	// Blocking storage makes browsers throw as soon as a page reads the property.
	mux.HandleFunc("/blocked", func(w http.ResponseWriter, r *http.Request) {
		page := httptest.NewRecorder()
		game.ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
		fmt.Fprint(w, strings.Replace(page.Body.String(), "<body>", `<body><script>
			Object.defineProperty(window, "localStorage", { get() { throw new DOMException("denied", "SecurityError"); } });
		</script>`, 1))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	profile := t.TempDir()
	run := func(scenario string) report {
		t.Helper()
		var log bytes.Buffer
		cmd := exec.Command(chrome, "--headless=new", "--no-first-run", "--no-default-browser-check", "--disable-background-networking",
			"--password-store=basic", "--use-mock-keychain", "--enable-unsafe-swiftshader", "--enable-logging=stderr",
			"--window-size=1300,900", "--user-data-dir="+filepath.Join(profile, "chrome"), srv.URL+"/harness#"+scenario)
		if runtime.GOOS == "linux" {
			cmd.Args = append(cmd.Args, "--no-sandbox")
		}
		cmd.Stderr = &log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		var got report
		select {
		case got = <-reports:
		case <-time.After(3 * time.Minute):
			got.Error = "no answer from the browser"
		}
		// Let the browser close as it would for a player, so it writes storage out.
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
		if got.Error != "" {
			t.Fatalf("%s: %s\n%s", scenario, got.Error, log.String())
		}
		return got
	}

	sailed := run("sail")
	if got := tick(t, sailed.First); got < 8 {
		t.Fatalf("expected at least 8 ticks at sea before reload, saved tick %d", got)
	}
	if !maps.Equal(sailed.First, sailed.Again) {
		t.Fatalf("page reload changed the voyage from tick %d to %d", tick(t, sailed.First), tick(t, sailed.Again))
	}
	resumed := run("resume")
	if !maps.Equal(resumed.First, sailed.Again) || !maps.Equal(resumed.Again, sailed.Again) {
		t.Fatal("closing the browser lost or changed the voyage")
	}
	// The career also adds the faces it met, which vary with its seed.
	var kept struct {
		ReducedMotion, Begun bool
		Met                  []int
	}
	data, err := base64.StdEncoding.DecodeString(sailed.Settings)
	if err == nil {
		err = json.Unmarshal(data, &kept)
	}
	if err != nil || !kept.ReducedMotion || !kept.Begun || len(kept.Met) == 0 || resumed.Settings != sailed.Settings {
		t.Fatalf("settings: %s then %q (%v)", data, resumed.Settings, err)
	}
	run("blocked")
	t.Logf("tick %d survived a reload and a browser restart", tick(t, sailed.First))
}
