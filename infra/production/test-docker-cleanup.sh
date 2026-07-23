#!/usr/bin/env bash
set -Eeuo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cleanup="$repo_root/infra/production/adalqarau-docker-cleanup"
service="$repo_root/infra/production/adalqarau-docker-cleanup.service"
timer="$repo_root/infra/production/adalqarau-docker-cleanup.timer"
tmp_root=$(mktemp -d)
lock_holder=""
trap '[[ -z "$lock_holder" ]] || kill "$lock_holder" 2>/dev/null || true; rm -rf "$tmp_root"' EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

assert_contains() {
  grep -Fq -- "$2" "$1" || fail "$1 does not contain: $2"
}

assert_not_contains() {
  if grep -Fq -- "$2" "$1"; then
    fail "$1 unexpectedly contains: $2"
  fi
}

assert_status() {
  [[ "$run_status" -eq "$1" ]] || {
    cat "$case_dir/output" >&2
    fail "expected status $1, got $run_status"
  }
}

new_case() {
  case_dir="$tmp_root/$1"
  mkdir -p "$case_dir/bin" "$case_dir/compose" "$case_dir/infra"
  : >"$case_dir/images.tsv"
  : >"$case_dir/containers.tsv"
  : >"$case_dir/docker.log"
  printf '1000 800\n' >"$case_dir/filesystem"
  fake_docker="$case_dir/bin/docker"
  fake_df="$case_dir/bin/df"
  cp "$tmp_root/fake-docker" "$fake_docker"
  cp "$tmp_root/fake-df" "$fake_df"
  chmod +x "$fake_docker" "$fake_df"
}

add_image() {
  printf '%s\t%s\t%s\n' "$1" "$2" "$3" >>"$case_dir/images.tsv"
}

invoke() {
  local mode="$1"
  shift
  set +e
  env \
    DOCKER="$fake_docker" \
    DF="$fake_df" \
    FAKE_IMAGES="$case_dir/images.tsv" \
    FAKE_CONTAINERS="$case_dir/containers.tsv" \
    FAKE_DOCKER_LOG="$case_dir/docker.log" \
    FAKE_FILESYSTEM="$case_dir/filesystem" \
    JOURNAL_STREAM="test-journal-stream" \
    LOCK_FILE="$case_dir/maintenance.lock" \
    KEEP_FILE="$case_dir/keep" \
    READY_FILE="$case_dir/ready" \
    INFRA_ROOT="$case_dir/infra" \
    COMPOSE_SEARCH_ROOT="$case_dir/compose" \
    BACKEND_REPOSITORY="registry/backend" \
    "$@" "$cleanup" "$mode" >"$case_dir/output" 2>&1
  run_status=$?
  set -e
}

cat >"$tmp_root/fake-docker" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
printf '%s\n' "$*" >>"$FAKE_DOCKER_LOG"

image_field() {
  local ref="$1" field="$2"
  awk -F '\t' -v ref="$ref" -v field="$field" '
    $1 == ref { print $field; found=1; exit }
    {
      count=split($3, tags, ",")
      for (i=1; i<=count; i++) {
        if (tags[i] == ref) { print $field; found=1; exit }
      }
    }
    END { if (!found) exit 1 }
  ' "$FAKE_IMAGES"
}

reduce_used() {
  local amount="$1" total used
  read -r total used <"$FAKE_FILESYSTEM"
  used=$((used - amount))
  ((used < 0)) && used=0
  printf '%s %s\n' "$total" "$used" >"$FAKE_FILESYSTEM"
}

case "${1:-} ${2:-}" in
  "ps -aq")
    cut -f1 "$FAKE_CONTAINERS"
    ;;
  "inspect "*)
    container="$2"
    image=$(awk -F '\t' -v container="$container" '$1 == container {print $2; found=1} END {if (!found) exit 1}' "$FAKE_CONTAINERS")
    printf '%s\n' "$image"
    ;;
  "image inspect")
    ref="$3"
    if [[ "${FAKE_MOVED_REF:-}" == "$ref" && "$*" == *"{{.Id}}"* ]]; then
      printf '%s\n' "$FAKE_MOVED_TO"
      exit 0
    fi
    id=$(image_field "$ref" 1)
    if [[ "$*" == *"{{.Id}}"* ]]; then
      printf '%s\n' "$id"
    elif [[ "$*" == *"{{.Created}}"* ]]; then
      image_field "$ref" 2
    elif [[ "$*" == *".RepoTags"* ]]; then
      tags=$(image_field "$ref" 3)
      [[ -z "$tags" || "$tags" == "-" ]] || tr ',' '\n' <<<"$tags"
    fi
    ;;
  "image ls")
    if [[ " $* " == *" -aq "* ]]; then
      cut -f1 "$FAKE_IMAGES"
      exit 0
    fi
    repository=""
    if [[ "${3:-}" != "--format" && -n "${3:-}" ]]; then
      repository="$3"
    fi
    while IFS=$'\t' read -r id created tags; do
      [[ -n "$id" && -n "$tags" && "$tags" != "-" ]] || continue
      IFS=',' read -ra refs <<<"$tags"
      for ref in "${refs[@]}"; do
        if [[ -n "$repository" ]]; then
          [[ "$ref" == "$repository:"* ]] || continue
          printf '%s\n' "${ref#"$repository:"}"
        else
          printf '%s\n' "$ref"
        fi
      done
    done <"$FAKE_IMAGES"
    ;;
  "image rm")
    reduce_used "${FAKE_IMAGE_RECLAIM_BYTES:-0}"
    ;;
  "builder prune")
    reduce_used "${FAKE_BUILDER_RECLAIM_BYTES:-0}"
    ;;
  "system df")
    echo "TYPE TOTAL ACTIVE SIZE RECLAIMABLE"
    ;;
  *)
    echo "unsupported fake Docker command: $*" >&2
    exit 70
    ;;
esac
EOF

cat >"$tmp_root/fake-df" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
read -r total used <"$FAKE_FILESYSTEM"
available=$((total - used))
usage=$((used * 100 / total))
printf 'Filesystem 1-blocks Used Available Capacity Mounted on\n'
printf 'fake %s %s %s %s%% /var/lib/docker\n' "$total" "$used" "$available" "$usage"
EOF
chmod +x "$tmp_root/fake-docker" "$tmp_root/fake-df"

bash -n "$cleanup"
bash -n "$repo_root/infra/production/install-docker-cleanup.sh"
if systemctl cat docker.service >/dev/null 2>&1 && [[ -x /usr/local/sbin/adalqarau-docker-cleanup ]]; then
  systemd-analyze verify "$service" "$timer"
else
  echo "skipping host-specific systemd verification; installer verifies installed units"
fi

new_case absent-marker
add_image old-id 2020-01-01T00:00:00Z registry/other:old
invoke --execute
assert_status 0
assert_contains "$case_dir/output" "result=skipped reason=deployment-lock-contract-not-ready"
assert_contains "$case_dir/output" "phase=before"
assert_contains "$case_dir/output" "phase=after"
assert_contains "$case_dir/output" "reclaimed_bytes=0"
assert_not_contains "$case_dir/docker.log" "builder prune"
assert_not_contains "$case_dir/docker.log" "image rm"

new_case lock-contention
(
  exec 8>"$case_dir/maintenance.lock"
  flock 8
  touch "$case_dir/lock-held"
  sleep 30
) &
lock_holder=$!
for _ in $(seq 1 100); do
  [[ -f "$case_dir/lock-held" ]] && break
  sleep 0.01
done
invoke --dry-run
assert_status 0
assert_contains "$case_dir/output" "result=skipped reason=maintenance-lock-held"
[[ ! -s "$case_dir/docker.log" ]] || fail "Docker was called while the maintenance lock was held"
kill "$lock_holder" 2>/dev/null || true
wait "$lock_holder" 2>/dev/null || true
lock_holder=""

new_case protected-references
add_image running-id 2020-01-01T00:00:00Z registry/other:running
add_image stopped-id 2020-01-01T00:00:00Z registry/other:stopped
printf 'running-container\trunning-id\nstopped-container\tstopped-id\n' >"$case_dir/containers.tsv"
add_image compose-id 2020-01-01T00:00:00Z registry/other:compose
printf 'services:\n  api:\n    image: registry/other:compose\n' >"$case_dir/compose/docker-compose.yml"
add_image previous-id 2020-01-01T00:00:00Z registry/other:previous-id
add_image previous-ref-id 2020-01-01T00:00:00Z registry/other:previous-ref
add_image rollback-ref-id 2020-01-01T00:00:00Z registry/backend:rollback-deploy
add_image candidate-ref-id 2020-01-01T00:00:00Z registry/backend:candidate
printf '%s\n' previous-id >"$case_dir/infra/previous-image-id"
printf '%s\n' registry/other:previous-ref >"$case_dir/infra/previous-image-ref"
printf '%s\n' registry/backend:rollback-deploy >"$case_dir/infra/rollback-image-ref"
printf '%s\n' registry/backend:candidate >"$case_dir/infra/candidate-image-ref"
add_image keep-id 2020-01-01T00:00:00Z registry/other:keep
printf '# operator protection\n registry/other:keep # retained\n' >"$case_dir/keep"
add_image latest-id 2020-01-01T00:00:00Z registry/other:latest
add_image preview-id 2020-01-01T00:00:00Z registry/backend:preview
add_image rollback-id 2020-01-01T00:00:00Z registry/other:rollback-42
add_image preview-rollback-id 2020-01-01T00:00:00Z registry/other:preview-rollback-42
add_image release-3-id 2020-01-01T00:00:00Z registry/backend:3.0.0
add_image release-2-id 2020-01-01T00:00:00Z registry/backend:2.0.0
add_image release-1-id 2020-01-01T00:00:00Z registry/backend:1.0.0
add_image old-release-id 2020-01-01T00:00:00Z registry/backend:0.9.0
add_image unprotected-id 2020-01-01T00:00:00Z registry/other:unprotected
invoke --force-now FAKE_IMAGE_RECLAIM_BYTES=10
assert_status 0
rm_log="$case_dir/removals"
grep '^image rm' "$case_dir/docker.log" >"$rm_log"
assert_contains "$rm_log" "registry/backend:0.9.0"
assert_contains "$rm_log" "registry/other:unprotected"
for protected_ref in \
  running stopped compose previous-id previous-ref rollback-deploy candidate keep \
  latest preview rollback-42 preview-rollback-42 3.0.0 2.0.0 1.0.0; do
  assert_not_contains "$rm_log" "$protected_ref"
done

new_case moved-tag
add_image old-id 2020-01-01T00:00:00Z registry/other:moved
add_image replacement-id 2999-01-01T00:00:00Z registry/other:replacement
invoke --force-now FAKE_MOVED_REF=registry/other:moved FAKE_MOVED_TO=replacement-id
assert_status 1
assert_contains "$case_dir/output" "action=abort reason=tag-moved"
assert_contains "$case_dir/output" "phase=after"
assert_contains "$case_dir/output" "exit_status=1"
assert_not_contains "$case_dir/docker.log" "image rm"

new_case age-and-watermarks
add_image old-a 2020-01-01T00:00:00Z registry/other:old-a
add_image old-b 2020-01-01T00:00:00Z registry/other:old-b
add_image young 2999-01-01T00:00:00Z registry/other:young
touch "$case_dir/ready"
printf '1000 740\n' >"$case_dir/filesystem"
invoke --execute
assert_status 0
assert_contains "$case_dir/output" "reason=below-high-watermark usage=74%"
assert_not_contains "$case_dir/docker.log" "builder prune"
assert_not_contains "$case_dir/docker.log" "image rm"
: >"$case_dir/docker.log"
printf '1000 800\n' >"$case_dir/filesystem"
invoke --execute FAKE_BUILDER_RECLAIM_BYTES=50 FAKE_IMAGE_RECLAIM_BYTES=100
assert_status 0
assert_contains "$case_dir/output" "candidate_images=2"
assert_contains "$case_dir/output" "result=success before=80% after=65%"
assert_contains "$case_dir/output" "reclaimed_bytes=150"
assert_not_contains "$case_dir/docker.log" "registry/other:young --format {{.Id}}"
[[ $(grep -c '^image rm' "$case_dir/docker.log") -eq 1 ]] || fail "cleanup did not stop at the low watermark"
invoke --force-now AGE_HOURS=71
assert_status 64
assert_contains "$case_dir/output" "unsafe cleanup policy"

for log_file in "$tmp_root"/*/docker.log; do
  if grep -Eq '^(container|volume) |^(system|container|volume) prune|--volumes' "$log_file"; then
    fail "forbidden container or volume mutation in $log_file"
  fi
done
if grep -Eq '"\$DOCKER" (system|container|volume) prune|"\$DOCKER" .*--volumes' "$cleanup"; then
  fail "forbidden Docker prune scope found in cleanup script"
fi

grep -Fq 'AGE_HOURS:-72' "$cleanup"
grep -Fq 'HIGH_WATERMARK:-75' "$cleanup"
grep -Fq 'LOW_WATERMARK:-65' "$cleanup"
grep -Fq 'adalqarau-docker-maintenance.lock' "$cleanup"
grep -Fq 'deployment-lock-contract-not-ready' "$cleanup"
grep -Fq 'reclaimed_bytes=' "$cleanup"
grep -Fq 'logger --tag adalqarau-docker-cleanup' "$cleanup"

workflow="$repo_root/.github/workflows/backend-docker.yml"
[[ $(grep -Fc '${{ inputs.version }}' "$workflow") -eq 2 ]] ||
  fail "workflow version input is interpolated directly into a run script"
grep -Fq 'VERSION: ${{ inputs.version }}' "$workflow"
grep -Fq 'if [[ ! "$VERSION" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]' "$workflow"
grep -Eq "ssh aq .*exec 9>/run/lock/adalqarau-docker-maintenance.lock.*flock -w 1800 9.*profile migrations.*up -d --no-deps --no-build adalqarau" "$repo_root/AGENTS.md"

printf 'production Docker cleanup behavioral tests passed\n'
