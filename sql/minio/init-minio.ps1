[CmdletBinding()]
param(
    [string]$Alias = $(
        if ([string]::IsNullOrWhiteSpace($env:MINIO_ALIAS)) {
            "llm-runtime"
        } else {
            $env:MINIO_ALIAS
        }
    ),
    [string]$Endpoint = $(
        if ([string]::IsNullOrWhiteSpace($env:MINIO_ENDPOINT)) {
            "http://127.0.0.1:9000"
        } else {
            $env:MINIO_ENDPOINT
        }
    ),
    [string[]]$Buckets = @(
        "llm-runtime-capabilities",
        "llm-runtime-agui"
    )
)

$ErrorActionPreference = "Stop"

if (-not (Get-Command "mc" -ErrorAction SilentlyContinue)) {
    throw "MinIO Client 'mc' was not found in PATH."
}

if ([string]::IsNullOrWhiteSpace($env:MINIO_ACCESS_KEY)) {
    throw "MINIO_ACCESS_KEY is required."
}

if ([string]::IsNullOrWhiteSpace($env:MINIO_SECRET_KEY)) {
    throw "MINIO_SECRET_KEY is required."
}

& mc --quiet alias set `
    $Alias `
    $Endpoint `
    $env:MINIO_ACCESS_KEY `
    $env:MINIO_SECRET_KEY

if ($LASTEXITCODE -ne 0) {
    throw "Failed to configure MinIO alias '$Alias'."
}

foreach ($bucket in $Buckets) {
    $bucketPath = "$Alias/$bucket"

    & mc stat $bucketPath *> $null
    if ($LASTEXITCODE -ne 0) {
        # New buckets use object locking to reduce the chance of immutable
        # package objects being overwritten or deleted.
        & mc mb --with-lock $bucketPath
        if ($LASTEXITCODE -ne 0) {
            throw "Failed to create bucket '$bucketPath'."
        }
    } else {
        Write-Host "Bucket already exists: $bucketPath"
    }

    & mc version enable $bucketPath
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to enable versioning for '$bucketPath'."
    }

    & mc anonymous set none $bucketPath
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to disable anonymous access for '$bucketPath'."
    }
}

Write-Host "MinIO buckets initialized successfully."
Write-Host "Endpoint: $Endpoint"
Write-Host "Alias:    $Alias"
