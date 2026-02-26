.PHONY: build install clean
BINARY := sshelf
INSTALL_DIR ?= $(HOME)/go/bin

build:
	go build -ldflags "-s -w" -o $(BINARY) .

install: build
	mkdir -p $(INSTALL_DIR)
	mv $(BINARY) $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)
