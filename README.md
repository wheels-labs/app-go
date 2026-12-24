# app-go

A small web app in Go, to have something to deliver: one page with a greeting and the app's version, and
a health check. It uses only Go's standard library. The spot [`go`](https://github.com/wheels-labs/spot-go)
of [wheels](https://github.com/wheels-labs/wheels) uses it.

| Address | Answer |
|---|---|
| `/` | the page |
| `/healthz` | `ok` |

```bash
go test ./...
go run .                                          # http://localhost:8080
docker build --build-arg VERSION=mine -t app-go . # or podman build
docker run --rm -p 8080:8080 app-go
```

The greeting is a line at the top of [`main.go`](main.go). The image has only the program, which doesn't
run as root.

In a session of wheels, [`.gitea/workflows/ci.yaml`](.gitea/workflows/ci.yaml) tests every push. A push to
`main` that passes also puts the image in the session's registry, tagged with the commit and `latest`.
