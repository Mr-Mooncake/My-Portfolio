# Build stage: compile a static binary (modernc.org/sqlite is pure Go, no cgo).
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
# go:embed (embed.go) compiles these into the binary, so they are needed here
# and nowhere else.
COPY templates ./templates
COPY static ./static
COPY content ./content
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/my-portfolio .

# Run stage: just the binary. Templates, static files and posts are inside it.
FROM alpine:3.20
# ca-certificates: needed for the HTTPS connection to Turso.
RUN apk add --no-cache ca-certificates && adduser -D -H app
WORKDIR /app
COPY --from=build /out/my-portfolio ./
# data/ holds the local SQLite index, rebuilt from the embedded content on every start.
RUN mkdir data && chown app data
USER app
# Render sets $PORT; the app reads it. 8080 is the fallback.
EXPOSE 8080
CMD ["./my-portfolio"]
