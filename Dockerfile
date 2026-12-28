# Steps 1 and 2 always run on the processor of the building computer. Go then
# builds for the processor of the image, which is faster than emulating it.

# Step 1: build the page.
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Step 2: build the program. The page comes first, because Go puts web/dist
# into the program.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/web/dist web/dist
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /fundingscope ./cmd/fundingscope
RUN mkdir /data

# Step 3: the final image, with only the program. It has no RUN, so it needs
# no emulation either.
FROM alpine:3.24
# The program calls the exchanges over HTTPS, so it needs CA certificates.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /fundingscope /usr/local/bin/fundingscope
# The database is saved in data/funding.db, starting at this folder. A new
# volume copies the owner of /app/data, so the user below can write to it.
WORKDIR /app
COPY --from=build --chown=10001:10001 /data /app/data
VOLUME /app/data
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["fundingscope"]
CMD ["-addr", ":8080"]
