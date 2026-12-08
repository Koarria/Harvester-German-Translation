# Local rebuild of the reviewed C#-RC1 source. Does not recreate the exact published bytes.
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
python -c 'import sys; assert sys.version_info[:2]==(3,13)'
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
python -m unittest discover -s ScummVM-v1.1.1/source/tools/developer -p test_scummvm_converter.py -v
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$env:RUNNER_TEMP = Join-Path ([System.IO.Path]::GetTempPath()) ('HarvesterCSharpRebuild_' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $env:RUNNER_TEMP | Out-Null
$ErrorActionPreference = 'Stop'
$csc = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
if (-not (Test-Path $csc)) { throw 'Expected .NET Framework compiler not found' }
$dir = (Resolve-Path 'ScummVM-CSharp-Candidate').Path
$payload = (Resolve-Path 'ScummVM-v1.1.1/source/payload').Path
$core = Join-Path $dir 'Core.cs'
$program = Join-Path $dir 'Program.cs'
$driver = Join-Path $dir 'TestDriver.cs'
$rules = Join-Path $payload 'Regeln.xml'
$manifest = Join-Path $payload 'VideoManifest.xml'
foreach ($p in @($core,$program,$driver,$rules,$manifest)) { if (-not (Test-Path -LiteralPath $p)) { throw "Missing source: $p" } }
$out = Join-Path $env:RUNNER_TEMP 'native-output'
New-Item -ItemType Directory -Path $out | Out-Null
$exe = Join-Path $out 'Harvester_ScummVM_Deutsch_Konverter_CSharp_RC1.exe'
$test = Join-Path $env:RUNNER_TEMP 'HarvesterFixtureTest.exe'
$refs = @('/reference:System.Core.dll','/reference:System.Xml.dll','/reference:System.Xml.Linq.dll','/reference:System.Web.Extensions.dll')
& $csc /nologo /target:winexe /platform:anycpu /optimize+ /codepage:65001 @refs /reference:System.Windows.Forms.dll /reference:System.Drawing.dll ("/out:$exe") ("/resource:$rules,Regeln.xml") ("/resource:$manifest,VideoManifest.xml") $core $program
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $csc /nologo /target:exe /platform:anycpu /optimize+ /codepage:65001 @refs ("/out:$test") $core $driver
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$selftest = Start-Process -FilePath $exe -ArgumentList '--selftest' -Wait -PassThru
if ($selftest.ExitCode -ne 0) { throw "Production EXE selftest failed: $($selftest.ExitCode)" }
Write-Host "PASS: production EXE embedded-resource selftest"
python (Join-Path $dir 'test_candidate.py') $test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "Local rebuild and tests passed. New executable: $exe"
