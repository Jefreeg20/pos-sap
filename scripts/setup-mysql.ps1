# Configura la base de datos pos_sap en MySQL local
# Uso: .\scripts\setup-mysql.ps1 -RootPassword "tu_password"

param(
  [string]$RootPassword = "root",
  [string]$HostName = "127.0.0.1",
  [string]$Port = "3306",
  [string]$MysqlExe = "mysql"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)

Write-Host "Importando schema..."
& $MysqlExe -h $HostName -P $Port -u root "-p$RootPassword" -e "SOURCE $($root)\database\schema.sql"
Write-Host "Importando seed..."
& $MysqlExe -h $HostName -P $Port -u root "-p$RootPassword" -e "SOURCE $($root)\database\seed.sql"
Write-Host "Listo. BD pos_sap creada."
