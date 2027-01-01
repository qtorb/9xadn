# make-manifests.ps1: write the winget manifests for one released version of
# 9xADN under packaging/winget/<version>/. Three files, all with the same
# ManifestVersion:
#   9xADN.9xADN.yaml                 (version)
#   9xADN.9xADN.installer.yaml       (installer, portable x64)
#   9xADN.9xADN.locale.en-US.yaml    (defaultLocale)
#
# Adapted from qtorb/rosmarops@e732e36 (scripts/winget/make-manifests.ps1),
# owned by Albert Garcia Pujadas, for the signed brief of 26-12-2026
# (Windows for v0.04.3).
#
# The InstallerSha256 is READ from SHA256SUMS.txt of the release
# xen-node-v<version> of qtorb/9xadn-web (line of xen-node-windows-amd64.exe),
# in uppercase, never computed here: pass -Sha256Sums with a local copy, or
# let the script download it from that release.
#
#   pwsh scripts/winget/make-manifests.ps1 -Version 0.04.3
#   pwsh scripts/winget/make-manifests.ps1 -Version 0.04.3 -Sha256Sums dist/SHA256SUMS.txt
#
# ManifestVersion 1.28.0, as requested by the winget-pkgs moderators
# (microsoft/winget-pkgs#523367); minimum accepted there is 1.12.
param(
    [Parameter(Mandatory = $true)][string]$Version,
    [string]$Sha256Sums,
    [string]$OutRoot = (Join-Path $PSScriptRoot '..\..\packaging\winget'),
    [string]$ManifestVersion = '1.28.0'
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+$') {
    throw "version must look like X.Y.Z, got '$Version'"
}
$version = $Version
$tag = "xen-node-v$version"

# The InstallerSha256 comes from SHA256SUMS.txt, the same file the release
# publishes; never a hash computed here by hand.
if ($Sha256Sums) {
    $sumsText = [System.IO.File]::ReadAllText((Resolve-Path $Sha256Sums).Path)
} else {
    $sumsUrl = "https://github.com/qtorb/9xadn-web/releases/download/$tag/SHA256SUMS.txt"
    Write-Output "Reading SHA256SUMS.txt from $sumsUrl"
    $sumsText = (Invoke-WebRequest -Uri $sumsUrl -UseBasicParsing).Content
    if ($sumsText -is [byte[]]) { $sumsText = [System.Text.Encoding]::UTF8.GetString($sumsText) }
}
$m = [regex]::Match($sumsText, '(?m)^([0-9a-fA-F]{64})\s+\*?xen-node-windows-amd64\.exe\s*$')
if (-not $m.Success) { throw "no xen-node-windows-amd64.exe line in SHA256SUMS.txt" }
$sha = $m.Groups[1].Value.ToUpperInvariant()

$installerUrl = "https://github.com/qtorb/9xadn-web/releases/download/$tag/xen-node-windows-amd64.exe"
$releaseNotes = "https://github.com/qtorb/9xadn-web/releases/tag/$tag"

$outDir = Join-Path $OutRoot $version
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

# UTF-8 without BOM, LF line endings: what winget-pkgs expects.
$utf8 = [System.Text.UTF8Encoding]::new($false)
function Write-Manifest([string]$name, [string]$body) {
    $path = Join-Path $outDir $name
    [System.IO.File]::WriteAllText($path, ($body -replace "\r\n", "\n") + "`n", $utf8)
    Write-Output "wrote $path"
}

$versionYaml = @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.version.$ManifestVersion.schema.json

PackageIdentifier: 9xADN.9xADN
PackageVersion: $version
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $ManifestVersion
"@

$installerYaml = @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.installer.$ManifestVersion.schema.json

PackageIdentifier: 9xADN.9xADN
PackageVersion: $version
InstallerType: portable
Commands:
- xen-node
Installers:
- Architecture: x64
  InstallerUrl: $installerUrl
  InstallerSha256: $sha
ManifestType: installer
ManifestVersion: $ManifestVersion
"@

$enUsYaml = @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.defaultLocale.$ManifestVersion.schema.json

PackageIdentifier: 9xADN.9xADN
PackageVersion: $version
PackageLocale: en-US
Publisher: 9xADN
PublisherUrl: https://9xadn.com/en/
PackageName: 9xADN
PackageUrl: https://github.com/qtorb/9xadn
License: All rights reserved
LicenseUrl: https://github.com/qtorb/9xadn/blob/main/README.md#license
ShortDescription: Create, replicate, and govern your own digital organisms.
Description: 9xADN is a local app for Windows, macOS and Linux (the download is named xen-node) to create, export and govern digital organisms (.9x) on your own authorized devices. They give the AIs you already use, such as Claude Desktop and Grok Build, your rules and memory, under your control.
Moniker: 9xadn
ReleaseNotesUrl: $releaseNotes
ManifestType: defaultLocale
ManifestVersion: $ManifestVersion
"@

Write-Manifest '9xADN.9xADN.yaml' $versionYaml
Write-Manifest '9xADN.9xADN.installer.yaml' $installerYaml
Write-Manifest '9xADN.9xADN.locale.en-US.yaml' $enUsYaml
Write-Output "winget manifests for $version written to $outDir (ManifestVersion $ManifestVersion)"
