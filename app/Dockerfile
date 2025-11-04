# Use a newer Go image (1.25 or higher)
FROM golang:1.25.3 AS builder

WORKDIR /app

COPY . .

RUN go mod tidy && go build -o main .

# Use a lightweight image for the final build
FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=builder /app/main .

CMD ["/app/main"]
