FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /service ./cmd/app

FROM alpine:3.22
COPY --from=build /service /service
COPY config.yaml /config.yaml
USER 65534:65534
ENTRYPOINT ["/service"]
