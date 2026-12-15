FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS builder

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
