#!/bin/bash

cd "$(dirname "$0")" || exit

service_name=""
if [ ! "$1" ]; then
  {
    echo "please input service_name"
    exit 1
  }
else
  service_name=$1
fi

protoc -I. \
  --go_out=paths=source_relative:./ \
  --go-grpc_out=paths=source_relative,require_unimplemented_servers=false:./ \
  --grpc-gateway_out=logtostderr=true,allow_delete_body=true,paths=source_relative:. \
  --swagger_out=logtostderr=true,allow_delete_body=true:. \
  "$service_name"/*.proto

mkdir -p "../swagger/$service_name"
source_file="./$service_name/$service_name.swagger.json"
desc_file="../swagger/$service_name/swagger.json"

DEPLOY_ENV=${DEPLOY_ENV:-dev}

if [ "${DEPLOY_ENV}" == "prod" ]; then
  SCHEME="https"
elif [ "${DEPLOY_ENV}" == "release" ]; then
  DEPLOY_ENV="test"
  SCHEME="http"
  PORT=":9080"
else
  SCHEME="http"
  PORT=":9080"
fi

cat "${source_file}" |
  jq --arg host "${DEPLOY_ENV}.localhost${PORT}" \
    --arg scheme ${SCHEME} \
    '. + { "schemes": [$scheme] } + { "host": $host }' > "${desc_file}"

rm "$service_name"/*.swagger.json