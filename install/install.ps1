# Installs udone: irm https://udone.dev/install.ps1 | iex
#
# It downloads the Windows binary from the GitHub release, checks it against
# the release's SHA256SUMS, and puts it in ~\.udone\bin. With gh installed, it
# also verifies where the binary was built (gh attestation verify).
#
#   $env:UDONE_VERSION   a version such as 0.1.0 (default: the latest release)
#   $env:UDONE_INSTALL   where to install (default: ~\.udone)
$ErrorActionPreference = 'Stop'

$repo = 'foalk-inc/udone'
$installDir = if ($env:UDONE_INSTALL) { $env:UDONE_INSTALL } else { Join-Path $HOME '.udone' }
$binDir = Join-Path $installDir 'bin'

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  'AMD64' { 'amd64' }
  'ARM64' { 'arm64' }
  default { throw "udone install: unsupported processor $($env:PROCESSOR_ARCHITECTURE)" }
}
$asset = "udone-windows-$arch.exe"

$base = if ($env:UDONE_VERSION) {
  "https://github.com/$repo/releases/download/v$($env:UDONE_VERSION.TrimStart('v'))"
} else {
  "https://github.com/$repo/releases/latest/download"
}

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("udone-" + [Guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  Write-Host "Downloading $asset from $base"
  $file = Join-Path $tmp $asset
  Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -OutFile $file
  $sums = (Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS").Content
  if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }

  $expected = $null
  foreach ($line in $sums -split "`n") {
    $parts = $line.Trim() -split '\s+'
    if ($parts.Count -eq 2 -and $parts[1].TrimStart('*') -eq $asset) { $expected = $parts[0] }
  }
  if (-not $expected) { throw "udone install: SHA256SUMS has no entry for $asset" }
  $actual = (Get-FileHash -Algorithm SHA256 -Path $file).Hash.ToLower()
  if ($actual -ne $expected.ToLower()) { throw "udone install: checksum mismatch for ${asset}: expected $expected, got $actual" }
  Write-Host 'Checksum OK'

  if (Get-Command gh -ErrorAction SilentlyContinue) {
    gh attestation verify $file --repo $repo *> $null
    if ($LASTEXITCODE -ne 0) { throw "udone install: gh attestation verify failed for $asset; not installing" }
    Write-Host "Build provenance verified (built by $repo's release workflow)"
  } else {
    Write-Host "To verify where it was built: gh attestation verify $binDir\udone.exe --repo $repo"
  }

  New-Item -ItemType Directory -Force -Path $binDir | Out-Null
  $target = Join-Path $binDir 'udone.exe'
  Move-Item -Force -Path $file -Destination $target
  Write-Host "Installed $(& $target version) to $target"
} finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (-not (($userPath -split ';') -contains $binDir)) {
  Write-Host "Adding $binDir to your user PATH"
  $newPath = if ($userPath) { "$userPath;$binDir" } else { $binDir }
  [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
  $env:Path = "$env:Path;$binDir"
  Write-Host 'Open a new terminal for other windows to see it.'
}

Write-Host 'Get started: udone new my-app; cd my-app; udone dev'
