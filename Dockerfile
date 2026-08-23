FROM golang:1.27-alpine AS build

ARG TARGETARCH

# Optional version metadata (.git is not part of the build context).
ARG VERSION=dev
ARG RELEASE=miniminio

ENV GOPATH=/go
ENV CGO_ENABLED=0

WORKDIR /build

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build \
    -trimpath \
    -ldflags "-s -w \
    -X github.com/minio/minio/cmd.Version=${VERSION} \
    -X github.com/minio/minio/cmd.ReleaseTag=${RELEASE} \
    -X github.com/minio/minio/cmd.ShortCommitID=${VERSION}" \
    -o /go/bin/minio .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

COPY --from=build /go/bin/minio /usr/bin/minio
COPY dockerscripts/docker-entrypoint.sh /usr/bin/docker-entrypoint.sh

ENTRYPOINT ["/usr/bin/docker-entrypoint.sh"]

VOLUME ["/data"]

EXPOSE 9000

CMD ["minio"]
