#!/bin/sh
# Starts the app as an ordinary user, with a data folder it can write to.
#
# Started as root (the default), it makes /data writable and then drops to the
# user named by PUID and PGID — set them to your own IDs (`id -u`, `id -g`) and a
# host folder mounted at /data stays yours — or, without them, to the image's
# own missionflow user.
#
# Started as some other user (`docker run --user`, compose `user:`), it runs the
# app as that user and leaves the folder alone; the app then says so plainly if
# it cannot write there.
set -eu

if [ "$(id -u)" != 0 ]; then
  exec /app/App "$@"
fi

uid="${PUID:-$(id -u missionflow)}"
gid="${PGID:-$(id -g missionflow)}"

# Only a folder the app cannot already write to is changed: typically a host
# folder mounted here, which Docker creates owned by root, or one that belongs
# to someone else. A named volume starts out writable and is left as it is.
if [ -d /data ] && ! setpriv --reuid="$uid" --regid="$gid" --clear-groups test -w /data; then
  echo "[ NOTICE ] /data is not writable by user $uid; handing it over (chown -R $uid:$gid)"
  chown -R "$uid:$gid" /data
fi

exec setpriv --reuid="$uid" --regid="$gid" --clear-groups /app/App "$@"
