#!/bin/sh

set -e

cd "$(dirname "$0")" || exit
. ./env.sh

export DEPLOY_ENV=${1:-dev}
export VERSION=${2:-$COMMIT_HASH}

echo "version: ${VERSION} \n env: $DEPLOY_ENV \n"

go install \
    github.com/grpc-ecosystem/grpc-gateway/protoc-gen-grpc-gateway \
    github.com/grpc-ecosystem/grpc-gateway/protoc-gen-swagger \
    github.com/golang/protobuf/protoc-gen-go

go mod vendor

docker-compose -p $APP_NAME -f docker-compose.yml build --force-rm