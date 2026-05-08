$goPath = "C:\Program Files\Go\bin"
$wailsPath = "$env:USERPROFILE\go\bin"

if (-not ($env:Path -split ";" | Where-Object { $_ -eq $goPath })) {
    $env:Path += ";$goPath"
    Write-Host "Added $goPath to session PATH"
}
if (-not ($env:Path -split ";" | Where-Object { $_ -eq $wailsPath })) {
    $env:Path += ";$wailsPath"
    Write-Host "Added $wailsPath to session PATH"
}

go version
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Go not found. Install via: choco install golang -y" -ForegroundColor Red
    exit 1
}

if (-not (Get-Command wails -ErrorAction SilentlyContinue)) {
    Write-Host "Installing Wails CLI..."
    go install github.com/wailsapp/wails/v2/cmd/wails@latest
}

wails doctor
