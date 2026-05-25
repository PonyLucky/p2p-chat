BINARY      = p2p-chat
INSTALL_BIN  = $(HOME)/.local/bin
INSTALL_APPS = $(HOME)/.local/share/applications
INSTALL_DATA = $(HOME)/.local/share/$(BINARY)

TEST_PEER_DIR ?= /tmp/p2p-test-peer

.PHONY: build install uninstall clean check-deps vendor test firewall-prompt

vendor:
	go mod vendor
	sed -i '/#include <QVariantConstPointer>/d' vendor/github.com/mappu/miqt/qt6/gen_qvariant.cpp

check-deps:
	@pkg-config --exists Qt6Core 2>/dev/null || { echo "Error: Qt6 not found. Install qt6-base-dev (Debian/Ubuntu) or qt6-base (Arch)."; exit 1; }
	@pkg-config --atleast-version=6.4 Qt6Core 2>/dev/null || { \
		echo "Error: Qt6 >= 6.4 required, found $$(pkg-config --modversion Qt6Core)."; \
		echo "Ubuntu 22.04 ships Qt 6.2 — use Ubuntu 24.04 or a newer distro."; \
		exit 1; \
	}

build: check-deps
	CC="ccache gcc" CXX="ccache g++" CGO_CXXFLAGS="-Wno-sfinae-incomplete -Wno-cpp" go build -o bin/$(BINARY) ./cmd/p2p-chat

install: build firewall-prompt
	install -Dm755 bin/$(BINARY)           $(INSTALL_BIN)/$(BINARY)
	install -Dm644 assets/p2p-chat.desktop $(INSTALL_APPS)/p2p-chat.desktop
	install -Dm644 assets/icon.png         $(HOME)/.local/share/icons/hicolor/256x256/apps/p2p-chat.png
	find ui/qml -name "*.qml" | while read f; do \
		install -Dm644 "$$f" "$(INSTALL_DATA)/$$f"; \
	done
	find assets/icons -name "*.svg" | while read f; do \
		install -Dm644 "$$f" "$(INSTALL_DATA)/$$f"; \
	done
	find assets/audio -name "*.wav" -o -name "*.ref" | while read f; do \
		install -Dm644 "$$f" "$(INSTALL_DATA)/$$f"; \
	done

firewall-prompt:
	@if command -v ufw >/dev/null 2>&1 && sudo ufw status 2>/dev/null | grep -q "^Status: active"; then \
		if ! sudo ufw status 2>/dev/null | grep -q "7777"; then \
			printf "\nufw is active and port 7777 is not open. Open firewall ports for p2p-chat? [y/N] "; \
			read _ans; \
			case "$$_ans" in \
				[yY]*) \
					sudo ufw allow 7777/tcp; \
					sudo ufw allow 7778:7781/udp; \
					echo "ufw: ports opened.";; \
			esac; \
		fi; \
	elif command -v firewall-cmd >/dev/null 2>&1 && systemctl is-active --quiet firewalld 2>/dev/null; then \
		if ! sudo firewall-cmd --list-all 2>/dev/null | grep -q "7777"; then \
			printf "\nfirewalld is active and port 7777 is not open. Open firewall ports for p2p-chat? [y/N] "; \
			read _ans; \
			case "$$_ans" in \
				[yY]*) \
					sudo firewall-cmd --permanent --add-port=7777/tcp; \
					sudo firewall-cmd --permanent --add-port=7778-7781/udp; \
					sudo firewall-cmd --reload; \
					echo "firewalld: ports opened.";; \
			esac; \
		fi; \
	fi

uninstall:
	rm -f $(INSTALL_BIN)/$(BINARY)
	rm -f $(INSTALL_APPS)/p2p-chat.desktop
	rm -f $(HOME)/.local/share/icons/hicolor/256x256/apps/p2p-chat.png
	rm -rf $(INSTALL_DATA)/ui $(INSTALL_DATA)/assets

clean:
	rm -rf bin/

test: build
	@mkdir -p $(TEST_PEER_DIR)
	@[ -f $(TEST_PEER_DIR)/config.toml ] || \
		printf '[identity]\ndisplay_name = "Test Peer"\n\n[network]\nport = 7779\nrtp_port_base = 7780\n' \
		> $(TEST_PEER_DIR)/config.toml
	P2P_CHAT_CONFIG_DIR=$(TEST_PEER_DIR) ./bin/p2p-chat
