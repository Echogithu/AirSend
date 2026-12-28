param([switch]$Package, [switch]$Installer, [switch]$Sandbox, [string]$ISCC = "iscc.exe", [string]$OutputDir = 'dist')

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2.0
Set-Location -LiteralPath $PSScriptRoot
if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') {
    throw 'AirSend requires GOOS=windows and GOARCH=amd64.'
}
# Keep this script ASCII-only. Windows PowerShell 5.1 reads BOM-less files in the local code page.
$appName = ([string][char]0x8f7b) + [char]0x9001 + ' AirSend.exe'
$out = [IO.Directory]::CreateDirectory($ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDir)).FullName
$version = [regex]::Match((Get-Content settings.go -Raw -Encoding UTF8),'const version = "([^"]+)"').Groups[1].Value
$numeric = ($version -split '-')[0]
$latest = [regex]::Match((Get-Content CHANGELOG.md -Raw -Encoding UTF8),'(?m)^## (\S+)').Groups[1].Value
if (!$version -or $latest -ne $version -or $numeric -notmatch '^\d+\.\d+\.\d+$') { throw 'Version mismatch.' }
$exe = Join-Path $out $appName
windres -i icon.rc -o icon_windows_amd64.syso -O coff
if ($LASTEXITCODE) { throw 'Failed to compile the Windows icon.' }
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o $exe .
if ($LASTEXITCODE) { throw 'Build failed. Check whether the output executable is in use.' }
Get-Item -LiteralPath $exe | Select-Object FullName,Length
if (!$Package -and !$Installer) { return }

Add-Type -AssemblyName System.IO.Compression.FileSystem
$guide = -join ([char[]](0x5148,0x770b,0x8fd9,0x91cc))
$path = Join-Path $out 'AirSend-Portable.zip'
$tmp = $path + '.' + [guid]::NewGuid() + '.tmp'
# Explicit allowlist: never include local settings, user data or test artifacts.
$items = Get-Item -LiteralPath $exe, "docs/$guide.txt", 'LICENSE', 'THIRD-PARTY.txt'
$archive = [IO.Compression.ZipFile]::Open($tmp, 'Create', [Text.Encoding]::UTF8)
try {
    foreach ($item in $items) {
        [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive, $item.FullName, $item.Name)
    }
} finally { $archive.Dispose() }
$check = [IO.Compression.ZipFile]::OpenRead($tmp)
try {
    if ($check.Entries.Count -ne $items.Count) { throw 'Unexpected release contents.' }
    foreach ($item in $items) {
        $entry = $check.GetEntry($item.Name)
        if (!$entry -or !$item.Length -or $entry.Length -ne $item.Length) {
            throw "Invalid release entry: $($item.Name)"
        }
        $stream = $entry.Open()
        try { $packedHash = (Get-FileHash -InputStream $stream -Algorithm SHA256).Hash }
        finally { $stream.Dispose() }
        if ($packedHash -ne (Get-FileHash -LiteralPath $item.FullName -Algorithm SHA256).Hash) {
            throw "Release content mismatch: $($item.Name)"
        }
    }
} finally { $check.Dispose() }
if ([IO.File]::Exists($path)) { [IO.File]::Replace($tmp, $path, [NullString]::Value) }
else { [IO.File]::Move($tmp, $path) }
Get-Item -LiteralPath $path | Select-Object FullName,Length
Get-FileHash -LiteralPath $path -Algorithm SHA256 | Select-Object -ExpandProperty Hash

if ($Installer) {
    $params = @("/Qp","/DVersion=$version","/DNumericVersion=$numeric.0","/DBuildDir=$out")
    if ($Sandbox) { $params += '/DSandbox' }
    & $ISCC @params scripts/AirSend.iss
    if ($LASTEXITCODE) { throw 'Installer build failed.' }
    if (!$Sandbox) {
        $checksums = foreach ($file in 'AirSend-Setup.exe','AirSend-Portable.zip') {
            $hash = (Get-FileHash -LiteralPath (Join-Path $out $file) -Algorithm SHA256).Hash.ToLowerInvariant()
            "$hash  $file"
        }
        Set-Content -LiteralPath (Join-Path $out 'SHA256SUMS.txt') -Value $checksums -Encoding ASCII
    }
}
