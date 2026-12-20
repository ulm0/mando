# Build context: the repository root (build.sh: docker build -f images/mando/Dockerfile .)
FROM golang:1.27-alpine@sha256:eb61c3873c97416fff0116553fff65d67a3549f72e11d9758849a689cdd8b523 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o /out/usr/local/bin/mando ./cmd/mando
# the shipped allow list: empty, so nothing is ever sent
RUN mkdir -p /out/etc/mando && printf '{"rules":[]}\n' > /out/etc/mando/tx.json
FROM scratch
COPY --from=build /out/ /
USER 1000:1000
