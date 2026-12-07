#!/bin/sh
set -e

envsubst '${PORT} ${CORE_HOST} ${PEER_HOST}' \
    < /etc/nginx/codepair.conf.template \
    > /etc/nginx/conf.d/default.conf

exec "$@"
