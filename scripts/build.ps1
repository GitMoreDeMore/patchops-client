. "$PSScriptRoot/ensure-path.ps1"
$env:CGO_ENABLED = "1"
wails build -ldflags "-s -w" -trimpath
