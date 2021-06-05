#!/bin/sh

. ./deployment/env.sh

export VERSION=${1:-latest}

docker stack deploy -c deployment/docker-compose.yml --with-registry-auth ${APP_NAME}
