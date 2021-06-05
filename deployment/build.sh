#!/bin/sh

set -e

export DEPLOY_ENV=${1:-dev}
export VERSION=${2:-latest}

echo "version: ${VERSION} \n env: $DEPLOY_ENV \n"

go install \
    github.com/grpc-ecosystem/grpc-gateway/protoc-gen-grpc-gateway \
    github.com/grpc-ecosystem/grpc-gateway/protoc-gen-swagger \
    github.com/golang/protobuf/protoc-gen-go

docker-compose -f deployment/docker-compose.yml build --force-rm