FROM docker.io/library/golang:1.27-alpine AS build
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY src ./src
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" -o /out/ocrss ./cmd/ocrss
RUN mkdir -m 1777 /out/tmp

FROM scratch
ENV TMPDIR=/tmp
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/ocrss /ocrss
COPY --from=build /out/tmp /tmp
EXPOSE 8096
ENTRYPOINT ["/ocrss"]
