# MDBX Platform Notes

Gressus supports two execution modes:

- native MDBX mode with `cgo`
- portable mode without `cgo`

Native MDBX mode is the path for real persistence. Portable mode keeps the CLI usable when a native compiler is not available.

## Platform Matrix

| Platform | Native MDBX | Portable |
| --- | --- | --- |
| Linux | Yes | Yes |
| Windows | Yes | Yes |
| macOS | Not configured yet | Yes |

## Linux

Use `clang` or `gcc`, with `clang` preferred when available.

```bash
./scripts/test-mdbx.sh test
./scripts/test-mdbx.sh run
```

The script exports:

- `CGO_ENABLED=1`
- `CC`
- `CXX`
- `GRESSUS_DATA_DIR`

## Windows

Use `clang.exe` and `clang++.exe`. The recommended setup is:

- MSYS2 `CLANG64`
- or a regular LLVM installation if `clang.exe` is on `PATH`

Run:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\test-mdbx.ps1 -Mode test
powershell -ExecutionPolicy Bypass -File .\scripts\test-mdbx.ps1 -Mode run
```

The PowerShell script looks for compilers in this order:

1. `CC` and `CXX`
2. `C:\msys64\clang64\bin`
3. `C:\Program Files\LLVM\bin`
4. current `PATH`

## CI Coverage

The CI pipeline validates:

- Linux native MDBX
- Windows native MDBX with MSYS2 `CLANG64`
- portable no-CGO builds on Linux and Windows

That gives us an explicit contract for both operating systems instead of relying on one environment only.
