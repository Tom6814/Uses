FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY static ./static
RUN mkdir -p /data && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/uses .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/uses /uses
COPY --from=build --chown=nonroot:nonroot /data /data
ENV PORT=8080 DATA_FILE=/data/uses.json ADMIN_TOKEN_FILE=/data/admin-token
EXPOSE 8080
VOLUME ["/data"]
USER nonroot
ENTRYPOINT ["/uses"]
