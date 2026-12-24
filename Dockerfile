FROM docker.io/library/golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS source
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-buildvcs=false GOTOOLCHAIN=local
COPY go.mod *.go ./

# Only for CI: built with --target test. The image doesn't use it.
FROM source AS test
RUN go vet ./... && go test ./...

FROM source AS build
ARG VERSION=dev
RUN go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /app-go .

FROM scratch
COPY --from=build /app-go /app-go
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app-go"]
