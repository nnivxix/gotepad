$env:CGO_ENABLED = '0'
goui build -config goui.toml -target windows/amd64 -o dist/gotepad.exe
