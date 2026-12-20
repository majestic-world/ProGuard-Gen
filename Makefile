ifeq ($(shell go env GOOS),windows)
BIN := ProGuard Gen.exe
ARCH := $(shell go env GOARCH)
RESOURCE := rsrc_windows_$(ARCH).syso
else
BIN := proguard-gen
endif

ifeq ($(OS),Windows_NT)
RUN := cmd.exe /D /C call ".\$(BIN)"
# Git Bash must pass these switches to cmd.exe without converting them to paths.
export MSYS2_ARG_CONV_EXCL := /D;/C
else
RUN := ./"$(BIN)"
endif
.PHONY: build run
.DELETE_ON_ERROR:

build: $(RESOURCE)
	go build -o "$(BIN)" .

run: build
	$(RUN)

ifneq ($(RESOURCE),)
# Run the icon generator on the host, even when building for another architecture.
$(RESOURCE): export GOOS := $(shell go env GOHOSTOS)
$(RESOURCE): export GOARCH := $(shell go env GOHOSTARCH)
$(RESOURCE): assets/icon.ico Makefile
	go run github.com/tc-hib/go-winres@v0.3.3 simply --icon "$<" --manifest none --arch $(ARCH)
endif
