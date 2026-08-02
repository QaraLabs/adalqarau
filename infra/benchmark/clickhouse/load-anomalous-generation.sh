#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: $0 load GENERATION_ID SOURCE.csv MANIFEST.json | validate GENERATION_ID MANIFEST.json" >&2
  exit 2
}

[[ $# -ge 1 ]] || usage
command=$1
shift
umask 077

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
clickhouse_client=${CLICKHOUSE_CLIENT:-clickhouse-client}
clickhouse_args=(--host "${CLICKHOUSE_HOST:-127.0.0.1}" --port "${CLICKHOUSE_PORT:-9000}")
database=${GENERATION_DATABASE:-adalqarau_benchmark}
[[ $database =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || {
  echo "invalid ClickHouse database name" >&2
  exit 2
}
module=anomalous_prices
table=anomalous_prices_generations
header='id,contract_id,contract_plan_id,year,month,region_id,customer_bin,supplier_bin,customer_name,supplier_name,trade_method_name,ref_enstru_code,ref_enstru_name,ref_units_code,actual_price,compared_price,enstru_median_price,enstru_deviation_pct,goszakup_median_price,goszakup_deviation_pct,compared_unit_code,compared_to_source,compared_to'
input_structure='id Int64, contract_id Int64, contract_plan_id Int64, year Int32, month UInt8, region_id Int32, customer_bin String, supplier_bin String, customer_name String, supplier_name String, trade_method_name String, ref_enstru_code String, ref_enstru_name Nullable(String), ref_units_code String, actual_price Decimal(38, 9), compared_price Nullable(Decimal(38, 9)), enstru_median_price Nullable(Decimal(38, 9)), enstru_deviation_pct Nullable(Decimal(38, 9)), goszakup_median_price Nullable(Decimal(38, 9)), goszakup_deviation_pct Nullable(Decimal(38, 9)), compared_unit_code String, compared_to_source Nullable(String), compared_to Nullable(String)'
row_hash="cityHash64(tuple(id, contract_id, contract_plan_id, year, month, region_id, customer_bin, supplier_bin, customer_name, supplier_name, trade_method_name, ref_enstru_code, ref_enstru_name, ref_units_code, actual_price, compared_price, enstru_median_price, enstru_deviation_pct, goszakup_median_price, goszakup_deviation_pct, compared_unit_code, compared_to_source, compared_to))"
hash_expression="lower(hex(SHA256(concat(toString(count()), ':', toString(sum($row_hash)), ':', toString(groupBitXor($row_hash)), ':', toString(min(id)), ':', toString(max(id))))))"

ch() {
  "$clickhouse_client" "${clickhouse_args[@]}" --database "$database" --format TabSeparatedRaw --query "$1" </dev/null
}

validate_generation_id() {
  [[ $1 =~ ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89aAbB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$ ]] || {
    echo "invalid generation UUID: $1" >&2
    exit 2
  }
}

create_schema() {
  "$clickhouse_client" "${clickhouse_args[@]}" --query "CREATE DATABASE IF NOT EXISTS \`$database\`"
  "$clickhouse_client" "${clickhouse_args[@]}" --database "$database" --multiquery <"$script_dir/generation.sql"
}

materialize_projection() {
  local base_rows projection_rows
  base_rows=$(ch "SELECT coalesce(sum(rows), 0) FROM system.parts WHERE database = currentDatabase() AND table = '$table' AND active")
  projection_rows=$(ch "SELECT coalesce(sum(rows), 0) FROM system.projection_parts WHERE database = currentDatabase() AND table = '$table' AND name = 'anomalous_prices_by_deviation' AND active")
  if [[ $base_rows -ne $projection_rows ]]; then
    ch "ALTER TABLE $table MATERIALIZE PROJECTION anomalous_prices_by_deviation SETTINGS mutations_sync = 2"
  fi
}

partition_stats() {
  local source_table=$1 generation_id=$2 year=$3
  ch "SELECT count(), $hash_expression FROM $source_table WHERE generation_id = toUUID('$generation_id') AND year = $year"
}

metadata() {
  local generation_id=$1 year=$2
  ch "SELECT row_count, content_hash, source_sha256 FROM generation_partitions FINAL WHERE module = '$module' AND generation_id = toUUID('$generation_id') AND table_name = '$table' AND partition_key = '$year'"
}

validate_partition() {
  local generation_id=$1 year=$2 expected_count=$3 expected_hash=$4 expected_source_hash=$5 actual meta data_source
  actual=$(partition_stats "$table" "$generation_id" "$year")
  [[ $actual == "$expected_count"$'\t'"$expected_hash" ]] || {
    echo "generation $generation_id/$year data validation failed: expected $expected_count/$expected_hash, got $actual" >&2
    return 1
  }
  data_source=$(ch "SELECT uniqExact(source_sha256), any(source_sha256) FROM $table WHERE generation_id = toUUID('$generation_id') AND year = $year")
  [[ $data_source == "1"$'\t'"$expected_source_hash" ]] || {
    echo "generation $generation_id/$year source identity validation failed" >&2
    return 1
  }
  meta=$(metadata "$generation_id" "$year")
  [[ $meta == "$expected_count"$'\t'"$expected_hash"$'\t'"$expected_source_hash" ]] || {
    echo "generation $generation_id/$year metadata validation failed" >&2
    return 1
  }
}

write_manifest() {
  local generation_id=$1 partitions=$2 destination=$3 total_rows=0 first=true
  printf '{"generation_id":"%s","module":"%s","table_name":"%s","partitions":[' "$generation_id" "$module" "$table" >"$destination"
  while IFS=$'\t' read -r year row_count content_hash source_hash; do
    [[ $first == true ]] || printf ',' >>"$destination"
    printf '{"partition_key":"%s","row_count":%s,"content_hash":"%s","source_sha256":"%s"}' "$year" "$row_count" "$content_hash" "$source_hash" >>"$destination"
    total_rows=$((total_rows + row_count))
    first=false
  done <"$partitions"
  printf '],"total_rows":%s}\n' "$total_rows" >>"$destination"
}

case "$command" in
  load)
    [[ $# -eq 3 ]] || usage
    generation_id=${1,,}
    source_csv=$(realpath "$2")
    output_manifest=$3
    validate_generation_id "$generation_id"
    [[ -f $source_csv && ! -L $source_csv ]] || {
      echo "source must be a regular non-symlink file" >&2
      exit 1
    }
    [[ $(head -n 1 "$source_csv" | tr -d '\r') == "$header" ]] || {
      echo "unexpected anomalous prices CSV header" >&2
      exit 1
    }

    create_schema
    lock_dir=${GENERATION_LOCK_DIR:-${TMPDIR:-/tmp}/adalqarau-generation-locks}
    lock_timeout=${GENERATION_LOCK_TIMEOUT_SECONDS:-300}
    fail_after=${GENERATION_FAIL_AFTER_PARTITIONS:-0}
    [[ $lock_timeout =~ ^[1-9][0-9]*$ && $fail_after =~ ^[0-9]+$ ]] || {
      echo "generation lock timeout must be positive and failpoint non-negative" >&2
      exit 2
    }
    install -d -m 0700 "$lock_dir"
    exec 9>"$lock_dir/$database-$module.lock"
    flock -w "$lock_timeout" 9
    materialize_projection

    source_hash=$(sha256sum "$source_csv" | cut -d' ' -f1)
    conflicting_sources=$(ch "SELECT count() FROM generation_partitions FINAL WHERE module = '$module' AND generation_id = toUUID('$generation_id') AND source_sha256 != '$source_hash'")
    [[ $conflicting_sources -eq 0 ]] || {
      echo "generation $generation_id already belongs to a different source" >&2
      exit 1
    }
    conflicting_data_sources=$(ch "SELECT count() FROM $table WHERE generation_id = toUUID('$generation_id') AND source_sha256 != '$source_hash'")
    [[ $conflicting_data_sources -eq 0 ]] || {
      echo "generation $generation_id data already belongs to a different source" >&2
      exit 1
    }

    suffix=${generation_id//-/}
    staging="anomalous_prices_loading_$suffix"
    ch "CREATE TABLE IF NOT EXISTS $staging AS $table"
    ch "TRUNCATE TABLE $staging"
    partition_manifest=$(mktemp)
    split_parent=${GENERATION_WORK_DIR:-$(dirname "$source_csv")}
    install -d -m 0700 "$split_parent"
    split_dir=$(mktemp -d "$split_parent/.generation-split.XXXXXX")
    trap 'rm -f "${partition_manifest:-}" "${manifest_tmp:-}" "${manifest_partitions:-}"; rm -rf "${split_dir:-}"' EXIT
    awk -F, -v split_dir="$split_dir" '
      NR == 1 { header = $0; next }
      $1 !~ /^[1-9][0-9]*$/ || $4 !~ /^[0-9]{4}$/ { print "invalid or multiline CSV row at line " NR > "/dev/stderr"; exit 2 }
      year != "" && ($4 + 0) < (year + 0) { print "source CSV is not ordered by year" > "/dev/stderr"; exit 2 }
      $4 == year && ($1 + 0) <= (last_id + 0) { print "source IDs are not strictly ordered within year" > "/dev/stderr"; exit 2 }
      $4 != year { year = $4; last_id = 0; output = split_dir "/" year ".csv"; print header > output }
      { print $0 > output; last_id = $1 }
    ' "$source_csv"

    moved=0
    shopt -s nullglob
    year_files=("$split_dir"/*.csv)
    [[ ${#year_files[@]} -gt 0 ]] || {
      echo "empty generations are not publishable" >&2
      exit 1
    }
    existing_metadata_count=$(ch "SELECT count() FROM generation_partitions FINAL WHERE module = '$module' AND generation_id = toUUID('$generation_id') AND table_name = '$table'")
    existing_partition_count=$(ch "SELECT uniqExact(year) FROM $table WHERE generation_id = toUUID('$generation_id')")
    if [[ $existing_metadata_count -eq ${#year_files[@]} && $existing_partition_count -eq ${#year_files[@]} ]]; then
      manifest_partitions=$(mktemp)
      for year_file in "${year_files[@]}"; do
        year=${year_file##*/}
        year=${year%.csv}
        expected_count=$(($(wc -l <"$year_file") - 1))
        existing_meta=$(metadata "$generation_id" "$year")
        IFS=$'\t' read -r metadata_count expected_hash metadata_source <<<"$existing_meta"
        [[ $metadata_count -eq $expected_count && $metadata_source == "$source_hash" ]] || {
          echo "generation $generation_id/$year source partition does not match metadata" >&2
          exit 1
        }
        validate_partition "$generation_id" "$year" "$expected_count" "$expected_hash" "$source_hash"
        printf '%s\t%s\t%s\t%s\n' "$year" "$expected_count" "$expected_hash" "$source_hash" >>"$manifest_partitions"
      done
      manifest_dir=$(dirname "$output_manifest")
      install -d -m 0700 "$manifest_dir"
      manifest_tmp=$(mktemp "$manifest_dir/.generation-manifest.XXXXXX")
      write_manifest "$generation_id" "$manifest_partitions" "$manifest_tmp"
      chmod 0600 "$manifest_tmp"
      mv "$manifest_tmp" "$output_manifest"
      total_rows=$(awk -F '\t' '{ total += $2 } END { print total + 0 }' "$manifest_partitions")
      ch "DROP TABLE IF EXISTS $staging"
      printf 'generation ready\t%s\t%s\t%s\n' "$generation_id" "$total_rows" "$(sha256sum "$output_manifest" | cut -d' ' -f1)"
      exit 0
    fi
    for year_file in "${year_files[@]}"; do
      year=${year_file##*/}
      year=${year%.csv}
      "$clickhouse_client" "${clickhouse_args[@]}" --database "$database" \
        --query "INSERT INTO $staging (generation_id, source_sha256, id, contract_id, contract_plan_id, year, month, region_id, customer_bin, supplier_bin, customer_name, supplier_name, trade_method_name, ref_enstru_code, ref_enstru_name, ref_units_code, actual_price, compared_price, enstru_median_price, enstru_deviation_pct, goszakup_median_price, goszakup_deviation_pct, compared_unit_code, compared_to_source, compared_to) SELECT toUUID('$generation_id'), '$source_hash', * FROM input('$input_structure') SETTINGS max_threads = 1, max_insert_threads = 1, max_insert_block_size = 100000, min_insert_block_size_rows = 0, min_insert_block_size_bytes = 0 FORMAT CSVWithNames" <"$year_file"
      valid_rows=$(ch "SELECT countIf(year != $year OR month > 12) = 0 FROM $staging WHERE generation_id = toUUID('$generation_id') AND year = $year")
      [[ $valid_rows -eq 1 ]] || {
        echo "generation contains duplicate IDs or invalid id/year/month values" >&2
        exit 1
      }
      staged=$(partition_stats "$staging" "$generation_id" "$year")
      expected_count=${staged%%$'\t'*}
      expected_hash=${staged#*$'\t'}
      printf '%s\t%s\t%s\n' "$year" "$expected_count" "$expected_hash" >>"$partition_manifest"
      loaded=$(partition_stats "$table" "$generation_id" "$year")
      if [[ $loaded == "0"$'\t'* ]]; then
        ch "ALTER TABLE $staging MOVE PARTITION tuple(toUUID('$generation_id'), toInt32($year)) TO TABLE $table"
        moved=$((moved + 1))
      elif [[ $loaded == "$expected_count"$'\t'"$expected_hash" ]]; then
        ch "ALTER TABLE $staging DROP PARTITION tuple(toUUID('$generation_id'), toInt32($year))"
      else
        echo "immutable generation $generation_id/$year already contains different data" >&2
        exit 1
      fi

      if [[ $fail_after -gt 0 && $fail_after -eq $moved ]]; then
        echo "injected failure after atomic partition move" >&2
        exit 99
      fi

      existing_meta=$(metadata "$generation_id" "$year")
      if [[ -z $existing_meta ]]; then
        ch "INSERT INTO generation_partitions VALUES (toUUID('$generation_id'), '$module', '$table', '$year', $expected_count, '$expected_hash', '$source_hash', now64(6))"
      fi
      validate_partition "$generation_id" "$year" "$expected_count" "$expected_hash" "$source_hash"
    done

    expected_partitions=$(wc -l <"$partition_manifest")
    actual_partitions=$(ch "SELECT uniqExact(year) FROM $table WHERE generation_id = toUUID('$generation_id')")
    [[ $actual_partitions -eq $expected_partitions ]] || {
      echo "generation has partitions outside its source manifest" >&2
      exit 1
    }

    manifest_dir=$(dirname "$output_manifest")
    install -d -m 0700 "$manifest_dir"
    manifest_tmp=$(mktemp "$manifest_dir/.generation-manifest.XXXXXX")
    manifest_partitions=$(mktemp)
    while IFS=$'\t' read -r year expected_count expected_hash; do
      printf '%s\t%s\t%s\t%s\n' "$year" "$expected_count" "$expected_hash" "$source_hash"
    done <"$partition_manifest" >"$manifest_partitions"
    write_manifest "$generation_id" "$manifest_partitions" "$manifest_tmp"
    chmod 0600 "$manifest_tmp"
    mv "$manifest_tmp" "$output_manifest"
    ch "DROP TABLE IF EXISTS $staging"
    total_rows=$(awk -F '\t' '{ total += $2 } END { print total + 0 }' "$manifest_partitions")
    rm -f "$manifest_partitions"
    printf 'generation ready\t%s\t%s\t%s\n' "$generation_id" "$total_rows" "$(sha256sum "$output_manifest" | cut -d' ' -f1)"
    ;;
  validate)
    [[ $# -eq 2 ]] || usage
    generation_id=${1,,}
    manifest=$2
    validate_generation_id "$generation_id"
    [[ -f $manifest && ! -L $manifest ]] || {
      echo "manifest must be a regular non-symlink file" >&2
      exit 1
    }
    create_schema
    expected_manifest=$(mktemp)
    expected_partitions=$(mktemp)
    trap 'rm -f "${expected_manifest:-}" "${expected_partitions:-}"' EXIT
    live_partitions=$(mktemp)
    trap 'rm -f "${expected_manifest:-}" "${expected_partitions:-}" "${live_partitions:-}"' EXIT
    ch "SELECT year, count(), $hash_expression FROM $table WHERE generation_id = toUUID('$generation_id') GROUP BY year ORDER BY year" >"$live_partitions"
    partition_count=0
    while IFS=$'\t' read -r year expected_count expected_hash; do
      source_hash=$(metadata "$generation_id" "$year")
      source_hash=${source_hash##*$'\t'}
      [[ $year =~ ^[0-9]{4}$ && $expected_count =~ ^[1-9][0-9]*$ && $expected_hash =~ ^[0-9a-f]{64}$ && $source_hash =~ ^[0-9a-f]{64}$ ]] || {
        echo "invalid generation partition values" >&2
        exit 1
      }
      validate_partition "$generation_id" "$year" "$expected_count" "$expected_hash" "$source_hash"
      printf '%s\t%s\t%s\t%s\n' "$year" "$expected_count" "$expected_hash" "$source_hash" >>"$expected_partitions"
      partition_count=$((partition_count + 1))
    done <"$live_partitions"
    [[ $partition_count -gt 0 ]] || {
      echo "generation manifest contains no partitions" >&2
      exit 1
    }
    write_manifest "$generation_id" "$expected_partitions" "$expected_manifest"
    if ! cmp "$expected_manifest" "$manifest"; then
      echo "generation manifest does not match validated ClickHouse partitions" >&2
      exit 1
    fi
    printf 'generation valid\t%s\t%s\n' "$generation_id" "$(sha256sum "$manifest" | cut -d' ' -f1)"
    ;;
  *) usage ;;
esac
