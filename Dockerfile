FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:3.24
RUN adduser -D appuser
USER appuser
COPY --from=build /app /app
EXPOSE 3000
ENTRYPOINT ["/app"]