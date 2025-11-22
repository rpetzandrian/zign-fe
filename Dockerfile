FROM golang:1.22-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /server

FROM gcr.io/distroless/static-debian11
WORKDIR /app

COPY --from=build /server .

EXPOSE 3001

CMD ["./server"]