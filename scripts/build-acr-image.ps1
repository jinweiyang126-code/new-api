# Safe production image build: real frontend + linux binary + Dockerfile.runtime.
#
# Usage:
#   powershell -File scripts/build-acr-image.ps1
#   powershell -File scripts/build-acr-image.ps1 -Registry <host> -Repository <ns/repo>
#
# Defaults (Singapore enterprise ACR used by HA / ECS):
#   Registry   = new-api-acr-registry.ap-southeast-1.cr.aliyuncs.com
#   Repository = new-api/new-api
#
# Override without editing this file:
#   -Registry / -Repository / -Tag parameters, or
#   env ACR_REGISTRY / ACR_REPOSITORY / ACR_TAG
#
# Examples:
#   # personal ACR
#   powershell -File scripts/build-acr-image.ps1 `
#     -Registry crpi-xxxx.ap-southeast-1.personal.cr.aliyuncs.com `
#     -Repository new-api-acr/new-api-acr
#
#   # env
#   $env:ACR_REGISTRY='...'; $env:ACR_REPOSITORY='ns/repo'
#   powershell -File scripts/build-acr-image.ps1
#
param(
  [string]$Registry = $(if ($env:ACR_REGISTRY) { $env:ACR_REGISTRY } else { 'new-api-acr-registry.ap-southeast-1.cr.aliyuncs.com' }),
  [string]$Repository = $(if ($env:ACR_REPOSITORY) { $env:ACR_REPOSITORY } else { 'new-api/new-api' }),
  [string]$Tag = $(if ($env:ACR_TAG) { $env:ACR_TAG } else { Get-Date -Format 'yyyy-MM-dd-HHmm' }),
  [switch]$SkipFrontend
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not $SkipFrontend) {
  Write-Host "Building frontend..."
  Push-Location (Join-Path $root 'web')
  $env:DISABLE_ESLINT_PLUGIN = 'true'
  if (Get-Command bun -ErrorAction SilentlyContinue) {
    bun run build
  } else {
    npm run build
  }
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  Pop-Location
}

& "$PSScriptRoot\guard-web-dist.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:Path = "D:\tools\go\bin;" + $env:Path
if (Test-Path 'D:\tools\go') { $env:GOROOT = 'D:\tools\go' }
$env:GOPROXY = 'https://goproxy.cn,direct'
$env:CGO_ENABLED = '0'
$env:GOWORK = 'off'
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
$env:GOEXPERIMENT = 'greenteagc'

$ver = (git describe --tags --always).Trim()
Set-Content -Path (Join-Path $root 'VERSION') -Value $ver -NoNewline
Write-Host "go build linux/amd64 VERSION=$ver"
go build -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$ver'" -o new-api-linux .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# Re-check after go build in case something mutated dist mid-flight
& "$PSScriptRoot\guard-web-dist.ps1"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:DOCKER_BUILDKIT = '1'
# Public endpoint for local build/push; ECS pulls via *-vpc.* in compose.
# Use ${} so PowerShell does not treat ":$Tag" as a drive-qualified variable.
$IMAGE = "${Registry}/${Repository}:${Tag}"
$LATEST = "${Registry}/${Repository}:latest"
Write-Host "docker build $IMAGE"
Write-Host "  (also tag) $LATEST"
docker build -f Dockerfile.runtime -t $IMAGE -t $LATEST .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "OK TAG=$Tag"
Write-Host "  $IMAGE"
Write-Host "  $LATEST"
Write-Host "Push (manual):"
Write-Host "  docker push $IMAGE"
Write-Host "  docker push $LATEST"
exit 0
