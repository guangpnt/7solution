FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o app ./cmd

FROM gcr.io/distroless/base-debian12
COPY --from=builder /app/app /
COPY /cmd ./data
EXPOSE 8080
CMD ["./app"]