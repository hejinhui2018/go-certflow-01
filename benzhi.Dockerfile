FROM golang:1.23.12-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/certflow ./cmd/certflow
RUN CGO_ENABLED=0 go build -o /out/certflow-smoke ./cmd/certflow-smoke

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/certflow /usr/local/bin/certflow
COPY --from=build /out/certflow-smoke /usr/local/bin/certflow-smoke
ENTRYPOINT ["/usr/local/bin/certflow"]

