param([string]$Destination = (Join-Path $env:LOCALAPPDATA "Programs\AiHub"))
$ErrorActionPreference = "Stop"
$source = [IO.Path]::GetFullPath($PSScriptRoot)
$target = [IO.Path]::GetFullPath($Destination)
$app = Join-Path $target "AiHub.exe"
if (Get-Process -Name AiHub -ErrorAction SilentlyContinue) {
    throw "Please quit AiHub from its tray menu before installing."
}
if ($source -ne $target) {
    New-Item -ItemType Directory -Path $target -Force | Out-Null
    foreach ($item in Get-ChildItem -LiteralPath $source) {
        Copy-Item -LiteralPath $item.FullName -Destination $target -Force -Recurse
    }
}
if (-not (Test-Path -LiteralPath $app)) { throw "AiHub.exe is missing. Extract the complete package first." }
Start-Process -FilePath $app -WorkingDirectory $target
Write-Output "AiHub installed: $app"
Write-Output "The desktop app creates its own Start menu entry on first launch."
