# Gotepad

A Notepad alternative

## Install

### macOS (Homebrew)

```sh
brew install --cask nnivxix/tap/gotepad
```

This installs `Gotepad.app` into `/Applications`. Open it from Launchpad, Spotlight, or Finder.

The app isn't code-signed or notarized. If macOS says it is damaged or can't be opened, remove the quarantine flag once:

```sh
xattr -dr com.apple.quarantine /Applications/Gotepad.app
```

### Other platforms

Download the archive for your platform from the [latest release](https://github.com/nnivxix/gotepad/releases/latest) and verify it with `checksums.txt`.

## Build

macOS / Linux:

```sh
make build          # outputs ./gotepad
make build-windows  # cross-compiles ./gotepad.exe for Windows (amd64)
make clean          # removes build output
```

Windows (PowerShell):

```powershell
.\build.ps1         # outputs .\gotepad.exe
```
