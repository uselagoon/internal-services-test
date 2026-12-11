FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /internal-services-test

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o internal-services-test .

FROM alpine:3

WORKDIR /internal-services-test

COPY --from=builder /internal-services-test/internal-services-test .

ENV STORAGE_LOCATION='/app/files'

EXPOSE 3000

CMD sleep 10 && ./internal-services-test
