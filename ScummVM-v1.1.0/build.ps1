$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
function Check-Exit([string]$what) {
    if ($LASTEXITCODE -ne 0) { throw "$what failed ($LASTEXITCODE)" }
}
python -c 'import sys; assert sys.version_info[:2] == (3,13)'
Check-Exit 'Python'
python -m pip install -r source/requirements-build.txt
Check-Exit 'Dependencies'
Push-Location source
try {
    python -m unittest discover -s tools/developer -p test_scummvm_converter.py -v
    Check-Exit 'Regression tests'
    python -m PyInstaller --noconfirm --clean --onefile --windowed --name Harvester_ScummVM_Deutsch_Konverter --paths . --paths tools/developer --distpath scummvm_dist --workpath scummvm_work --add-data 'payload/Regeln.xml;payload' --add-data 'payload/VideoManifest.xml;payload' tools/developer/scummvm_converter_gui.py
    Check-Exit 'PyInstaller'
    $exe = Join-Path (Get-Location) 'scummvm_dist/Harvester_ScummVM_Deutsch_Konverter.exe'
    $test = Start-Process -FilePath $exe -ArgumentList '--selftest' -Wait -PassThru
    if ($test.ExitCode -ne 0) { throw 'Frozen selftest failed' }
} finally { Pop-Location }
python verify_package.py
Check-Exit 'Package verification'
