# Step 1: build the page.
FROM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Step 2: build the program. The page comes first, because Go puts web/dist
# into the program.
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -o /fundingscope ./cmd/fundingscope

# Step 3: the final image, with only the program.
FROM alpine:3.24
# The program calls the exchanges over HTTPS, so it needs CA certificates.
RUN apk add --no-cache ca-certificates \
	&& adduser -D -H -u 10001 app \
	&& mkdir -p /app/data \
	&& chown app:app /app/data
COPY --from=build /fundingscope /usr/local/bin/fundingscope
# The database is saved in data/funding.db, starting at this folder. A new
# volume copies the owner of /app/data, so the app user can write to it.
WORKDIR /app
VOLUME /app/data
USER app
EXPOSE 8080
ENTRYPOINT ["fundingscope"]
CMD ["-addr", ":8080"]
