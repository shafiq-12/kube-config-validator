FROM docker.io/library/golang:1.27 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o validator .

FROM scratch

COPY --from=build /app/validator /validator

USER 65532:65532

ENTRYPOINT ["/validator"]
