BINARY := gotepad

.PHONY: build build-windows clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/gotepad

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o $(BINARY).exe ./cmd/gotepad

clean:
	rm -f $(BINARY) $(BINARY).exe
