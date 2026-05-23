BINARY      = p2p-chat
INSTALL_BIN  = $(HOME)/.local/bin
INSTALL_APPS = $(HOME)/.local/share/applications
INSTALL_DATA = $(HOME)/.local/share/$(BINARY)

.PHONY: build install uninstall clean

build:
	CGO_CXXFLAGS="-Wno-sfinae-incomplete -Wno-cpp" go build -o bin/$(BINARY) ./cmd/p2p-chat

install: build
	install -Dm755 bin/$(BINARY)           $(INSTALL_BIN)/$(BINARY)
	install -Dm644 assets/p2p-chat.desktop $(INSTALL_APPS)/p2p-chat.desktop
	install -Dm644 assets/icon.png         $(HOME)/.local/share/icons/hicolor/256x256/apps/p2p-chat.png
	find ui/qml -name "*.qml" | while read f; do \
		install -Dm644 "$$f" "$(INSTALL_DATA)/$$f"; \
	done

uninstall:
	rm -f $(INSTALL_BIN)/$(BINARY)
	rm -f $(INSTALL_APPS)/p2p-chat.desktop
	rm -f $(HOME)/.local/share/icons/hicolor/256x256/apps/p2p-chat.png
	rm -rf $(INSTALL_DATA)/ui

clean:
	rm -rf bin/
