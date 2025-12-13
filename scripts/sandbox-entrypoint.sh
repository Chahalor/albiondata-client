#!/bin/sh
set -eu

mode="${APP_MODE:-ingest}"
out_dir="${INGEST_OUT_DIR:-/data}"

run_importer() {
  dsn="${IMPORT_DSN:-}"
  if [ -z "$dsn" ]; then
    echo "IMPORT_DSN environment variable must be set for importer mode" >&2
    exit 1
  fi

  interval="${IMPORT_INTERVAL:-0}"
  cmd="/usr/local/bin/importer --dir ${out_dir} --dsn ${dsn}"

  if [ "$interval" -le 0 ] 2>/dev/null; then
    exec /bin/sh -c "$cmd"
  fi

  while true; do
    /bin/sh -c "$cmd" || echo "importer run failed" >&2
    sleep "$interval"
  done
}

case "$mode" in
  ingest)
    exec /usr/local/bin/ingest-server --port "${INGEST_PORT:-8080}" --out "${out_dir}"
    ;;
  importer)
    run_importer
    ;;
  *)
    exec "$@"
    ;;
esac
