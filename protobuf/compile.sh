#!/bin/bash

cd "$(dirname "$0")" || exit

for service_name in "$@"; do
  protoc -I. \
    --go_out=paths=source_relative:./ \
    --go-grpc_out=paths=source_relative,require_unimplemented_servers=false:./ \
    --grpc-gateway_out=logtostderr=true,allow_delete_body=true,paths=source_relative:. \
    --swagger_out=logtostderr=true,allow_delete_body=true:. \
    "$service_name"/*.proto

  mkdir -p "../swagger/$service_name"
  source_file="./$service_name/service.swagger.json"
  desc_file="../swagger/$service_name/swagger.json"

  DEPLOY_ENV=${DEPLOY_ENV:-dev}

  SCHEME="http"
  PORT=":9080"

  cat "${source_file}" |
    jq --arg host "${DEPLOY_ENV}.store.com${PORT}" \
      --arg scheme ${SCHEME} \
      '. + { "schemes": [$scheme] } + { "host": $host }' > "${desc_file}"

  rm "$service_name"/*.swagger.json
done