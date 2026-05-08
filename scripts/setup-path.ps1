Write-Host ""
Write-Host "Run these in an ADMIN PowerShell to permanently fix PATH:" -ForegroundColor Yellow
Write-Host ""
Write-Host '  $p = [Environment]::GetEnvironmentVariable("Path", "Machine")'
Write-Host '  $p += ";C:\Program Files\Go\bin;$env:USERPROFILE\go\bin"'
Write-Host '  [Environment]::SetEnvironmentVariable("Path", $p, "Machine")'
Write-Host ""
Write-Host "Then reopen your terminal." -ForegroundColor Yellow
