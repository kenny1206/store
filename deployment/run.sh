#!/bin/sh

cd "$(dirname "$0")" || exit

. ./env.sh

docker network create store || true

docker-compose -p $APP_NAME up -d
