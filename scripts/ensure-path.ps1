# Ensures Go, Wails, and MinGW (gcc) are on PATH for the current session.
$goPath = "C:\Program Files\Go\bin"
$wailsPath = "$env:USERPROFILE\go\bin"
$mingwPath = "C:\ProgramData\mingw64\mingw64\bin"
$mingwPathAlt = "C:\ProgramData\chocolatey\lib\mingw\tools\install\mingw64\bin"

if (-not ($env:Path.Contains($goPath))) {
    $env:Path += ";$goPath"
}
if (-not ($env:Path.Contains($wailsPath))) {
    $env:Path += ";$wailsPath"
}
if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
    if (Test-Path $mingwPath) {
        $env:Path += ";$mingwPath"
    } elseif (Test-Path $mingwPathAlt) {
        $env:Path += ";$mingwPathAlt"
    }
}
