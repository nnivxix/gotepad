BINARY := gotepad
GOUI := goui
CONFIG := goui.toml

.PHONY: build build-windows package-mac clean

build:
	$(GOUI) build -config $(CONFIG) -target darwin/arm64 -o dist/$(BINARY)-darwin-arm64

build-windows:
	$(GOUI) build -config $(CONFIG) -target windows/amd64 -o dist/$(BINARY).exe

package-mac: build
	$(GOUI) package -config $(CONFIG) -target darwin/arm64 -binary dist/$(BINARY)-darwin-arm64 -o dist/Gotepad.app

clean:
	rm -rf dist
