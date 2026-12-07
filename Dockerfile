FROM golang:1.26 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/ssh-portfolio .

FROM alpine:3.24
WORKDIR /app

RUN adduser -D -s /bin/sh appuser
RUN mkdir -p /app/.ssh && chown appuser:appuser /app/.ssh
COPY --from=build /out/ssh-portfolio .

USER appuser
EXPOSE 23234
ENTRYPOINT ["/app/ssh-portfolio", "-ssh", "-listen", "0.0.0.0:23234"]

