# GOG 1.2.0-U019c-TEST rebuild; existing G033b1 GOG build path, no ScummVM package.
param([switch]$CI)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$stage = Join-Path $root 'G033_build_stage'
$output = Join-Path $root 'GOG_v1.2.0_U019c_TEST_build_output'
$delta = Join-Path $root 'resources/delta/Harvester_G033_Delta_PRIVAT.zip'
function Check-Exit([string]$what) {
    if ($LASTEXITCODE -ne 0) { throw "$what failed (exit $LASTEXITCODE)" }
}
try {
    if ((Test-Path -LiteralPath $stage) -or (Test-Path -LiteralPath $output)) {
        throw 'G033 build stage or output exists; use a fresh extraction. Nothing overwritten.'
    }
    if ($CI) { & python -c 'import sys; sys.exit(0 if sys.version_info[:2]==(3,13) else 2)' } else { & py -3.13 -c 'import sys; sys.exit(0 if sys.version_info[:2]==(3,13) else 2)' }
    Check-Exit 'Python 3.13'
    if ($CI) { & python (Join-Path $PSScriptRoot 'audit_G033.py') $root } else { & py -3.13 (Join-Path $PSScriptRoot 'audit_G033.py') $root }
    Check-Exit 'G033 source and resource locks'
    New-Item -ItemType Directory -Path $stage | Out-Null
    Copy-Item -LiteralPath (Join-Path $root 'source') -Destination (Join-Path $stage 'source') -Recurse
    $src = Join-Path $stage 'source'
    $native = Join-Path $src 'payload/Harvester_Deutsch_Patcher.exe'
    $csc = @(
        (Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'),
        (Join-Path $env:WINDIR 'Microsoft.NET\Framework\v4.0.30319\csc.exe')
    ) | Where-Object { Test-Path -LiteralPath $_ -PathType Leaf } | Select-Object -First 1
    if (-not $csc) { throw '.NET Framework 4.x C# compiler not found' }
    & $csc /nologo /target:exe /platform:anycpu /optimize+ /reference:System.Windows.Forms.dll /reference:System.Core.dll /reference:System.Xml.dll ("/out:" + $native) (Join-Path $src 'src/windows/DeutschPatcher.cs')
    Check-Exit 'G033 core-only C# patcher compile'
    if (-not (Test-Path -LiteralPath $native -PathType Leaf)) { throw 'Native compile did not produce the patcher' }
    $nativeSha = (Get-FileHash -Algorithm SHA256 -LiteralPath $native).Hash.ToLowerInvariant()
    # Only the staged build copy gets this new native hash. The input archive remains immutable.
    if ($CI) { & python (Join-Path $PSScriptRoot 'lock_native_G033.py') $src $nativeSha } else { & py -3.13 (Join-Path $PSScriptRoot 'lock_native_G033.py') $src $nativeSha }
    Check-Exit 'Native core hash lock'
    Write-Host ('New native core SHA-256: ' + $nativeSha)
    & (Join-Path $src 'tools/developer/build_release_private.ps1') -DeltaZipPath $delta -CI:$CI
    Check-Exit 'Existing GOG onefile build'
    $gogZip = Join-Path $src 'private_release_output/Harvester_GOG_Deutsch_G033_INTERNAL.zip'
    if (-not (Test-Path -LiteralPath $gogZip -PathType Leaf)) { throw 'GOG ZIP missing' }
    New-Item -ItemType Directory -Path $output | Out-Null
    $finalZip = Join-Path $output 'Harvester_GOG_Deutsch_v1.2.0_U019c_TEST.zip'
    Copy-Item -LiteralPath $gogZip -Destination $finalZip
    $receipt = [ordered]@{
        version='1.2.0-U019c-TEST'
        native_sha256=$nativeSha
        baseline_commit='ddb90de31bf837a34b96bb11ee1536738d02ff2b'
        package_sha256=(Get-FileHash -Algorithm SHA256 -LiteralPath $finalZip).Hash.ToLowerInvariant()
        rebuild_not_original_tested_binary=$true
        published=$false
    }
    $receipt | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $output 'GOG_v1.2.0_U019c_REBUILD.json') -Encoding UTF8
    Write-Host ('GOG BUILD PASS: ' + $output) -ForegroundColor Green
    Write-Host 'No game installation, no GitHub upload, no public release.'
} catch {
    Write-Host ('BUILD ABORTED: '+$_.Exception.Message) -ForegroundColor Red
    exit 2
}
