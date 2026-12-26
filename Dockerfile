FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web ./
RUN npm run build

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY --from=web /src/static ./static
RUN mkdir -p /data && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/uses .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/uses /uses
COPY --from=build --chown=nonroot:nonroot /data /data
ENV PORT=8080 DATA_FILE=/data/uses.json ADMIN_TOKEN_FILE=/data/admin-token
EXPOSE 8080
VOLUME ["/data"]
USER nonroot
ENTRYPOINT ["/uses"]
