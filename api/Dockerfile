FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /groupie-api .

FROM scratch
COPY --from=build /groupie-api /groupie-api
EXPOSE 8080
ENTRYPOINT ["/groupie-api"]
