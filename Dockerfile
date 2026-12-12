FROM golang:1.22 AS build

WORKDIR /src
COPY go.mod ./
COPY architect ./architect
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/specsight-api ./cmd/architect

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/specsight-api /specsight-api
EXPOSE 8080
ENTRYPOINT ["/specsight-api"]
