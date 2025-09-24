# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod .
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/subscriptionservice ./cmd/subscriptionservice

FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /
COPY --from=build /bin/subscriptionservice /subscriptionservice
COPY --from=build /app/configs /configs
COPY --from=build /app/docs /docs
EXPOSE 8000
USER nonroot:nonroot
ENTRYPOINT ["/subscriptionservice"]


