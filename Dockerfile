FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
WORKDIR /modulo
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out /
ENV MODULE_ADDR=:8080
ENTRYPOINT ["/server"]
