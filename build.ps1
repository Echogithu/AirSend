param([switch]$Package, [switch]$Installer, [switch]$Sandbox, [string]$ISCC = "iscc.exe", [string]$OutputDir = 'dist')

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2.0
Set-Location -LiteralPath $PSScriptRoot
if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') {
    throw 'AirSend requires GOOS=windows and GOARCH=amd64.'
}
# Keep this script ASCII-only. Windows PowerShell 5.1 reads BOM-less files in the local code page.
$appName = ([string][char]0x8f7b) + [char]0x9001 + ' AirSend.exe'
$version = [regex]::Match((Get-Content settings.go -Raw -Encoding UTF8),'const version = "([^"]+)"').Groups[1].Value
$numeric = ($version -split '-')[0]
$latest = [regex]::Match((Get-Content CHANGELOG.md -Raw -Encoding UTF8),'(?m)^## (\S+)').Groups[1].Value
if ($latest -cne $version -or $version -cnotmatch '^\d+\.\d+\.\d+(-[a-zA-Z0-9]+([.-][a-zA-Z0-9]+)*)?$') { throw 'Version mismatch.' }

# Local packages share one release directory. CI and custom builds keep their flat layout.
$dist = Join-Path $PSScriptRoot 'dist'
$release = Join-Path $dist "v$version"
$custom = $PSBoundParameters.ContainsKey('OutputDir')
if (!$custom -and $Sandbox) { $OutputDir = '.checks/setup' }
$target = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDir)
$publish = ($Installer -or $Package) -and !$Sandbox -and $env:GITHUB_ACTIONS -ne 'true' -and
           (!$custom -or $target.TrimEnd('\') -eq $release)
if ($publish) {
    foreach ($dir in $dist,$release) {
        if ((Test-Path -LiteralPath $dir) -and ((Get-Item -LiteralPath $dir -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw "Refusing linked output directory: $dir"
        }
    }
    if (!$Installer -and (Test-Path -LiteralPath (Join-Path $release 'AirSend-Setup.exe'))) {
        throw 'This release already has an installer. Use -Installer to refresh all files, or -OutputDir .checks/dev for a separate ZIP.'
    }
    # Do not touch a working release if compilation, packaging or ISCC fails.
    $target = Join-Path $PSScriptRoot '.checks/build'
}
$out = [IO.Directory]::CreateDirectory($target).FullName
$exe = Join-Path $out $appName
windres -i icon.rc -o icon_windows_amd64.syso -O coff
if ($LASTEXITCODE) { throw 'Failed to compile the Windows icon.' }
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o $exe .
if ($LASTEXITCODE) { throw 'Build failed. Check whether the output executable is in use.' }
if (!$publish) { Get-Item -LiteralPath $exe | Select-Object FullName,Length }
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
if (!$publish) { Get-Item -LiteralPath $path | Select-Object FullName,Length }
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

if ($publish) {
    $files = @($appName,'AirSend-Portable.zip')
    if ($Installer) { $files += 'AirSend-Setup.exe','SHA256SUMS.txt' }
    [void][IO.Directory]::CreateDirectory($release)
    # Publish the local test entry last. Never stop a running app to replace it.
    foreach ($dest in @($files | ForEach-Object { Join-Path $release $_ }) + @(Join-Path $dist $appName)) {
        $source = Join-Path $out ([IO.Path]::GetFileName($dest))
        $hash = (Get-FileHash -LiteralPath $source).Hash
        if (Test-Path -LiteralPath $dest) {
            if ((Get-Item -LiteralPath $dest -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Linked output: $dest" }
            if ((Get-FileHash -LiteralPath $dest).Hash -eq $hash) { continue }
        }
        $tempFile = $source
        if ($dest -eq (Join-Path $release $appName)) {
            $tempFile = Join-Path $out 'test-entry.tmp'
            [IO.File]::Copy($source, $tempFile, $true)
        }
        if ([IO.File]::Exists($dest)) { [IO.File]::Replace($tempFile, $dest, [NullString]::Value) }
        else { [IO.File]::Move($tempFile, $dest) }
        if ((Get-FileHash -LiteralPath $dest).Hash -ne $hash) { throw "Published file mismatch: $dest" }
    }
    Write-Host "Release: $release"
    Write-Host "Test:    $(Join-Path $dist $appName)"
    & ./scripts/trim-releases.ps1
}
