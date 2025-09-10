# breez-sdk-spark-go-test

1. Update the `<API KEY>` in [main.go](main.go)

2. Run

```bash
go mod vendor
go run .
```

## Apple Mac M4
If you get this when running:
```bash
clang: error: using sysroot for 'MacOSX' but targeting 'iPhone' [-Werror,-Wincompatible-sysroot]
```

Run this first:
```bash
export CC="$(xcrun --sdk macosx --find clang) -isysroot $(xcrun --sdk macosx --show-sdk-path) -arch arm64 -fPIC -mmacosx-version-min=12.0 -fembed-bitcode"
export CXX="$(xcrun --sdk macosx --find clang++) -isysroot $(xcrun --sdk macosx --show-sdk-path) -arch arm64 -fPIC -mmacosx-version-min=12.0 -Werror=vla -fembed-bitcode"
export LD="$(xcrun --sdk macosx --find ld) -isysroot $(xcrun --sdk macosx --show-sdk-path)  -arch arm64 -all_load"
```
