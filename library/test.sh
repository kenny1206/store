#!/bin/bash

set -e

cd "$(dirname "$0")" || exit

go test ./... -v -cover