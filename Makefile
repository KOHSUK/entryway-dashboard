PI_USER ?= kosuke
PI_HOST ?= 192.168.1.13
PI_KEY  ?= ~/.ssh/rasipberry-pi
PI_DIR  ?= ~/Projects/entryway-dashboard
BINARY  := dashboard

build:
	GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY) .

deploy: build
	ssh -i $(PI_KEY) $(PI_USER)@$(PI_HOST) "mkdir -p $(PI_DIR)"
	scp -i $(PI_KEY) $(BINARY) config.yaml $(PI_USER)@$(PI_HOST):$(PI_DIR)/

run: deploy
	ssh -i $(PI_KEY) $(PI_USER)@$(PI_HOST) "cd $(PI_DIR) && ./$(BINARY)"

clean:
	rm -f $(BINARY)

.PHONY: build deploy run clean
