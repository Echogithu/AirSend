# Only AirSend builds under this checkout's dist are eligible. Never recurse.
param([switch]$Preview)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2.0
$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root 'dist'
if (!(Test-Path -LiteralPath $dist -PathType Container)) { return }
$exe = ([string][char]0x8f7b) + [char]0x9001 + ' AirSend.exe'
$portable = @($exe,'AirSend-Portable.zip')
$full = $portable + @('AirSend-Setup.exe','SHA256SUMS.txt')
$linked = [IO.FileAttributes]::ReparsePoint

function Test-AirSendRelease($dir) {
    if ((Get-Item -Force -LiteralPath $dist).Attributes -band $linked) { throw 'Linked dist directory.' }
    $item = Get-Item -LiteralPath $dir -Force
    if (!$item.PSIsContainer -or $item.Parent.FullName -ne $dist -or ($item.Attributes -band $linked)) { return $false }
    $files = @(Get-ChildItem -LiteralPath $dir -Force)
    foreach ($file in $files) {
        if ($file.PSIsContainer -or ($file.Attributes -band $linked) -or !$file.Length) { return $false }
    }
    if (!$files.Count) { return $false }
    return !(Compare-Object $portable $files.Name) -or !(Compare-Object $full $files.Name)
}

# The changelog is newest first. Ignore other branches, unknown folders and incomplete builds.
$history = Get-Content -LiteralPath (Join-Path $root 'CHANGELOG.md') -Encoding UTF8
$versions = @(foreach ($line in $history) {
    if ($line -cmatch '^## (\d+\.\d+\.\d+(?:-[a-zA-Z0-9]+(?:[.-][a-zA-Z0-9]+)*)?)\s') {
        $dir = Join-Path $dist ('v' + $Matches[1])
        if (Test-Path -LiteralPath $dir) {
            if (Test-AirSendRelease $dir) { $dir }
            else { Write-Warning "Skipping incomplete or nonstandard directory: $dir" }
        }
    }
})
$older = @($versions | Select-Object -Unique | Select-Object -Skip 2)
if (!$older.Count) { return }
Write-Host 'Older builds eligible for the Windows Recycle Bin:'
$older | ForEach-Object { Write-Host "  $_" }
if ($Preview) { return }
if ([Console]::IsInputRedirected -or ![Environment]::UserInteractive) {
    Write-Warning 'No changes. Run ./scripts/trim-releases.ps1 in a terminal to review.'
    return
}
if ((Read-Host 'Move the listed folders to the Recycle Bin? [y/N]') -ne 'y') { return }

# Do not ask the shell to recycle when Windows is configured to discard files.
$volume = Get-Volume -DriveLetter $dist[0]
if ($volume.DriveType -ne 'Fixed' -or $volume.UniqueId -notmatch '\{[a-fA-F0-9-]+\}') {
    throw 'Cannot verify a local Recycle Bin. No folders were moved.'
}
$volumeKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\BitBucket\Volume\' + $Matches[0]
$policy = Get-ItemProperty -LiteralPath $volumeKey
if ($policy.NukeOnDelete -ne 0 -or $policy.MaxCapacity -le 0) { throw 'Recycle Bin disabled.' }
foreach ($dir in $older) {
    $bytes = (Get-ChildItem -LiteralPath $dir -Force -File | Measure-Object Length -Sum).Sum
    if ($bytes -ge $policy.MaxCapacity * 1MB) { throw "Too large to recycle: $dir" }
}
Add-Type -AssemblyName Microsoft.VisualBasic
$bin = (New-Object -ComObject Shell.Application).Namespace(10)
if (!$bin) { throw 'Recycle Bin unavailable.' }
function Get-AirSendBinPaths($name) {
    foreach ($item in $bin.Items()) {
        if ($item.ExtendedProperty('System.Recycle.DeletedFrom') -eq $dist -and
            $item.ExtendedProperty('System.FileName') -eq $name) { $item.Path }
    }
}
foreach ($dir in $older) {
    if (!(Test-AirSendRelease $dir)) { throw "Contents changed: $dir" }
    $name = Split-Path $dir -Leaf
    $before = @(Get-AirSendBinPaths $name)
    [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteDirectory($dir, 'OnlyErrorDialogs', 'SendToRecycleBin', 'ThrowException')
    $added = @(Get-AirSendBinPaths $name | Where-Object { $_ -notin $before })
    if ((Test-Path -LiteralPath $dir) -or $added.Count -ne 1) { throw "Cannot verify recycling: $dir" }
    Write-Host "Recycled: $dir"
}
