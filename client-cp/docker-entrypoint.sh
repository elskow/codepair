#!/bin/sh
set -e

envsubst '${PORT} ${CORE_HOST} ${CORE_PORT} ${PEER_HOST} ${PEER_PORT}' \
    < /etc/nginx/codepair.conf.template \
    > /etc/nginx/conf.d/default.conf

exec "$@"
