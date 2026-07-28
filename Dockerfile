FROM golang:1.25.1-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /go-everywhere .

FROM scratch

COPY --from=builder /go-everywhere /go-everywhere

ENV GIN_MODE=release
EXPOSE 8080
USER 65532:65532

ENTRYPOINT ["/go-everywhere"]
