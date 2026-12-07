# Empaqueta frontend en backend/webapp y hace cf push
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not (Get-Command cf -ErrorAction SilentlyContinue)) {
    Write-Error "Cloud Foundry CLI (cf) no está instalado. Instala con: winget install CloudFoundry.CLI.v8"
}

$target = Join-Path $root "backend\webapp"
$source = Join-Path $root "frontend\webapp"
if (-not (Test-Path (Join-Path $source "index.html"))) {
    Write-Error "No se encontró frontend/webapp/index.html"
}

Write-Host "Copiando frontend -> backend/webapp ..."
if (Test-Path $target) { Remove-Item -Recurse -Force $target }
Copy-Item -Recurse -Force $source $target

Write-Host "cf target:"
cf target
if ($LASTEXITCODE -ne 0) {
    Write-Error "No hay sesión CF. Ejecuta: cf login -a <API_URL>"
}

Write-Host "Publicando pos-sap ..."
cf push -f (Join-Path $root "manifest.yml")
if ($LASTEXITCODE -ne 0) {
    Write-Error "cf push falló"
}

Write-Host "Listo. Rutas:"
cf app pos-sap
