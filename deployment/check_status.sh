#!/bin/sh

cd "$(dirname "$0")" || exit

. ./env.sh

docker-compose -p $APP_NAME ps
