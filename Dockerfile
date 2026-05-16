# build stage
FROM golang:1.20-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go env -w GOPROXY=https://proxy.golang.org && \
	go get github.com/gorilla/mux@v1.8.0 github.com/lib/pq@v1.10.7 github.com/golang-jwt/jwt/v5@v5.1.0 golang.org/x/crypto@v0.12.0
COPY . .
RUN go build -o /app ./

# final
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=build /app /usr/local/bin/app
RUN chmod +x /usr/local/bin/app
RUN mkdir -p /app/migrations
COPY --from=build /src/migrations /app/migrations
EXPOSE 8080
WORKDIR /app
CMD ["/usr/local/bin/app"]
