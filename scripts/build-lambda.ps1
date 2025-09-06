param(
    [ValidateSet('provided.al2','provided.al2023','go1.x')][string]$Runtime = 'provided.al2023',
    [ValidateSet('amd64','arm64')][string]$Arch = 'amd64'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

Push-Location (Join-Path $PSScriptRoot '..')
try {
    $env:GOOS = 'linux'
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = '0'

    if ($Runtime -like 'provided.al*') {
        go build -ldflags "-s -w" -o bootstrap main.go
        if (Test-Path ./bootstrap.zip) { Remove-Item ./bootstrap.zip -Force }
        Compress-Archive -Path ./bootstrap -DestinationPath ./bootstrap.zip -Force
        Write-Host "Created bootstrap.zip for runtime $Runtime (upload this; Handler is ignored)."
    }
    else {
        go build -ldflags "-s -w" -o main main.go
        if (Test-Path ./main.zip) { Remove-Item ./main.zip -Force }
        Compress-Archive -Path ./main -DestinationPath ./main.zip -Force
        Write-Host "Created main.zip for runtime go1.x (upload this and set Handler to 'main')."
    }
}
finally {
    Pop-Location
}
