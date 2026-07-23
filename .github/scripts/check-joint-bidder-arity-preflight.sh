#!/usr/bin/env bash
set -euo pipefail

result_file=${1:?usage: check-joint-bidder-arity-preflight.sh RESULT_FILE}
if [ ! -f "$result_file" ]; then
  echo "::error::Joint-bidder arity preflight output is missing"
  exit 1
fi
if [ "$(wc -l < "$result_file")" -ne 1 ]; then
  echo "::error::Joint-bidder arity preflight output must contain exactly one row"
  exit 1
fi

IFS='|' read -r pair_only triple_only ambiguous missing active_journals extra < "$result_file"
for value in "$pair_only" "$triple_only" "$ambiguous" "$missing" "$active_journals"; do
  if [[ ! "$value" =~ ^[0-9]+$ ]]; then
    echo "::error::Joint-bidder arity preflight returned a non-numeric count"
    exit 1
  fi
done
if [ -n "${extra:-}" ]; then
  echo "::error::Joint-bidder arity preflight returned an unexpected column"
  exit 1
fi
if [ "$ambiguous" -ne 0 ] || [ "$missing" -ne 0 ] || [ "$active_journals" -ne 0 ]; then
  echo "::error::Joint-bidder arity preflight rejected migration: pair_only=$pair_only triple_only=$triple_only ambiguous=$ambiguous missing=$missing active_journals=$active_journals"
  exit 1
fi

echo "Joint-bidder arity preflight passed: pair_only=$pair_only triple_only=$triple_only ambiguous=0 missing=0 active_journals=0"
