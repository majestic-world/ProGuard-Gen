BIN := proguard-gen
ifeq ($(OS),Windows_NT)
BIN := $(BIN).exe
endif
.PHONY: build run

build:
	go build -o "$(BIN)" .

run: build
	./$(BIN)
