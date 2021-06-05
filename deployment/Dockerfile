FROM golang:1.13.8 as builder

ARG DEPLOY_ENV
ARG APP_NAME

WORKDIR /opt/$APP_NAME

ADD . .
RUN GOOS=linux go build -mod=vendor -o /opt/$APP_NAME/$APP_NAME

FROM debian:buster-slim

ARG DEPLOY_ENV
ARG APP_NAME

COPY --from=builder /opt/$APP_NAME/$APP_NAME /opt/$APP_NAME/
COPY --from=builder /opt/$APP_NAME/config/${DEPLOY_ENV}/*.toml /opt/$APP_NAME/

WORKDIR /opt/$APP_NAME/

EXPOSE 5040
EXPOSE 5050

ENTRYPOINT ["./skeleton"]