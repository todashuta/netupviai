DESCRIBE_TAG = $(shell git describe --tags)
VERSION = $(DESCRIBE_TAG)

default: test

test:
	go test ./...

lint:
	go vet ./...
	@echo ""
	golint ./...

cyclo:
	-gocyclo -top 10 -avg .

report:
	@echo "misspell"
	@find . -name \*.go | xargs misspell
	@echo ""
	-gocyclo -over 14 -avg .
	@echo ""
	go vet ./...
	@echo ""
	golint ./...

exe: netupviai.exe

release: clean zip
.PHONY: release

zip: netupviai-$(VERSION).zip

clean:
	go clean
	rm -f netupviai-v*.zip

.PHONY: test lint cyclo report zip

netupviai-$(VERSION).zip: netupviai.exe
	zip -r9 netupviai-$(VERSION).zip netupviai.exe UPDATE.bat RESTORE.bat

netupviai.exe:
	GOOS=windows GOARCH=386 go build -ldflags="-X main.version=$(VERSION)"
