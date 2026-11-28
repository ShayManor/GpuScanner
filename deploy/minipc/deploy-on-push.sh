#!/bin/sh
# Called every 2 minutes by gpuscanner-deploy.timer. When main on GitHub has a
# new commit, copies it into ~/gpuscanner, rebuilds the image, and restarts the
# API. If the new API fails its health check, the previous image is restored.
set -u
REPO=https://github.com/ShayManor/GpuScanner
DEST="$HOME/gpuscanner"
COMPOSE="$DEST/deploy/minipc/compose.sh"
STAMP="$HOME/.local/state/gpuscanner/deployed_sha"
mkdir -p "$(dirname "$STAMP")"

sha=$(git ls-remote "$REPO" refs/heads/main | cut -f1)
[ -n "$sha" ] || { echo "skip: could not reach GitHub"; exit 0; }
[ "$sha" = "$(cat "$STAMP" 2>/dev/null)" ] && exit 0

# A full disk crash-loops the Postgres containers on this box, so never build
# with less than 3 GB free.
free_kb=$(df -Pk "$HOME" | awk 'NR == 2 { print $4 }')
[ "$free_kb" -ge 3000000 ] || { echo "skip: only $((free_kb / 1024)) MB free, not building"; exit 1; }
echo "deploying $sha"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$REPO/archive/$sha.tar.gz" | tar -xz -C "$tmp" --strip-components=1 || exit 1
rsync -a "$tmp"/ "$DEST"/ || exit 1

# Keep the running image as gpuscanner:previous for rollback, dropping the one
# before it so each deploy does not leave another image on disk.
old_prev=$(docker image inspect -f '{{.Id}}' gpuscanner:previous 2>/dev/null)
docker tag gpuscanner:latest gpuscanner:previous
[ -n "$old_prev" ] && docker rmi "$old_prev" >/dev/null 2>&1

"$COMPOSE" build api || exit 1
"$COMPOSE" up -d api || exit 1

# The stamp is written even on rollback, so a broken commit is not rebuilt
# every 2 minutes; the next push deploys again.
echo "$sha" >"$STAMP"
for _ in 1 2 3 4 5 6 7 8 9 10; do
	sleep 3
	curl -fs http://127.0.0.1:5080/health >/dev/null && { echo "deployed $sha"; exit 0; }
done
echo "health check failed, rolling back to the previous image"
docker tag gpuscanner:previous gpuscanner:latest
"$COMPOSE" up -d --force-recreate api
exit 1
