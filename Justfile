set shell := ["powershell.exe", "-NoProfile", "-Command"]

version := `Get-Content VERSION -Raw | ForEach-Object { $_.Trim() }`

# list recipes
default:
    just --list

# start tray from source (port 18745)
run:
    $ErrorActionPreference='Stop'; $env:CGO_ENABLED='0'; $env:HESH_UPS_DB = Join-Path $env:LOCALAPPDATA 'hesh-ups-dev\hesh-ups.sqlite'; go run ./cmd/hesh-ups

# compile dist/hesh-ups.exe
build:
    if (-not (Test-Path dist)) { New-Item -ItemType Directory -Path dist | Out-Null }
    $env:CGO_ENABLED='0'; go build -ldflags "-H windowsgui -X main.version={{version}}" -o dist/hesh-ups.exe ./cmd/hesh-ups

# go vet then go test
test:
    $env:CGO_ENABLED='0'; go vet ./...
    $env:CGO_ENABLED='0'; go test ./...

# go fmt ./...
fmt:
    go fmt ./...

# build and check dist (no dist/web)
package: build
    @just verify-package

# assert exe exists, no loose web dir
verify-package:
    if (-not (Test-Path dist/hesh-ups.exe)) { Write-Error "missing exe"; exit 1 }
    if (Test-Path dist/web) { Write-Error "dist/web must not exist"; exit 1 }

# WiX MSI from current dist
msi-only:
    if (-not (Get-Command wix -ErrorAction SilentlyContinue)) { Write-Error "wix not on PATH. Install: dotnet tool install -g wix"; exit 1 }
    $ver = (Get-Content VERSION -Raw).Trim(); $payload = (Resolve-Path dist).Path; wix build -wx -arch x64 -ext WixToolset.UI.wixext -b "payload=$payload" -d Version=$ver -o "dist/hesh-ups-$ver-win-x64.msi" packaging/hesh-ups.wxs; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# package then MSI
msi: package
    @just msi-only

# zip exe and MSI
build-dist: package
    $ver = (Get-Content VERSION -Raw).Trim(); Compress-Archive -Path dist/hesh-ups.exe -DestinationPath "dist/hesh-ups-$ver-win-x64.zip" -Force
    @just msi-only

# docs, composer, and exe icons
icon: icon-docs icon-web icon-app

# pages logo + favicon
icon-docs:
    if (-not (Get-Command magick -ErrorAction SilentlyContinue)) { Write-Error "magick not on PATH"; exit 1 }
    if (-not (Test-Path docs/img)) { New-Item -ItemType Directory -Path docs/img | Out-Null }
    Copy-Item -Force assets/logo.png docs/img/logo.png
    magick assets/logo.png -resize 128x128 docs/img/logo-128.png
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    magick assets/logo.png -define icon:auto-resize=48,32,16 docs/favicon.ico
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# composer favicon
icon-web:
    if (-not (Get-Command magick -ErrorAction SilentlyContinue)) { Write-Error "magick not on PATH"; exit 1 }
    magick assets/logo.png -resize 32x32 cmd/hesh-ups/web/composer/favicon.png
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# exe .ico + rsrc
icon-app:
    if (-not (Get-Command magick -ErrorAction SilentlyContinue)) { Write-Error "magick not on PATH"; exit 1 }
    magick assets/logo.png -define icon:auto-resize=256,48,32,16 cmd/hesh-ups/icon.ico
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico cmd/hesh-ups/icon.ico -o cmd/hesh-ups/rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# go clean and wipe dist
clean:
    go clean
    if (Test-Path dist) { Remove-Item -Recurse -Force dist }
