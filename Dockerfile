# syntax=docker/dockerfile:1
FROM node:24-alpine AS ui
WORKDIR /ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY ui ./
RUN node build.mjs /dist

FROM golang:1.26-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

# Runs the tests against the same PDF tools that ship.
FROM source AS test
RUN apk add --no-cache poppler-utils qpdf
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test ./...

FROM source AS build
COPY . .
COPY --from=ui /dist ./dist
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dooit .

FROM alpine:3.23
RUN apk add --no-cache poppler-utils qpdf
COPY --from=build /dooit /usr/local/bin/dooit
ENV DOOIT_DB=/data/dooit.db
USER 1000:1000
EXPOSE 8787
HEALTHCHECK --interval=60s --timeout=5s --start-period=5s CMD ["dooit", "health"]
ENTRYPOINT ["dooit"]
CMD ["serve"]
