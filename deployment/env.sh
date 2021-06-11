#!/bin/sh

export APP_NAME=store

hash=$(git rev-parse --short=8 HEAD)
export COMMIT_HASH=$hash
