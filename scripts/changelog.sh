#!/usr/bin/env bash
set -euo pipefail

# Gera notas de release em Markdown a partir de commits semânticos.
# Uso:
#   ./scripts/changelog.sh            # desde a última tag até HEAD
#   ./scripts/changelog.sh v0.1.0..HEAD

RANGE="${1:-}"
if [[ -z "$RANGE" ]]; then
  LAST_TAG="$(git describe --tags --abbrev=0 2>/dev/null || true)"
  if [[ -n "$LAST_TAG" ]]; then
    RANGE="${LAST_TAG}..HEAD"
  else
    RANGE="HEAD"
  fi
fi

commits="$(git log "$RANGE" --no-merges --pretty=format:'%s (%h)' 2>/dev/null || true)"
if [[ -z "$commits" ]]; then
  echo "Nenhum commit encontrado em ${RANGE}."
  exit 0
fi

feat=""
fix=""
perf=""
other=""

while IFS= read -r line; do
  [[ -z "$line" ]] && continue
  case "$line" in
    feat:*|feat\(*)
      feat+="- ${line}"$'\n'
      ;;
    fix:*|fix\(*)
      fix+="- ${line}"$'\n'
      ;;
    perf:*|perf\(*|refactor:*|refactor\(*|style:*|style\(*)
      perf+="- ${line}"$'\n'
      ;;
    *)
      other+="- ${line}"$'\n'
      ;;
  esac
done <<< "$commits"

echo "## Notas de mudança (${RANGE})"
echo

if [[ -n "$feat" ]]; then
  echo "### Adicionado"
  printf '%s\n' "$feat"
fi
if [[ -n "$fix" ]]; then
  echo "### Corrigido"
  printf '%s\n' "$fix"
fi
if [[ -n "$perf" ]]; then
  echo "### Melhorias"
  printf '%s\n' "$perf"
fi
if [[ -n "$other" ]]; then
  echo "### Outros"
  printf '%s\n' "$other"
fi
