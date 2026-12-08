param(
    [string]$Version = "0.1.0",
    [string]$OutputDirectory = ""
)
$ErrorActionPreference = "Stop"
$repo = Split-Path $PSScriptRoot -Parent
Set-Location -LiteralPath $repo
if (-not $OutputDirectory) { $OutputDirectory = Join-Path $repo "dist\AiHub-windows-x64" }
$package = [IO.Path]::GetFullPath($OutputDirectory)
$go = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $go) {
    $portableGo = Join-Path $env:USERPROFILE ".codex\tools\go1.26.8\go\bin\go.exe"
    if (Test-Path -LiteralPath $portableGo) { $go = $portableGo }
}
if (-not $go) { throw "Install Go 1.26.8 or newer and add it to PATH." }
if (-not (Get-Command cargo -ErrorAction SilentlyContinue)) { throw "Install the Rust MSVC toolchain." }
$env:PATH = "$(Split-Path $go);$env:PATH"
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
New-Item -ItemType Directory -Path (Join-Path $package "engines") -Force | Out-Null
& $go run github.com/tc-hib/go-winres@v0.3.3 make --in build/windows/winres.json --arch amd64 --out rsrc --file-version "$Version.0" --product-version "$Version.0"
if ($LASTEXITCODE) { throw "Windows resources failed." }
& $go build -tags "production grpcnotrace" -trimpath -ldflags "-s -w -H windowsgui -X main.version=$Version-aihub" -o (Join-Path $package "AiHub.exe") .
if ($LASTEXITCODE) { throw "Desktop build failed." }
& $go build -tags "nogui grpcnotrace" -trimpath -ldflags "-s -w -X main.version=$Version-aihub" -o (Join-Path $package "AiHub-cli.exe") .
if ($LASTEXITCODE) { throw "CLI build failed." }
cargo build --manifest-path engines/cursor/Cargo.toml --release -p cursor-server --bin aihub-cursor
if ($LASTEXITCODE) { throw "Cursor engine build failed." }
$cargoOutput = if ($env:CARGO_TARGET_DIR) { $env:CARGO_TARGET_DIR } else { Join-Path $repo "engines\cursor\target" }
Copy-Item -LiteralPath (Join-Path $cargoOutput "release\aihub-cursor.exe") -Destination (Join-Path $package "engines\aihub-cursor.exe") -Force
foreach ($name in @("README.md", "LICENSE", "THIRD_PARTY_NOTICES")) {
    Copy-Item -LiteralPath (Join-Path $repo $name) -Destination $package -Force
}
Copy-Item -LiteralPath (Join-Path $repo "engines\cursor\LICENSE") -Destination (Join-Path $package "engines\LICENSE-Cursor-BYOK") -Force
Copy-Item -LiteralPath (Join-Path $repo "scripts\Install-AiHub.ps1") -Destination $package -Force
Copy-Item -LiteralPath (Join-Path $repo "scripts\Install-AiHub.cmd") -Destination $package -Force
Get-ChildItem -LiteralPath $package -File -Recurse | Where-Object Name -ne "SHA256SUMS.txt" | ForEach-Object {
    $relative = $_.FullName.Substring($package.Length + 1).Replace("\", "/")
    "$((Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant())  $relative"
} | Set-Content -LiteralPath (Join-Path $package "SHA256SUMS.txt") -Encoding utf8
$zip = Join-Path (Split-Path $package -Parent) "AiHub-$Version-windows-x64.zip"
Compress-Archive -LiteralPath $package -DestinationPath $zip -Force
Write-Output "Package: $package"
Write-Output "Archive: $zip"
