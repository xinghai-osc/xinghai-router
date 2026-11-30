#!/usr/bin/env bash
set -euo pipefail
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

usage() {
  printf '%s\n' 'Usage: rolling-update.sh [--local] [--rollback-on-failure] [--accept-hook PATH] [--env-file PATH] [--project-name NAME] IMAGE' \
    'Update an existing two-replica gateway. Specify a release tag or repository digest.' \
    'An acceptance hook receives SERVICE and CONTAINER_ID. Without a hook, confirm each replica interactively.' \
    'Use --rollback-on-failure only after verifying the previous image supports the new database schema.'
}
fail() { printf 'Rollout stopped: %s\n' "$*" >&2; exit 1; }
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
project=xinghai-rolling
env_file=$root/.env.rolling
hook=''
local_only=false
rollback=false
while (( $# > 1 )); do
  case "$1" in
    --local) local_only=true ;;
    --rollback-on-failure) rollback=true ;;
    --accept-hook) hook=$2; shift ;;
    --env-file) env_file=$2; shift ;;
    --project-name) project=$2; shift ;;
    *) usage >&2; exit 2 ;;
  esac
  shift
done
if [[ ${1:-} == --help || ${1:-} == -h ]]; then usage; exit 0; fi
(( $# == 1 )) || { usage >&2; exit 2; }
release=$1
[[ $project =~ ^[a-z0-9][a-z0-9_-]*$ ]] || fail 'invalid Compose project name'
[[ $release =~ ^[a-zA-Z0-9][a-zA-Z0-9._/@:-]*$ ]] || fail 'invalid image reference'
if [[ $release == *@* ]]; then
  [[ $release =~ ^[^@]+@sha256:[a-f0-9]{64}$ ]] || fail 'invalid image digest'
else
  [[ ${release##*/} =~ ^[^:]+:[a-zA-Z0-9_][a-zA-Z0-9_.-]*$ && $release != *:latest ]] || fail 'specify an explicit release tag or digest'
fi
[[ -f $env_file && -r $env_file ]] || fail 'environment file is not readable'
if [[ -n $hook ]]; then
  [[ -f $hook && -x $hook ]] || fail 'acceptance hook must be executable'
  hook=$(realpath -- "$hook")
elif [[ ! -t 0 ]]; then
  fail 'noninteractive rollout requires --accept-hook'
fi
attempts=${ROLLING_HEALTH_ATTEMPTS:-60}
[[ $attempts =~ ^[1-9][0-9]{0,3}$ ]] || fail 'invalid health check attempt count'
lock_dir=${ROLLING_LOCK_DIR:-/run/lock}/xinghai-rollout-$project
mkdir -m 755 -- "$lock_dir" 2>/dev/null || [[ -d $lock_dir && ! -L $lock_dir ]] || fail 'cannot create project lock directory'
exec 9<"$lock_dir"
flock -n 9 || fail 'another rollout holds this project lock'
export ROUTER_IMAGE=$release
dc() { docker compose --env-file "$env_file" -p "$project" -f "$root/docker-compose.rolling.yml" "$@"; }
container() {
  local cid
  cid=$(dc ps -q "$1") && [[ -n $cid && $cid != *[[:space:]]* ]] && printf '%s\n' "$cid"
}
image_id() { docker image inspect --format '{{.Id}}' "$1"; }
running_image() { docker inspect --format '{{.Image}}' "$1"; }
healthy() {
  local probe=$1 required=$2
  dc exec -T "$probe" wget -q -T 3 -t 1 -O - 'http://haproxy:8404/stats;csv' |
    awk -F, -v required="$required" '$1 == "routers" { seen[$2]++; if ($18 == "UP") up[$2]++ }
      END { for (i=1; i<=split(required, nodes, " "); i++) if (seen[nodes[i]] != 1 || up[nodes[i]] != 1) exit 1 }'
}
wait_healthy() {
  local n
  for (( n=1; n<=attempts; n++ )); do
    if healthy "$1" "$2"; then return 0; fi
    if (( n < attempts )); then sleep 2; fi
  done
  printf 'HAProxy health check failed for %s\n' "$2" >&2
  return 1
}
replace_node() {
  ROUTER_IMAGE=$2 dc up -d --no-deps --no-build --pull never --wait --wait-timeout 180 "$1"
}
accept_node() {
  local answer
  if [[ -n $hook ]]; then "$hook" "$1" "$2" 9<&-; return; fi
  printf 'Verify traffic, streams and settlement on %s (%s). Type yes to accept: ' "$1" "$2" >&2
  read -r answer && [[ $answer == yes ]]
}

dc config --quiet >/dev/null 2>&1 || fail 'invalid Compose configuration or environment file'
if ! $local_only; then docker pull "$release"; fi
target=$(image_id "$release")
[[ $target =~ ^sha256:[a-f0-9]{64}$ ]] || fail 'cannot identify target image'
declare -A previous active backup
nodes=(router-a router-b)
for node in "${nodes[@]}"; do
  active[$node]=$(container "$node") || fail "expected one running $node"
  previous[$node]=$(running_image "${active[$node]}")
  old=${previous[$node]}
  [[ $old =~ ^sha256:[a-f0-9]{64}$ && $(image_id "$old") == "$old" ]] || fail "old image unavailable for $node"
  backup[$node]=rolling-rollback/$project:${old#sha256:}
  docker image tag "$old" "${backup[$node]}"
  printf '%s previous image: %s\n' "$node" "${backup[$node]}"
done
both='router-a router-b'
for node in "${nodes[@]}"; do
  peer=router-a
  if [[ $node == router-a ]]; then peer=router-b; fi
  wait_healthy "$peer" "$both" || fail 'both backends must be ready'
  [[ $(container "$peer") == "${active[$peer]}" && $(container "$node") == "${active[$node]}" ]] || fail 'running containers changed during rollout'
  [[ $(image_id "$release") == "$target" ]] || fail 'release tag moved during rollout'
  changed=false
  result=0
  if [[ ${previous[$node]} != "$target" ]]; then
    changed=true
    replace_node "$node" "$release" || result=1
  fi
  if (( result == 0 )); then
    if cid=$(container "$node") && [[ $(running_image "$cid") == "$target" ]] &&
      wait_healthy "$peer" "$both" && accept_node "$node" "$cid" &&
      [[ $(container "$node") == "$cid" && $(container "$peer") == "${active[$peer]}" ]] && healthy "$peer" "$both"; then
      active[$node]=$cid
      printf '%s accepted\n' "$node"
      continue
    fi
  fi
  if $changed && $rollback; then
    [[ $(container "$peer") == "${active[$peer]}" ]] && healthy "$peer" "$peer" || fail "cannot verify healthy peer $peer for rollback"
    [[ $(image_id "${backup[$node]}") == "${previous[$node]}" ]] || fail "rollback image changed for $node"
    replace_node "$node" "${backup[$node]}" && cid=$(container "$node") &&
      [[ $(running_image "$cid") == "${previous[$node]}" ]] && wait_healthy "$peer" "$both" || fail "rollback failed for $node"
    printf 'Restored previous image on %s\n' "$node" >&2
  fi
  fail "replacement or acceptance failed on $node"
done
printf 'Both replicas accepted image %s (%s). Update ROUTER_IMAGE in your release configuration.\n' "$release" "$target"
