FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN apk add --no-cache git gcc musl-dev
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /bin/backend ./main.go

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=build /bin/backend /bin/backend
EXPOSE 8080
ENTRYPOINT ["/bin/backend"]
