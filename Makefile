APP := gemtty
GO ?= go
CGO_ENABLED := 1
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
DESTDIR ?=
BUILD_DIR := bin
BUILD_BIN := $(BUILD_DIR)/$(APP)
ICON_SIZES := 16 32 48 64 128 256

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.2.0)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X gemtty/internal/version.Version=$(VERSION) -X gemtty/internal/version.Commit=$(COMMIT) -X gemtty/internal/version.BuildDate=$(BUILD_DATE)

FLANGE_REPO ?= https://github.com/Geraldoaf/flange.git
FLANGE_DIR ?= third_party/flange
FLANGE_LIB := $(FLANGE_DIR)/build/libflange.so
GHOSTTY_VT_LIB := third_party/libghostty-vt/lib/libghostty-vt.so
NPROC := $(shell nproc 2>/dev/null || echo 4)

.PHONY: all help flange check-deps build run init-shaders shaders install-bin install uninstall test clean icons check-desktop changelog

# Por padrão compila e instala apenas o binário no diretório de binários
# (~/.local/bin). Use "make install" para instalar também ícones e menu.
all: install-bin

help:
	@echo "Alvos disponíveis:"
	@echo "  all            Compila e instala o binário em \$$(BINDIR) (padrão)"
	@echo "  build          Compila o binário em $(BUILD_BIN)"
	@echo "  run            Compila e executa $(BUILD_BIN)"
	@echo "  test           Executa os testes (go test ./...)"
	@echo "  shaders        Regenera internal/gfx/spv/*.spv a partir de shaders/*.fs (requer glslc)"
	@echo "  init-shaders   Cria ~/.config/gemtty/shaders com template de exemplo"
	@echo "  flange         Baixa (se necessário) e compila o flange em $(FLANGE_DIR)"
	@echo "  check-deps     Verifica libghostty-vt e garante que libflange está compilada"
	@echo "  install-bin    Compila e instala apenas o binário em \$$(BINDIR)"
	@echo "  install        Compila e instala binário, ícones e entrada .desktop"
	@echo "  uninstall      Remove os arquivos instalados (preserva ~/.config/gemtty)"
	@echo "  icons          Regenera os PNGs do ícone a partir de packaging/gemtty.svg"
	@echo "  check-desktop  Valida o arquivo .desktop gerado"
	@echo "  changelog      Gera notas de release a partir dos commits semânticos"
	@echo "  clean          Remove $(BUILD_DIR)/ e o binário legado na raiz"
	@echo ""
	@echo "Variáveis:"
	@echo "  PREFIX=$(PREFIX)"
	@echo "  BINDIR=$(BINDIR)"
	@echo "  DESTDIR=$(DESTDIR)"
	@echo "  GO=$(GO)"
	@echo "  FLANGE_REPO=$(FLANGE_REPO)"
	@echo "  FLANGE_DIR=$(FLANGE_DIR)"

flange: $(FLANGE_LIB)

$(FLANGE_LIB):
	@if [ ! -f "$(FLANGE_DIR)/CMakeLists.txt" ]; then \
		command -v git >/dev/null 2>&1 || { echo "Erro: git não encontrado." >&2; exit 1; }; \
		echo "==> Clonando flange em $(FLANGE_DIR)"; \
		mkdir -p "$(dir $(FLANGE_DIR))"; \
		git clone --depth 1 "$(FLANGE_REPO)" "$(FLANGE_DIR)"; \
	fi
	@command -v cmake >/dev/null 2>&1 || { echo "Erro: cmake não encontrado." >&2; exit 1; }
	@echo "==> Compilando flange em $(FLANGE_DIR)/build"
	cmake -S "$(FLANGE_DIR)" -B "$(FLANGE_DIR)/build"
	cmake --build "$(FLANGE_DIR)/build" -j$(NPROC)

check-deps: $(FLANGE_LIB)
	@test -f "$(GHOSTTY_VT_LIB)" || { \
		echo "Erro: $(GHOSTTY_VT_LIB) não encontrado." >&2; \
		exit 1; \
	}

build: check-deps
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_BIN) ./cmd/gemtty

run: build
	./$(BUILD_BIN)

init-shaders: check-deps
	CGO_ENABLED=$(CGO_ENABLED) $(GO) run ./cmd/gemtty --init-shaders

# Regenera os SPIR-V embutidos das shaders padrão em internal/gfx/spv/.
shaders:
	@command -v glslc >/dev/null 2>&1 || { \
		echo "glslc não encontrado (instale shaderc)." >&2; exit 1; \
	}
	CGO_ENABLED=$(CGO_ENABLED) GEMTTY_GEN_SPV=1 $(GO) test ./internal/gfx -run TestGenerateBuiltinSPV
	@echo "Shaders SPIR-V regeneradas em internal/gfx/spv/"

# Compila e copia o binário para $(BINDIR) sem instalar ícones ou .desktop.
install-bin: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 755 "$(BUILD_BIN)" "$(DESTDIR)$(BINDIR)/$(APP)"
	@echo "Binário instalado em $(BINDIR)/$(APP)"

# Instala em ~/.local por padrão. Para instalar no sistema:
#   sudo make install PREFIX=/usr/local
install: build
	PREFIX="$(PREFIX)" BINDIR="$(BINDIR)" DESTDIR="$(DESTDIR)" ./scripts/install.sh --no-build

uninstall:
	PREFIX="$(PREFIX)" BINDIR="$(BINDIR)" DESTDIR="$(DESTDIR)" ./scripts/install.sh --uninstall

test: check-deps
	CGO_ENABLED=$(CGO_ENABLED) $(GO) test ./...

# Regenera os PNGs do ícone a partir de packaging/gemtty.svg.
icons:
	@command -v rsvg-convert >/dev/null 2>&1 || { \
		echo "rsvg-convert não encontrado (instale librsvg2-bin)." >&2; exit 1; \
	}
	@for size in $(ICON_SIZES); do \
		dir="packaging/icons/hicolor/$${size}x$${size}/apps"; \
		mkdir -p "$$dir"; \
		rsvg-convert -w $$size -h $$size packaging/gemtty.svg -o "$$dir/gemtty.png"; \
	done
	@cp packaging/icons/hicolor/256x256/apps/gemtty.png cmd/gemtty/assets/gemtty.png
	@echo "Ícones regenerados em packaging/icons e cmd/gemtty/assets/gemtty.png"

check-desktop:
	@command -v desktop-file-validate >/dev/null 2>&1 || { \
		echo "desktop-file-validate não encontrado (instale desktop-file-utils)." >&2; exit 1; \
	}
	@tmpdir=$$(mktemp -d); \
	sed -e "s|@EXEC@|$(BINDIR)/$(APP)|g" packaging/gemtty.desktop.in > "$$tmpdir/$(APP).desktop"; \
	desktop-file-validate "$$tmpdir/$(APP).desktop"; \
	rm -rf "$$tmpdir"

changelog:
	@./scripts/changelog.sh $(RANGE)

clean:
	rm -rf $(BUILD_DIR) $(APP)
