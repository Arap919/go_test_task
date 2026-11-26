FROM golang:1.26-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY wallets ./wallets
RUN CGO_ENABLED=0 go build -o /out/wallet-api .

FROM debian:bookworm-slim

COPY --from=build /out/wallet-api /usr/local/bin/wallet-api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/wallet-api"]