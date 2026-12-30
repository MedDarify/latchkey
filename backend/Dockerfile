# syntax=docker/dockerfile:1
FROM golang:1.27.5-alpine AS base
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# "docker build --target check ." looks at the code. The tests need Postgres and Kafka, so the pipeline runs them in this image.
FROM base AS check
ENV CI=true
RUN --mount=type=cache,target=/root/.cache/go-build go install gotest.tools/gotestsum@v1.13.0
RUN test -z "$(gofmt -l .)" || { echo "Not formatted:"; gofmt -l .; exit 1; }
RUN --mount=type=cache,target=/root/.cache/go-build go vet ./...
RUN mkdir reports
CMD ["gotestsum", "--junitfile", "reports/unit.xml", "--junitfile-testsuite-name", "relative", "--", "-timeout", "5m", "-count=1", "-coverpkg=./internal/...", "-coverprofile=reports/coverage.out", "./..."]

FROM base AS build
RUN --mount=type=cache,target=/root/.cache/go-build go build -ldflags="-s -w" -o /latchkey ./cmd/latchkey

FROM alpine:3.23
RUN adduser -D -u 10001 latchkey
COPY --from=build /latchkey /usr/local/bin/latchkey
USER 10001
EXPOSE 5100
ENTRYPOINT ["latchkey"]
