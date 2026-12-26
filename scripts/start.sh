#!/bin/sh
# Starts the site in its container: brings the database and the seeded
# content up to date, creates the admin the first time, then runs the
# scheduler (due publishes, pruning, the nightly backup) beside the server.
#
# With arguments it runs that command instead: `docker run … panniercms pannier:doctor`.
set -eu
[ $# -gt 0 ] && exec site "$@"

mkdir -p /data/storage/app/public
site migrate --force
site pannier:migrate -n

# Brings in what is new in seed/. A record an editor has changed is kept as
# it is, and one they deleted is not made again.
site pannier:seed site --force
site site:pictures || echo "The home page keeps its older pictures and words." >&2
if [ -n "${SITE_ADMIN_EMAIL:-}" ] && [ ! -f /data/storage/.admin ]; then
    site pannier:user "$SITE_ADMIN_EMAIL" --role admin
    touch /data/storage/.admin
fi

# Started again if it ever stops; the container ends with the server.
(while :; do site schedule:work --quiet || true; sleep 10; done) &
exec site serve
