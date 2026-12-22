# The build stages run on your machine's own CPU type, even when the image is
# for another one (such as building on a Mac for an x86 mini PC).
FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/cigar-log .
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/cigar-log /cigar-log
# A new named volume copies this folder's owner, so the app can write to it.
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV DB_PATH=/data/cigar-log.db
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/cigar-log"]
