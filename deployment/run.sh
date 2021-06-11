#!/bin/sh

cd "$(dirname "$0")" || exit

. ./env.sh

export VERSION=${2:-$COMMIT_HASH}

docker network create store || true

docker-compose -p $APP_NAME up -d
