FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:3.20
RUN adduser -D appuser
USER appuser
COPY --from=build /app /app
EXPOSE 3000
ENTRYPOINT ["/app"]
