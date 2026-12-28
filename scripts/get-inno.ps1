$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path $PSScriptRoot -Parent)
[void][IO.Directory]::CreateDirectory((Join-Path $PWD '.checks'))
$folder=Join-Path $PWD '.checks\inno7'
$dl=Join-Path $PWD '.checks\innosetup-7.1.1-x64.exe'
if (!(Test-Path -LiteralPath $dl)) {
    curl.exe --fail --location --silent --show-error -o $dl https://github.com/jrsoftware/issrc/releases/download/is-7_1_1/innosetup-7.1.1-x64.exe
    if ($LASTEXITCODE) { throw 'Download failed.' }
}
if((Get-FileHash $dl).Hash -ne '8a5a6711c3766a6e5fb74f280ba0e3551e719ce94538d901fdbd1f8f9920b3f0'){throw 'hash'}
$sig=Get-AuthenticodeSignature $dl
if($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'Pyrsys B\.V\.'){throw "publisher $($sig.Status)"}
$p=Start-Process -FilePath $dl -ArgumentList "/portable=1 /currentuser /verysilent /suppressmsgboxes /norestart /noicons /dir=""$folder"" /tasks=""!fileassoc,!desktopicon""" -WindowStyle Hidden -Wait -PassThru
if($p.ExitCode){throw 'Inno portable setup failed'}
Get-ChildItem $folder\ISCC.exe,$folder\Languages\*Chinese* | Select-Object FullName
