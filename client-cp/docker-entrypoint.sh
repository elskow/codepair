#!/bin/sh
set -e

envsubst '${PORT} ${CODEPAIR_CORE_HOST} ${CODEPAIR_PEER_HOST}' \
    < /etc/nginx/codepair.conf.template \
    > /etc/nginx/conf.d/default.conf

exec "$@"
