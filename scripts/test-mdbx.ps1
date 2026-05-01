[CmdletBinding()]
param(
    [ValidateSet("test", "run")]
    [string]$Mode = "test",
    [string]$DataDir = "data/mdbx"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Resolve-CompilerPath {
    param(
        [string[]]$Candidates,
        [string]$DisplayName
    )

    foreach ($candidate in $Candidates | Select-Object -Unique) {
        if ([string]::IsNullOrWhiteSpace($candidate)) {
            continue
        }

        if (Test-Path $candidate) {
            return (Resolve-Path $candidate).Path
        }

        $command = Get-Command $candidate -ErrorAction SilentlyContinue
        if ($command) {
            return $command.Path
        }
    }

    throw "$DisplayName not found. Install MSYS2 CLANG64 or LLVM and set CC/CXX if needed."
}

$clang = Resolve-CompilerPath -DisplayName "clang.exe" -Candidates @(
    $env:CC,
    "C:\msys64\clang64\bin\clang.exe",
    "C:\Program Files\LLVM\bin\clang.exe",
    "clang.exe",
    "clang"
)

$clangxx = Resolve-CompilerPath -DisplayName "clang++.exe" -Candidates @(
    $env:CXX,
    "C:\msys64\clang64\bin\clang++.exe",
    "C:\Program Files\LLVM\bin\clang++.exe",
    "clang++.exe",
    "clang++"
)

$clangBin = Split-Path -Parent $clang
if (-not (($env:PATH -split ';') -contains $clangBin)) {
    $env:PATH = "$clangBin;$env:PATH"
}

$env:CC = $clang
$env:CXX = $clangxx
$env:CGO_ENABLED = "1"
$env:GRESSUS_DATA_DIR = $DataDir

Write-Host "Using CC=$($env:CC)"
Write-Host "Using CXX=$($env:CXX)"
Write-Host "Using GRESSUS_DATA_DIR=$($env:GRESSUS_DATA_DIR)"

switch ($Mode) {
    "test" {
        go test ./...
        go run ./cmd/gressus | Out-Null
    }
    "run" {
        go run ./cmd/gressus
    }
}
