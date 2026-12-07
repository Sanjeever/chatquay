#Requires -Version 7.3
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    cargo build --release --locked --bin chatquay
    $metadata = cargo metadata --locked --no-deps --format-version 1 | ConvertFrom-Json
    $stage = Join-Path (Get-Location).Path 'dist/ChatQuay-win-x64'
    New-Item -ItemType Directory -Force $stage | Out-Null
    $exe = Join-Path $stage 'ChatQuay.exe'
    Copy-Item -LiteralPath (Join-Path $metadata.target_directory 'release/chatquay.exe') -Destination $exe -Force
    Copy-Item -LiteralPath LICENSE,THIRD-PARTY-NOTICES.md -Destination $stage -Force
    $licenses = Join-Path $stage 'licenses'
    New-Item -ItemType Directory -Force $licenses | Out-Null
    Copy-Item -LiteralPath licenses/Geist-OFL.txt,licenses/Geist-LICENSE.txt,licenses/SourceSerif4-OFL.txt,licenses/KaTeX-OFL.txt,licenses/Lucide.txt -Destination $licenses -Force
    cargo about generate --locked --fail --output-file (Join-Path $stage 'dependency-licenses.html') .github/license-notices.hbs

    $process = Start-Process -FilePath $exe -ArgumentList '--smoke-test' -Wait -PassThru -WindowStyle Hidden
    if ($process.ExitCode -ne 0) { throw "Staged ChatQuay smoke test exited with $($process.ExitCode)" }
    Compress-Archive -LiteralPath $stage -DestinationPath "$stage.zip" -Force
    Write-Output "$stage.zip"
}
finally {
    Pop-Location
}
