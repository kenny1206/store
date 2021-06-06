#!/bin/sh

cd "$(dirname "$0")" || exit

. ./env.sh

export VERSION=${2:-latest}

docker network create store || true

docker-compose -p $APP_NAME up -d
