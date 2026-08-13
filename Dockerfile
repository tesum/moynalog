FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/moynalog-server ./cmd/moynalog-server

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/moynalog-server /moynalog-server
EXPOSE 8080
ENTRYPOINT ["/moynalog-server"]
