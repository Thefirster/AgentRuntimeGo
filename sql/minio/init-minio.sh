#!/usr/bin/env sh
set -eu

: "${MINIO_ACCESS_KEY:?MINIO_ACCESS_KEY is required}"
: "${MINIO_SECRET_KEY:?MINIO_SECRET_KEY is required}"

MINIO_ALIAS="${MINIO_ALIAS:-llm-runtime}"
MINIO_ENDPOINT="${MINIO_ENDPOINT:-http://127.0.0.1:9000}"

if ! command -v mc >/dev/null 2>&1; then
    echo "MinIO Client 'mc' was not found in PATH." >&2
    exit 1
fi

mc --quiet alias set \
    "$MINIO_ALIAS" \
    "$MINIO_ENDPOINT" \
    "$MINIO_ACCESS_KEY" \
    "$MINIO_SECRET_KEY"

ensure_bucket() {
    bucket_path="$1"

    if mc stat "$bucket_path" >/dev/null 2>&1; then
        echo "Bucket already exists: $bucket_path"
    else
        # Object locking protects immutable package and component objects.
        mc mb --with-lock "$bucket_path"
    fi

    mc version enable "$bucket_path"
    mc anonymous set none "$bucket_path"
}

ensure_bucket "$MINIO_ALIAS/llm-runtime-capabilities"
ensure_bucket "$MINIO_ALIAS/llm-runtime-agui"

echo "MinIO buckets initialized successfully."
echo "Endpoint: $MINIO_ENDPOINT"
echo "Alias:    $MINIO_ALIAS"
