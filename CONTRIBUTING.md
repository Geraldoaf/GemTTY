# Contribuindo com o Gemtty

Obrigado pelo interesse em contribuir com o Gemtty! Este guia resume como configurar o ambiente, organizar suas alterações e enviar Pull Requests.

## Pré-requisitos

- **Go** (versão compatível com o `go.mod`)
- **CGO habilitado** (`gcc` / `clang` e `pkg-config`)
- **CMake** e dependências de build da `libflange` (SDL3, Vulkan 1.3, FreeType, HarfBuzz, Fontconfig, e no Linux `wayland-client` e `libx11`)
- **`third_party/libghostty-vt`** presente no repositório
- *(Opcional)* **`glslc`** (pacote `shaderc`) caso queira regenerar os `.spv` embutidos das shaders
- *(Opcional)* **`rsvg-convert`** (`librsvg`) caso altere os ícones SVG

## Configurando o ambiente

```bash
git clone https://github.com/Geraldoaf/GemTTY.git
cd GemTTY

# Compila a libflange em third_party/flange/build (se necessário) e o Gemtty
make build

# Executa o binário compilado
make run

# Roda todos os testes
make test
```

Outros alvos úteis do `Makefile`:

- `make flange` — clona (se necessário) e compila a `libflange`.
- `make install-bin` — compila e instala apenas o binário em `~/.local/bin`.
- `make install` — instala binário, ícones e entrada `.desktop`.
- `make shaders` — regenera `internal/gfx/spv/*.spv` a partir de `shaders/*.fs`.
- `make changelog` — gera notas de release desde a última tag Git (aceita `RANGE=...`).

## Estrutura do projeto

- `cmd/gemtty/` — ponto de entrada da CLI (`--version`, `--init-shaders`), carregamento de fontes e assets embutidos.
- `internal/app/` — loop principal, gerenciamento de panes, grupos, atalhos, ações de config e renderização.
- `internal/config/` — leitura, validação e defaults de `~/.config/gemtty/config.json`.
- `internal/gfx/` — camada de abstração gráfica sobre a `libflange` (quads, texto, imagens, rounded clip, CSD hit-test, backdrop blur).
- `internal/layout/` — árvore de splits e cálculo de bounds dos panes.
- `internal/render/` — pipeline de renderização e hot-reload de shaders.
- `internal/session/` — sessão PTY local.
- `internal/terminal/` — seleção, scrollback, links, imagens/GIFs e protocolo de glifos.
- `internal/ui/` — sidebar, barra de título CSD, tela de Configurações, Cofre de senhas, busca e temas.
- `internal/vault/` — cofre criptografado local (`AES-256-GCM` + `PBKDF2`).
- `internal/version/` — metadados de versão injetados via `-ldflags`.
- `internal/vt/` — ponte CGO com `libghostty-vt`.
- `shaders/` — shaders GLSL de pós-processamento.

## Padrão de commits

O projeto segue **Conventional Commits** (commits semânticos), que também alimentam o script de changelog:

- `feat:` — nova funcionalidade (ex.: `feat(ui): add corner radius slider`)
- `fix:` — correção de bug (ex.: `fix(gfx): inherit parent clip radii`)
- `perf:` — melhoria de desempenho
- `refactor:` — refatoração sem mudança de comportamento
- `style:` — ajustes visuais/formatação
- `docs:` — documentação
- `ci:` — workflows e automações
- `chore:` — manutenção e releases

## Fluxo de Pull Request

1. Crie uma branch a partir de `main`:
   ```bash
   git checkout -b feat/minha-melhoria
   ```
2. Faça alterações focadas e mantenha o código modular.
3. Rode os testes e valide o build antes de abrir o PR:
   ```bash
   make test && make build
   ```
4. Se a mudança for visível ao usuário, adicione uma entrada na seção `## [Unreleased]` do `CHANGELOG.md`.
5. Abra o Pull Request descrevendo **o que** foi alterado e **como** testar.

## Versionamento e releases

O versionamento é semântico (`MAJOR.MINOR.PATCH`) e automático via `git describe` no `Makefile`:

1. Atualize `Version` em `internal/version/version.go` e promova `## [Unreleased]` para `## [X.Y.Z] - AAAA-MM-DD` no `CHANGELOG.md`.
2. Crie o commit e a tag anotada:
   ```bash
   git commit -m "chore(release): prepare vX.Y.Z"
   git tag -a vX.Y.Z -m "Gemtty vX.Y.Z"
   git push origin main --follow-tags
   ```
3. O workflow `.github/workflows/release.yml` cria automaticamente a GitHub Release usando a seção correspondente do `CHANGELOG.md`.

## Reportando bugs

Ao abrir uma issue, inclua sempre que possível:

- Versão (`./bin/gemtty --version`)
- Sistema operacional / distribuição Linux
- Compositor e sessão (`Wayland` ou `X11`, ex.: KWin, Hyprland, Sway, Mutter)
- GPU / driver Vulkan
- Modo de decoração (`Desktop` ou `Flange`) e `config.json` relevante (remova qualquer dado sensível)
- Passos para reproduzir e captura de tela, se ajudar
