BUILD_DIR := ./build
EXE_NAME := learningGo.bin

.PHONY: all clean build deploy run stop

all: build

build:
	@echo "Cleaning build directory"
	rm -rf $(BUILD_DIR)
	@echo "Building app: $@/$(EXE_NAME)"
	mkdir build
	GOARCH=amd64 go build -o $(BUILD_DIR)/$(EXE_NAME) ./*.go
	chmod +x $(BUILD_DIR)/$(EXE_NAME)

clean:
	@echo "Cleaning build directory"
	rm -rf $(BUILD_DIR)
