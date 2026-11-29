FROM golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d AS builder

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
