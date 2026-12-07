#!/bin/sh
# Starts the app as an ordinary user, with a data folder it can write to, and
# says at every start who that user is and why.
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

say() { echo "[ STARTUP ] $*"; }
owner() { stat -c %u:%g /data 2>/dev/null || echo "missing"; }

if [ "$(id -u)" != 0 ]; then
  say "Running as user $(id -u):$(id -g), as set by docker --user or compose user:. /data belongs to $(owner) and is left as it is."
  exec /app/App "$@"
fi

if [ -n "${PUID:-}${PGID:-}" ]; then
  uid="${PUID:-$(id -u missionflow)}"
  gid="${PGID:-$(id -g missionflow)}"
  why="from PUID and PGID"
else
  uid="$(id -u missionflow)"
  gid="$(id -g missionflow)"
  why="the image's missionflow user; set PUID and PGID to choose another"
fi

case "$uid:$gid" in
  *[!0-9:]* | :* | *:)
    echo "[ ERROR ] PUID and PGID must be numbers, such as the output of id -u and id -g; got PUID=${PUID:-} PGID=${PGID:-}" >&2
    exit 1 ;;
esac
if [ "$uid" = 0 ] || [ "$gid" = 0 ]; then
  echo "[ ERROR ] PUID and PGID cannot be 0: the app does not run as root. Use your own IDs (id -u, id -g) or leave them unset." >&2
  exit 1
fi

say "Running as user $uid:$gid ($why)."

# Only a folder the app cannot already write to is changed: typically a host
# folder mounted here, which Docker creates owned by root, or one that belongs
# to someone else. A named volume starts out writable and is left as it is.
if [ -d /data ] && ! setpriv --reuid="$uid" --regid="$gid" --clear-groups test -w /data; then
  say "/data belongs to $(owner), which user $uid cannot write to; handing it over (chown -R $uid:$gid /data)."
  chown -R "$uid:$gid" /data
else
  say "/data belongs to $(owner) and is writable; left as it is."
fi

exec setpriv --reuid="$uid" --regid="$gid" --clear-groups /app/App "$@"
