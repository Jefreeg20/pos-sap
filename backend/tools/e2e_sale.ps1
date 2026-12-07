$ErrorActionPreference = "Stop"
$base = "http://localhost:8090/api"

function Invoke-Api($method, $path, $body, $token) {
  $headers = @{ "Content-Type" = "application/json" }
  if ($token) { $headers["Authorization"] = "Bearer $token" }
  $params = @{ Uri = "$base$path"; Method = $method; Headers = $headers }
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 8) }
  return Invoke-RestMethod @params
}

$login = Invoke-Api POST "/auth/login" @{ username = "admin"; password = "pos123" } $null
$token = $login.token
Write-Host "LOGIN ok"

$session = $null
try { $session = Invoke-Api GET "/cash/current" $null $token } catch { $session = $null }
if (-not $session -or -not $session.id) {
  $regs = Invoke-Api GET "/registers" $null $token
  $regId = $regs[0].id
  $session = Invoke-Api POST "/cash/open" @{ registerId = $regId; openingAmount = 10000 } $token
  Write-Host "CASH open $($session.id)"
} else {
  Write-Host "CASH already open $($session.id)"
}

$customers = Invoke-Api GET "/customers" $null $token
$cust = $null
foreach ($code in @("C20000","C000001","C23900")) {
  $cust = $customers | Where-Object { $_.cardCode -eq $code } | Select-Object -First 1
  if ($cust) { break }
}
if (-not $cust) { $cust = $customers | Select-Object -First 1 }
Write-Host "CUSTOMER $($cust.cardCode) id=$($cust.id) $($cust.cardName)"

$products = Invoke-Api GET "/products?warehouseId=1" $null $token
# Evitar artículos con serie/lote (A00006+ fallan en SL)
$prod = $null
foreach ($sku in @("A00001","A00002","A00003","A00004","A00005")) {
  $prod = $products | Where-Object { $_.sku -eq $sku -and $_.stock -gt 0 } | Select-Object -First 1
  if ($prod) { break }
}
if (-not $prod) { $prod = $products | Where-Object { $_.sku -like "A0000*" -and $_.stock -gt 0 } | Select-Object -First 1 }
Write-Host "PRODUCT $($prod.sku) id=$($prod.id) price=$($prod.unitPrice) stock=$($prod.stock)"

$unit = 1500.0
# tax_rate del producto se aplica si taxRate=0 en el request → sobrar efectivo
$approxTotal = $unit * 1.19
$payload = @{
  customerId = $cust.id
  warehouseId = 1
  cashSessionId = $session.id
  remarks = "E2E cobro CLP"
  lines = @(@{
    productId = $prod.id
    quantity = 1
    unitPrice = $unit
    taxRate = 0
    discountPct = 0
  })
  payment = @{
    paymentMethod = "cash"
    receivedAmount = $approxTotal + 1000
    reference = "E2E"
  }
}

$sale = Invoke-Api POST "/invoices" $payload $token
Write-Host "INVOICE local $($sale.document.docNumber) id=$($sale.document.id) total=$($sale.document.total)"
Write-Host "PAYMENT local $($sale.payment.paymentNumber) id=$($sale.payment.id)"

Start-Sleep -Seconds 8

$doc = Invoke-Api GET "/documents/$($sale.document.id)" $null $token
Write-Host "DOC sync status=$($doc.sapSyncStatus) entry=$($doc.sapDocEntry) num=$($doc.sapDocNum)"

$logs = Invoke-Api GET "/b1/logs" $null $token
$logs | Select-Object -First 8 | ForEach-Object { Write-Host "LOG $($_.action) ok=$($_.ok) $($_.message)" }
