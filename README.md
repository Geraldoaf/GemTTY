<p align="center">
  <img src="packaging/gemtty.svg" alt="Gemtty" width="96" />
</p>

<h1 align="center">Gemtty</h1>

**Português (BR)** | [English](README.en.md)

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)
![Flange](https://img.shields.io/badge/flange-Vulkan%201.3%20%2B%20SDL3-E32636?style=flat-square)
![libghostty-vt](https://img.shields.io/badge/VT-libghostty--vt-4B5563?style=flat-square)
![License](https://img.shields.io/badge/License-Apache%202.0-blue?style=flat-square)

Emulador de terminal em Go construído com `flange` (Vulkan 1.3 + SDL3), `libghostty-vt` (via CGO) e `pty`, focado em produtividade com tiling nativo, imagens inline, GIFs animados e shaders GLSL/SPIR-V com hot-reload.

---

## 🖼️ Capturas de Tela

| Sem shader | Com shader (`crt.fs`) |
| :---: | :---: |
| ![Gemtty sem shader](docs/screenshots/no-shader.png) | ![Gemtty com shader crt.fs](docs/screenshots/with-shader.png) |

---

## ✨ Principais Recursos

- **Emulação VT de alta performance:** motor baseado em `libghostty-vt` via CGO.
- **Renderização GPU com `flange` (Vulkan 1.3 + SDL3):** transparência real, *backdrop blur* nativo do compositor (Wayland/X11), seleção de GPU (integrada/dedicada), FPS automático acompanhando o refresh rate do monitor, imagens inline (`OSC 1337` e Kitty `\x1b_G`) e suporte a GIFs animados.
- **Abas, grupos e tiling BSP:** agrupamento automático por diretório opcional, desagrupamento de sessões e divisão de painéis estilo Hyprland (*dwindle*) com *vim motions* e redimensionamento arrastando a divisória.
- **Interface configurável:** barra lateral posicionável à esquerda ou à direita (com estados automática, fixa aberta ou fechada), decoração de janela opcional do Flange (CSD com botões à esquerda/direita e arredondamento independente da janela e do terminal), Cofre de senhas (*Vault*) opcional com favoritos e janela flutuante em prompts de senha, busca no scrollback, cópia automática ao selecionar texto e menu de configurações integrado (`Ctrl + ,`).
- **Shaders GLSL com hot-reload:** 13 shaders padrão pré-compiladas em SPIR-V embutidas em `internal/gfx/spv/` (funcionam sem `glslc`) e tradução automática para Vulkan 1.3 com compilação via `glslc` para shaders customizadas (`docs/SHADER_API.md`).

---

## 🚀 Como Compilar e Executar

### Pré-requisitos
- **Go 1.27+** com **CGO habilitado** (`CGO_ENABLED=1`) e compilador C
- **`git`** e **`cmake`** (usados automaticamente pelo `make` para baixar e compilar o `flange` de https://github.com/Geraldoaf/flange em `third_party/flange`)
- **Linux** com **Vulkan 1.3+**, **SDL3**, **HarfBuzz**, **Fontconfig**, **FreeType** e **librsvg** (e compositor ativo para transparência real)
- **`third_party/libghostty-vt`** (incluso no repositório)
- **Opcionais:**
  - `glslc` (`shaderc`) para compilar shaders customizadas ou rodar `make shaders`
  - `rsvg-convert` (`librsvg2-bin`) para `make icons`
  - `desktop-file-validate` (`desktop-file-utils`) para `make check-desktop`

### Passo a passo

```bash
# Clonar o repositório
git clone https://github.com/Geraldoaf/GemTty.git
cd GemTty

# Verificar se libghostty-vt e libflange estão disponíveis
make check-deps

# (Opcional) Criar ~/.config/gemtty/shaders com um template de shader
make init-shaders

# Compilar e executar
make run

# Apenas compilar o binário em bin/gemtty
make build

# Rodar os testes
make test
```

### Instalar no menu de aplicativos

O projeto inclui um `Makefile` e o script `scripts/install.sh` para compilar,
instalar o binário, os ícones e a entrada `.desktop` no menu do sistema.

#### Alvos do Makefile

| Comando | O que faz |
| :--- | :--- |
| `make` ou `make all` | Compila e instala o binário em `~/.local/bin` (equivale a `make install-bin`) |
| `make help` | Lista todos os alvos e variáveis disponíveis |
| `make flange` | Baixa (se necessário) e compila o `flange` em `third_party/flange` |
| `make check-deps` | Verifica `libghostty-vt` e garante que `libflange.so` está compilada |
| `make build` | Compila o binário em `bin/gemtty` |
| `make run` | Compila e executa `bin/gemtty` |
| `make test` | Executa `CGO_ENABLED=1 go test ./...` |
| `make changelog` | Gera/atualiza o `CHANGELOG.md` com base no histórico de commits |
| `make shaders` | Regenera `internal/gfx/spv/*.spv` a partir de `shaders/*.fs` (requer `glslc`) |
| `make init-shaders` | Cria `~/.config/gemtty/shaders` com um template de shader |
| `make install-bin` | Compila e instala apenas o binário em `$(BINDIR)` |
| `make install` | Compila e instala binário, ícones e entrada `.desktop` |
| `make uninstall` | Remove os arquivos instalados (preserva `~/.config/gemtty`) |
| `make icons` | Regenera os PNGs do ícone a partir de `packaging/gemtty.svg` |
| `make check-desktop` | Valida o arquivo `.desktop` gerado |
| `make clean` | Remove `bin/` e o binário legado na raiz |

#### Destino da instalação

```bash
# Instalação por usuário em ~/.local (não precisa de sudo)
make install

# Instalação para todos os usuários
sudo make install PREFIX=/usr/local

# Prefixo customizado
make install PREFIX=/opt/gemtty

# Staging para empacotamento (não altera o sistema)
make install DESTDIR=/tmp/gemtty-pkg PREFIX=/usr/local
```

Variáveis aceitas pelo `Makefile`:

| Variável | Padrão | Descrição |
| :--- | :--- | :--- |
| `PREFIX` | `$(HOME)/.local` | Prefixo de instalação |
| `BINDIR` | `$(PREFIX)/bin` | Diretório onde o binário é instalado |
| `DESTDIR` | vazio | Diretório de staging para empacotamento |
| `GO` | `go` | Comando do Go usado na compilação |
| `FLANGE_REPO` | `https://github.com/Geraldoaf/flange.git` | Repositório Git usado para baixar o `flange` |
| `FLANGE_DIR` | `third_party/flange` | Diretório onde o `flange` é clonado e compilado |

O alvo padrão `make` já instala o binário em `~/.local/bin`. Use `make install`
quando também quiser ícones e a entrada no menu de aplicativos. Para conferir a
versão compilada, execute `./bin/gemtty --version`. Para escolher outro
diretório de binários:

```bash
make BINDIR="$HOME/bin"
make install BINDIR="$HOME/bin"
```

#### Script de instalação

O script pode ser usado diretamente, sem o `Makefile`:

```bash
./scripts/install.sh                 # compila e instala em ~/.local
./scripts/install.sh --no-build      # usa o binário já compilado
./scripts/install.sh --uninstall     # remove a instalação
./scripts/install.sh --help          # mostra todas as opções
```

Opções:

| Opção | Descrição |
| :--- | :--- |
| `--no-build` | Não compila; usa o `bin/gemtty` existente (ou `./gemtty` legado) |
| `--uninstall` | Remove binário, ícones e entrada `.desktop` |
| `-h`, `--help` | Mostra a ajuda |

Variáveis de ambiente aceitas pelo script:

| Variável | Padrão | Descrição |
| :--- | :--- | :--- |
| `PREFIX` | `$HOME/.local` | Prefixo de instalação |
| `BINDIR` | `$PREFIX/bin` | Diretório do binário |
| `DATADIR` | `$PREFIX/share` | Diretório de dados (ícones e `.desktop`) |
| `DESTDIR` | vazio | Diretório de staging para empacotamento |

Depois procure por **Gemtty** no menu de aplicativos. A entrada usa o caminho
absoluto do binário, então funciona mesmo quando `~/.local/bin` não está no
`PATH`. No KDE, o script também atualiza o cache do menu automaticamente.

---

## ⌨️ Atalhos

| Atalho | Ação |
| :--- | :--- |
| `Ctrl + ,` ou `Ctrl + Shift + +` | Abrir / fechar configurações (`Esc` fecha) |
| `Ctrl + Shift + T` | Nova aba |
| `Ctrl + Shift + G` | Novo grupo customizado (duplo clique na Sidebar para renomear) |
| `Ctrl + Shift + L` | Alternar grupo entre modo Abas e modo Tiling |
| `Ctrl + Shift + B` | Alternar sidebar: automática → fixa aberta → fechada fixa |
| `Ctrl + Shift + Enter` / `Ctrl + Shift + D` | Dividir painel (*dwindle*) |
| `Ctrl + Alt + Setas` ou `Ctrl + Alt + H/J/K/L` | Mover foco entre painéis (vim motions) |
| `Ctrl + Alt + Shift + Setas` ou `Ctrl + Alt + Shift + H/J/K/L` | Redimensionar painéis (ou arrastar a divisória) |
| `Ctrl + Shift + E` | Inverter eixo do split (horizontal / vertical) |
| `Ctrl + Shift + X` | Inverter a ordem dos painéis no split |
| `Alt + Shift + Setas` ou `Alt + Shift + H/J/K/L` | Trocar posição (*swap*) com o painel vizinho |
| `Ctrl + Shift + Z` | Zoom no painel focado |
| `Ctrl + Shift + W` | Fechar painel ou aba |
| `Ctrl + Tab` / `Ctrl + Shift + Tab` | Próxima aba / aba anterior |
| `Ctrl + 1..9` | Ir direto para a aba |
| `Ctrl + Shift + C` | Copiar texto selecionado para o clipboard |
| `Ctrl + Shift + V` | Colar do clipboard |
| `Ctrl + Shift + F` | Abrir / fechar busca no scrollback |
| `Ctrl + Shift + P` | Abrir / fechar cofre (*Vault*) |
| `Ctrl + =` / `Ctrl + -` / `Ctrl + 0` | Aumentar / diminuir / resetar tamanho da fonte |
| `Shift + PageUp` / `Shift + PageDown` | Rolar o scrollback para cima / baixo |
| `Ctrl + Shift + S` / `Ctrl + Shift + Alt + S` | Avançar / voltar shader |
| `Ctrl + Shift + R` | Recarregar `config.json` e recompilar shader ativa |
| `Ctrl + Shift + ↑` / `↓` | Aumentar / diminuir opacidade do fundo |

Ao soltar o botão esquerdo após selecionar texto com o mouse, o conteúdo é copiado automaticamente para o clipboard e um aviso aparece na tela (configurável por `copy_on_select`).

---

## ⚙️ Configuração

O arquivo de configuração fica em `~/.config/gemtty/config.json`:

```json
{
  "theme": "",
  "font_family": "",
  "font_size": 18,
  "line_height": 1.0,
  "background_opacity": 0.88,
  "blur": false,
  "target_fps": 0,
  "prefer_discrete_gpu": false,
  "session_ui": "sidebar",
  "sidebar_position": "left",
  "sidebar_default_state": "auto-hide",
  "window_decorations": true,
  "window_buttons_position": "right",
  "corner_radius": 12,
  "window_corner_radius": 12,
  "vault_enabled": false,
  "auto_group_by_dir": true,
  "pane_gap": 6,
  "pane_border_size": 2,
  "cursor_style": "block",
  "scrollback_lines": 10000,
  "copy_on_select": true,
  "shaders": ["cursor_smear.fs"]
}
```

- `font_family`: nome da família no sistema (ex.: `"MesloLGS Nerd Font Mono"`) ou caminho para `.ttf`/`.otf` (vazio usa a fonte embutida).
- `line_height`: multiplicador de altura de linha (padrão `1.0`).
- O menu `Ctrl+,` lista apenas as fontes monoespaçadas instaladas na máquina; a lista suspensa tem rolagem pelo mouse.
- Fallback automático: Nerd Fonts instaladas são descobertas e carregadas em blocos, priorizando ícones de distribuição, branch e linguagens (Arch Linux, Git, Go, Python, Rust etc.), mesmo que a fonte principal seja outra.
- `session_ui`: `"sidebar"` ou `"none"`.
- `sidebar_position`: lado onde a barra lateral fica posicionada (`"left"` ou `"right"`).
- `sidebar_default_state`: estado inicial da sidebar (`"auto-hide"`, `"pinned"` ou `"closed"`).
- `window_decorations`: `true` usa a decoração nativa do Desktop; `false` usa a decoração própria do Flange (CSD). Requer reiniciar para aplicar.
- `window_buttons_position`: lado dos botões minimizar, maximizar e fechar no modo Flange (`"left"` ou `"right"`).
- `corner_radius`: raio em pixels dos cantos internos do terminal (`0` = reto).
- `window_corner_radius`: raio em pixels dos cantos externos da janela no modo Flange (`0` = reto).
- `target_fps`: `0` (Auto — segue o refresh rate do monitor) ou limite manual de FPS (aplica ao reiniciar).
- `prefer_discrete_gpu`: escolhe entre GPU integrada (`false`) ou dedicada (`true`).
- `vault_enabled`: habilita o Cofre de senhas (*Vault*) na barra lateral e no menu flutuante em prompts de senha.
- `auto_group_by_dir`: agrupa automaticamente novas sessões pelo diretório de trabalho atual.
- `blur`: ativa desfoque nativo do compositor (*backdrop blur* em Wayland/X11) atrás da janela translúcida (combinado com `background_opacity`).
- `copy_on_select`: copia automaticamente ao soltar o mouse após selecionar texto (padrão `true`).
- `scrollback_lines`: quantidade de linhas mantidas no histórico de rolagem (padrão `10000`).
- Shaders personalizadas (`.glsl` ou `.fs`) podem ser colocadas em `~/.config/gemtty/shaders/` (requer `glslc` para compilação em tempo de execução). Veja detalhes em [docs/SHADER_API.md](docs/SHADER_API.md).

---

## 🗺️ Roadmap

- [x] Emulação VT de alta performance com `libghostty-vt`
- [x] Renderização GPU com `flange` (Vulkan 1.3 + SDL3)
- [x] Imagens inline (`OSC 1337`, Kitty Graphics) e GIFs animados
- [x] Abas, agrupamento por diretório e tiling BSP estilo Hyprland
- [x] Gemtty Shader API v1 com SPIR-V embutido e hot-reload
- [x] Seleção de texto com mouse, cópia automática e busca no scrollback
- [x] Temas de cores customizáveis e fallback de fontes (Nerd Fonts / emojis)
- [ ] Sessões SSH nativas (`internal/session`)
- [ ] Releases pré-compiladas para Linux

---

## 🤝 Contribuindo

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) para diretrizes de contribuição, commits semânticos e fluxo de desenvolvimento. O histórico de alterações está disponível em [CHANGELOG.md](CHANGELOG.md).

---

## 📄 Licença

Distribuído sob a licença [Apache-2.0](LICENSE).
