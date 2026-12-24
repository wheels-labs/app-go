// Command app-go is a small web app to deliver: one page, and a health check.
package main

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// greeting is what the page says. Change it, push, and see it on the page.
const greeting = "Hello from Wheels!"

// version is the commit the program was built from; the Dockerfile sets it.
var version = "dev"

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>app-go</title>
<style>
body { font-family: system-ui, sans-serif; margin: 20vh auto 0; max-width: 40rem; padding: 0 1rem; text-align: center; }
</style>
</head>
<body>
<h1>{{.Greeting}}</h1>
<p>Version <code>{{.Version}}</code></p>
</body>
</html>
`))

// handler answers the page at / and the health check at /healthz, and 404 anywhere else.
func handler(greeting, version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store") // so that a new version shows at once
		data := struct{ Greeting, Version string }{greeting, version}
		if err := page.Execute(w, data); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func main() {
	server := &http.Server{Addr: ":8080", Handler: handler(greeting, version), ReadHeaderTimeout: 5 * time.Second}

	// A container is stopped with SIGTERM: requests that are being answered end first.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		stopped <- server.Shutdown(end)
	}()

	log.Printf("app-go %s listens on %s", version, server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if err := <-stopped; err != nil {
		log.Fatal(err)
	}
}
