FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go catalog.txt menu-prices.json ./
COPY web/ ./web/

FROM source AS test
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go test ./...

FROM source AS build
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/byk . && mkdir -p /out/data

FROM scratch
COPY --from=build /out/byk /byk
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
ENV DB_PATH=/data/byk.db
EXPOSE 8080
ENTRYPOINT ["/byk"]
