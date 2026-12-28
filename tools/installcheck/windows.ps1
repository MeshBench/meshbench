# Install the stable release, put this build over it, then open it and drive it.
#
#   tools/installcheck/windows.ps1 -Old stable.msi -New candidate.msi
#   tools/installcheck/windows.ps1 -Zip portable.zip
#
# The second form unpacks the portable download instead of installing.
# For a build machine: it leaves MeshBench installed. Pictures go in shots/.
param([string] $Old, [string] $New, [string] $Zip)
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force shots | Out-Null
Add-Type -AssemblyName System.Windows.Forms, System.Drawing

function Save-Screen([string] $Name) {
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
  $bmp.Save((Join-Path (Resolve-Path shots) "$Name.png")); $g.Dispose(); $bmp.Dispose()
}

function Install([string] $File) {
  $run = Start-Process msiexec -ArgumentList '/i', "`"$((Resolve-Path $File).Path)`"", '/qn', '/norestart' -Wait -PassThru
  if ($run.ExitCode -notin 0, 3010) { throw "$File failed with $($run.ExitCode)" }
  $row = @(Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' |
    Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'MeshBench' })
  if ($row.Count -ne 1) { throw "$($row.Count) MeshBenches installed after $File, want 1" }
  Write-Output "ok    installed $File, version $($row[0].DisplayVersion)"
}

if ($Zip) {
  Expand-Archive $Zip -DestinationPath portable
  $dir = (Get-ChildItem portable -Recurse -Filter meshbench3.exe | Select-Object -First 1).DirectoryName
} else {
  Install $Old
  Install $New
  $dir = Join-Path $env:ProgramFiles 'MeshBench'
}
$app = Join-Path $dir 'meshbench3.exe'
$v = & (Join-Path $dir 'meshbench.exe') -version 2>&1 | Out-String
Write-Output "version: $($v.Trim())"
$env:MBVER = [regex]::Match($v, 'v?\d+\.\d+\.\d+[-.\w]*').Value

$env:MESHBENCH_CONTROL_RENDEZVOUS = Join-Path $env:TEMP 'mb-control.json'
$before = @(Get-Process conhost, cmd, WindowsTerminal -ErrorAction SilentlyContinue).Id
$p = Start-Process $app -ArgumentList '-fixture', '""', '-control-socket', 'tcp' -PassThru
Start-Sleep 20
if ($p.HasExited) { throw "MeshBench closed by itself with $($p.ExitCode)" }
$extra = @(Get-Process conhost, cmd, WindowsTerminal -ErrorAction SilentlyContinue | Where-Object { $_.Id -notin $before -and $_.MainWindowHandle -ne 0 })
if ($extra.Count) { throw "a terminal opened with it: $($extra.Name -join ', ')" }
Write-Output 'ok    opens, and no terminal with it'
Save-Screen 'opened'
python -u tools/installcheck/drive.py pkg/client-python
$code = $LASTEXITCODE
Save-Screen 'driven'
if ($code) {
  Get-ChildItem $env:LOCALAPPDATA, $env:APPDATA, $env:TEMP -Recurse -Filter emulator.log -ErrorAction SilentlyContinue |
    ForEach-Object { Write-Output "--- $($_.FullName)"; Get-Content $_ -Tail 40 }
}
if ($p.HasExited) { throw "MeshBench closed during the run with $($p.ExitCode)" }
Stop-Process -Id $p.Id
exit $code
