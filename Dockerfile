FROM golang:1.26-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS builder
COPY ./ /go/src
WORKDIR /go/src
RUN go mod download && go build -o /bin/go-clamav .

FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
RUN apt-get update && apt-get install -y ca-certificates
RUN groupadd -r app --gid=10001 && useradd -r -g app app --uid=10001
COPY --from=builder /bin/go-clamav /bin/go-clamav
USER app
ENTRYPOINT ["/bin/go-clamav"]
CMD ["poll"]