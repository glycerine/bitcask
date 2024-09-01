#!/bin/sh

[ -n "${PUID}" ] && usermod -u "${PUID}" bitcask
[ -n "${PGID}" ] && groupmod -g "${PGID}" bitcask

printf "Configuring bitcask...\n"
[ -z "${DATA}" ] && DATA="/data"
export DATA

printf "Switching UID=%s and GID=%s\n" "${PUID}" "${PGID}"
exec su-exec bitcask:bitcask "$@"
