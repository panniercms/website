#!/bin/sh
# Starts the site in its container: brings the database up to date, loads
# the content and creates the admin the first time, then runs the scheduler
# (due publishes, pruning, the nightly backup) beside the server.
#
# With arguments it runs that command instead: `docker run … panniercms pannier:doctor`.
set -eu
[ $# -gt 0 ] && exec site "$@"

mkdir -p /data/storage/app/public
site migrate --force
site pannier:migrate -n

# The marker is written only once the content is in, so a first start that
# was cut short is taken up again by the next.
if [ ! -f /data/storage/.seeded ]; then
    site pannier:seed site --force
    touch /data/storage/.seeded
fi
if [ -n "${SITE_ADMIN_EMAIL:-}" ] && [ ! -f /data/storage/.admin ]; then
    site pannier:user "$SITE_ADMIN_EMAIL" --role admin
    touch /data/storage/.admin
fi

# Started again if it ever stops; the container ends with the server.
(while :; do site schedule:work --quiet || true; sleep 10; done) &
exec site serve
