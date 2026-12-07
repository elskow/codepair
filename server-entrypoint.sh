#!/bin/sh
set -e

case "${ROLE:-}" in
    core) exec core ;;
    peer) exec peer ;;
    *)
        echo "ROLE must be either core or peer" >&2
        exit 1
        ;;
esac
