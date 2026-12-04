FROM golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee AS builder

ARG GOOS
ARG LDFLAGS
ARG GOARCH

WORKDIR /workspace

ADD go.mod go.mod
ADD go.sum go.sum

RUN go mod download

ADD internal/ internal/
ADD api/ api/
ADD pkg/ pkg/
ADD main.go main.go

RUN CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" go build -ldflags "$LDFLAGS" -o cuestomize main.go


FROM gcr.io/distroless/static:nonroot

ENV CUE_CACHE_DIR=/tmp/cue-cache

COPY --from=builder /workspace/cuestomize /usr/local/bin/cuestomize

ENTRYPOINT ["/usr/local/bin/cuestomize"]
