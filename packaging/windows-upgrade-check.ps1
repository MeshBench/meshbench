# Install one MeshBench over another, on a Windows machine that has none.
#
#   packaging/windows-upgrade-check.ps1 -Stage <dir> -Extra <dir> -Msi <file.msi>
#
# In order: the latest stable release, an earlier build of this same version,
# and the installer under test. After each there has to be one MeshBench and
# not two. The middle one is the case the tables alone never showed: every
# alpha of a version carries one MSI version, and Windows refused the second
# as already installed.
#
# It uninstalls whatever it finds under that name, so run it on a build machine.
param(
  [Parameter(Mandatory)] [string] $Stage,
  [Parameter(Mandatory)] [string] $Extra,
  [Parameter(Mandatory)] [string] $Msi
)
$ErrorActionPreference = 'Stop'

function Get-Installed {
  Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' |
    Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'MeshBench' }
}

function Invoke-Msi([string] $What, [string[]] $Arguments) {
  $log = Join-Path $work 'msi.log'
  $run = Start-Process msiexec -ArgumentList ($Arguments + @('/qn', '/norestart', '/l*v', "`"$log`"")) -Wait -PassThru
  # 3010 is done, with a restart wanted for a file that was in use.
  if ($run.ExitCode -notin 0, 3010) {
    Get-Content $log -Tail 40
    throw "$What failed with $($run.ExitCode)"
  }
}

function Install([string] $What, [string] $File, [string] $Code) {
  Invoke-Msi $What @('/i', "`"$File`"")
  $now = @(Get-Installed)
  if ($now.Count -ne 1) { throw "after ${What} there are $($now.Count) MeshBenches installed, want 1" }
  if ($Code -and $now[0].PSChildName -ne "{$Code}") {
    throw "after ${What} the one installed is $($now[0].PSChildName), want {$Code}"
  }
  Write-Output "ok  ${What}: one MeshBench, version $($now[0].DisplayVersion)"
}

# An unnumbered test build is 0.0.0, which Windows rightly refuses to put over
# a release.
if ((Get-Content (Join-Path $Extra 'msi.env')) -match '^MSIVERSION=0\.0\.0') {
  Write-Output 'skipped: this build has no version number to upgrade to'
  exit 0
}

if (@(Get-Installed).Count) { throw 'MeshBench is already installed here, and this check would replace it' }
$work = Join-Path ([System.IO.Path]::GetTempPath()) 'meshbench-upgrade'
New-Item -ItemType Directory -Force $work | Out-Null

$stable = Join-Path $work 'stable.msi'
Invoke-WebRequest -Uri 'https://github.com/MeshBench/meshbench/releases/latest/download/meshbench-windows-x86_64-compact.msi' -OutFile $stable

# The same tree under another product code is what an earlier alpha is to
# Windows Installer.
$earlierExtra = Join-Path $work 'extra'
Copy-Item -Recurse -Force $Extra $earlierExtra
$envFile = Join-Path $earlierExtra 'msi.env'
$product = ((Get-Content $envFile) -match '^PRODUCT=')[0].Substring(8)
$earlier = [guid]::NewGuid().ToString().ToUpper()
(Get-Content $envFile) -replace '^PRODUCT=.*', "PRODUCT=$earlier" | Set-Content $envFile
$earlierMsi = Join-Path $work 'earlier.msi'
& (Join-Path $PSScriptRoot 'windows-msi.ps1') -Stage $Stage -Extra $earlierExtra -Out $earlierMsi | Out-Null

Install 'the stable release' $stable
Install 'an earlier build of this version' $earlierMsi $earlier
Install 'this build' ((Resolve-Path $Msi).Path) $product

$program = Join-Path @(Get-Installed)[0].InstallLocation 'meshbench3.exe'
if (-not (Test-Path $program)) { throw "this build left no $program" }

Invoke-Msi 'the uninstall' @('/x', "{$product}")
if (@(Get-Installed).Count) { throw 'MeshBench is still listed after it was uninstalled' }
Write-Output 'ok  uninstalled, and nothing of it is listed'
