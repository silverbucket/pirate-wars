// Command web serves the packaged browser build to this computer only.
package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"path"
	"strings"
	"time"
)

// Read the archive itself, so what you play is exactly what a host would get.
func serveZip(name string) (http.Handler, error) {
	z, err := zip.OpenReader(name)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	files := map[string][]byte{}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		files[f.Name], err = io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(name, ".wasm") {
			w.Header().Set("Content-Type", "application/wasm")
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	}), nil
}

func main() {
	name := flag.String("zip", "dist/pirate-wars-web.zip", "packaged browser build")
	// Browsers keep saves per address, so a changing port would hide them.
	port := flag.Int("port", 8017, "port on this computer")
	flag.Parse()
	game, err := serveZip(*name)
	if err != nil {
		log.Fatal(err)
	}
	addr := fmt.Sprintf("localhost:%d", *port)
	fmt.Printf("Open http://%s in a browser. Press Ctrl+C here to stop.\n", addr)
	log.Fatal(http.ListenAndServe(addr, game))
}
