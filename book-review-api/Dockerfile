FROM golang:1.27.4-alpine3.24 AS build
WORKDIR /src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/book-review-api ./cmd/book-review-api

FROM alpine:3.25.0
RUN adduser -D -H -u 10001 app
COPY --from=build /out/book-review-api /usr/local/bin/book-review-api
USER app
EXPOSE 8080
ENTRYPOINT ["book-review-api"]
