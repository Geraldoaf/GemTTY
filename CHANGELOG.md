# Changelog

Todas as mudanças notáveis do Gemtty serão documentadas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e o projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.1.3] - 2026-12-28

### Adicionado
- Decoração de janela própria do **Flange (CSD)** opcional (`window_decorations`), com barra de título integrada e escolha do lado dos botões de ação (`window_buttons_position`: Esquerda ou Direita).
- Suporte nativo a arrastar e redimensionar pelas bordas no modo CSD via `SetCSDHitTest` da `libflange`.
- Controles independentes para **Arredondamento do terminal** (`corner_radius`) e **Arredondamento da janela** (`window_corner_radius`).
- Backdrop blur do compositor (Wayland/X11) recortado exatamente ao raio dos cantos externos da janela via `SetBackdropBlurEx`.

### Melhorado
- Modularização interna dos pacotes `app`, `gfx`, `terminal`, `ui` e `vt`.

## [0.1.1] - 2026-12-28

### Adicionado
- Novo design system **GhostShell** na interface (frame grafite, terminal well arredondado, tipografia **Space Grotesk / Geist / Geist Mono** com `fontWeight` e `letterSpacing` via `libflange`).
- Suporte a clipping com cantos arredondados (`BeginRoundedScissorMode`) em `internal/gfx`.
- Tela de **Configurações** em página inteira dentro do terminal well, centralizada, com seções em cards (`Geral`, `Shaders`, `Cores`, `Atalhos`) e toggles animados (`90ms` ease-out).
- Campo digitável para **Shell padrão** nas Configurações.
- Opção **Herdar diretório da sessão ativa** nas Configurações (`inherit_working_dir`).
- Opção **Cofre de senhas** opcional nas Configurações (`vault_enabled`), exibindo/ocultando o botão na sidebar.
- Opção **Agrupar sessões por diretório** nas Configurações (`auto_group_by_dir`) e suporte a desagrupar sessões arrastando para fora do grupo.
- Suporte a posicionar a **Sidebar** na **Esquerda** ou **Direita** (`sidebar_position`).
- Tela do **Cofre de senhas** em página inteira dentro do terminal well, com busca, visualização/cópia de segredos e **favoritos** (`favorite` em `vault.Entry` e filtro `Favoritas`).
- Janela flutuante compacta na base do terminal ao detectar prompt de senha, com busca rápida, favoritos no topo e botão **Abrir cofre**.
- **Backdrop blur nativo do compositor** (Wayland `ext_background_effect_manager_v1` / `org_kde_kwin_blur_manager` e X11 `_KDE_NET_WM_BLUR_BEHIND_REGION`) via `libflange`.
- Controle de **Taxa de quadros (FPS)** nas Configurações com padrão `Auto` (`target_fps = 0`, seguindo o refresh rate do monitor).
- Sistema de versionamento centralizado (`internal/version`), injeção via `-ldflags` no `Makefile`, flag `--version` e exibição da versão nas Configurações.

### Alterado
- Temas (`canario`, `catppuccin`, `tokyo-night`, `gruvbox`, `dracula`) passaram a atualizar tanto o terminal quanto os tokens semânticos da interface GhostShell.
- **Topbar removida** — a navegação de sessões usa exclusivamente a sidebar (ou modo oculto).
- Botão **Configurações** mantido sempre como o último item no rodapé da sidebar.
- Opacidade da janela agora se aplica também ao terminal well, cards, inputs, botões secundários, pills e sidebar.
- Sidebar integrada ao fundo contínuo do frame (removido divisor vertical e preenchimento duplicado).
- Largura padrão da sidebar ajustada para `228px`.

### Corrigido
- Hot reload de shaders na tela de Configurações (`pipeline.SyncShaders`).
- Scroll da tela de Configurações pulando ao chegar no fim (`tabMaxScroll` aplicado antes do desenho).
- Alinhamento vertical de texto em botões/pills usando `FontMetrics` com proteção contra métricas de fontes bitmap/emoji (`Noto Color Emoji`).
- Cantos pontudos do terminal well (herança automática de raios de clip em `BeginRoundedScissorMode`).
- Cálculo de largura de célula (`measureCellMetrics` com média de 10 caracteres em vez de `math.Ceil` em `"M"`).
- Debounce de `50ms` no resize do PTY (`TIOCSWINSZ`/`SIGWINCH`) para reduzir engasgos ao redimensionar a janela.
- Associação correta do `app_id` no Wayland para o ícone e entrada `.desktop`.

## [0.1.0] - 2026-12-26

### Adicionado
- Migração para `libflange` (Vulkan 1.3 / SDL3) e `libghostty-vt`.
- Suporte a decodificação e animação de GIFs no terminal.
- Cópia automática ao soltar seleção de texto com toast.
- Alternância entre estados da sidebar (fixa, fechada e automática).
- Carregamento de fallbacks Nerd Font em chunks e filtro de fontes monoespaçadas no seletor.
- Navegação entre panes com atalhos estilo Vim.

### Corrigido
- Instalação padrão do binário em `BINDIR`.
