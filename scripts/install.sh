#!/bin/sh
# Instala a última versão do Nummo (Linux e macOS) em ~/.local/bin.
#
#   curl -fsSL https://raw.githubusercontent.com/danielharrisonlf/nummo/main/scripts/install.sh | sh
#
# Variáveis opcionais: NUMMO_INSTALL_DIR (destino do binário), NUMMO_VERSION (ex.: v0.2.0; padrão: última),
# NUMMO_DOWNLOAD_URL (base alternativa dos arquivos: espelho ou teste local). Os nomes legados
# FINFLOW_INSTALL_DIR, FINFLOW_VERSION e FINFLOW_DOWNLOAD_URL (antes FinFlow) valem quando os novos
# não estão definidos.
set -eu

NUMMO_INSTALL_DIR="${NUMMO_INSTALL_DIR:-${FINFLOW_INSTALL_DIR:-}}"
NUMMO_VERSION="${NUMMO_VERSION:-${FINFLOW_VERSION:-}}"
NUMMO_DOWNLOAD_URL="${NUMMO_DOWNLOAD_URL:-${FINFLOW_DOWNLOAD_URL:-}}"

REPO="danielharrisonlf/nummo"
INSTALL_DIR="${NUMMO_INSTALL_DIR:-$HOME/.local/bin}"
if [ -n "${NUMMO_DOWNLOAD_URL:-}" ]; then
  BASE_URL="${NUMMO_DOWNLOAD_URL%/}"
elif [ -n "${NUMMO_VERSION:-}" ]; then
  BASE_URL="https://github.com/$REPO/releases/download/$NUMMO_VERSION"
else
  BASE_URL="https://github.com/$REPO/releases/latest/download"
fi

fail() {
  echo "nummo: $*" >&2
  exit 1
}

case "$(uname -s)" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *) fail "sistema não suportado: $(uname -s). No Windows, use scripts/install.ps1." ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  aarch64 | arm64) arch="arm64" ;;
  *) fail "arquitetura não suportada: $(uname -m)" ;;
esac
# Terminal rodando sob Rosetta num Mac Apple Silicon: prefira o binário nativo.
if [ "$os" = "darwin" ] && [ "$arch" = "amd64" ] &&
  [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = "1" ]; then
  arch="arm64"
fi

asset="nummo-$os-$arch.tar.gz"

download() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then
    wget -q "$1" -O "$2"
  else
    fail "instale curl ou wget"
  fi
}

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

echo "Baixando $asset..."
download "$BASE_URL/$asset" "$tmp/$asset" || fail "não foi possível baixar $BASE_URL/$asset"

if download "$BASE_URL/checksums.txt" "$tmp/checksums.txt" 2>/dev/null; then
  expected="$(grep " $asset\$" "$tmp/checksums.txt" | cut -d' ' -f1)"
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$tmp/$asset" | cut -d' ' -f1)"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)"
  else
    actual=""
  fi
  if [ -n "$expected" ] && [ -n "$actual" ] && [ "$expected" != "$actual" ]; then
    fail "checksum SHA-256 não confere para $asset"
  fi
fi

tar -xzf "$tmp/$asset" -C "$tmp"
mkdir -p "$INSTALL_DIR"
mv "$tmp/nummo" "$INSTALL_DIR/nummo"
chmod +x "$INSTALL_DIR/nummo"
if [ "$os" = "darwin" ]; then
  xattr -d com.apple.quarantine "$INSTALL_DIR/nummo" 2>/dev/null || true
fi

echo "Nummo instalado em $INSTALL_DIR/nummo ($("$INSTALL_DIR/nummo" version 2>/dev/null || echo 'versão desconhecida'))"

# Instalação anterior com o nome legado (antes FinFlow): o comando finflow passa a abrir o Nummo, para
# atalhos e configurações de MCP que apontam para ele continuarem funcionando com os mesmos dados.
if [ -e "$INSTALL_DIR/finflow" ] || [ -L "$INSTALL_DIR/finflow" ]; then
  ln -sf nummo "$INSTALL_DIR/finflow"
  echo "O comando finflow (nome antigo) agora abre o Nummo."
fi
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    echo ""
    echo "Adicione $INSTALL_DIR ao PATH (por exemplo, no ~/.bashrc ou ~/.zshrc):"
    echo "  export PATH=\"$INSTALL_DIR:\$PATH\""
    ;;
esac
echo ""
echo "Para começar: nummo   (abre http://localhost:3333)"
echo "Com dados de exemplo: nummo serve --seed"
