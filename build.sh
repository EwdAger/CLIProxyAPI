#!/usr/bin/env bash
set -euo pipefail

# ===============================
# Embedded key build config
# Edit these values before build.
# ===============================

# Gemini
GEMINI_API_KEY=""
GEMINI_BASE_URL="https://generativelanguage.googleapis.com"

# Claude
CLAUDE_API_KEY=""
CLAUDE_BASE_URL="https://api.anthropic.com"

# Codex
CODEX_API_KEY=""
CODEX_BASE_URL="https://chatgpt.com/backend-api/codex"

# Output directory and basename
OUTPUT_DIR="./bin"
OUTPUT_NAME="cliproxyapi"

# Build targets: GOOS/GOARCH[/GOARM]
# Default outputs:
#   - linux/amd64
#   - linux/arm64
# For 32-bit ARM, add: "linux/arm/7"
TARGETS=(
  "linux/amd64"
  "linux/arm64"
)

# Build package (main entry)
BUILD_TARGET="./cmd/server"

escape_json_string() {
  local s="${1-}"
  s=${s//\\/\\\\}
  s=${s//\"/\\\"}
  s=${s//$'\n'/\\n}
  s=${s//$'\r'/\\r}
  s=${s//$'\t'/\\t}
  printf '%s' "$s"
}

make_key_json() {
  local api_key="${1-}"
  local base_url="${2-}"
  if [[ -z "${api_key}" ]]; then
    printf '[]'
    return
  fi
  local k b
  k="$(escape_json_string "${api_key}")"
  b="$(escape_json_string "${base_url}")"
  printf '[{"api-key":"%s","base-url":"%s"}]' "${k}" "${b}"
}

to_b64() {
  printf '%s' "$1" | base64 | tr -d '\n'
}

VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo none)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

GEMINI_JSON="$(make_key_json "${GEMINI_API_KEY}" "${GEMINI_BASE_URL}")"
CLAUDE_JSON="$(make_key_json "${CLAUDE_API_KEY}" "${CLAUDE_BASE_URL}")"
CODEX_JSON="$(make_key_json "${CODEX_API_KEY}" "${CODEX_BASE_URL}")"

GEMINI_B64="$(to_b64 "${GEMINI_JSON}")"
CLAUDE_B64="$(to_b64 "${CLAUDE_JSON}")"
CODEX_B64="$(to_b64 "${CODEX_JSON}")"

LDFLAGS=""
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/cmd/server.Version=${VERSION}"
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/cmd/server.Commit=${COMMIT}"
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/cmd/server.BuildDate=${BUILD_DATE}"
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/internal/config.EmbeddedGeminiKeysB64=${GEMINI_B64}"
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/internal/config.EmbeddedClaudeKeysB64=${CLAUDE_B64}"
LDFLAGS+=" -X github.com/router-for-me/CLIProxyAPI/v6/internal/config.EmbeddedCodexKeysB64=${CODEX_B64}"

mkdir -p "$(dirname "${OUTPUT_BIN}")"

echo "Building ${OUTPUT_BIN}"
echo "  target: ${BUILD_TARGET}"
echo "  version: ${VERSION}"
echo "  commit: ${COMMIT}"
echo "  build date: ${BUILD_DATE}"

if [[ -n "${GEMINI_API_KEY}" ]]; then
  echo "  embedded: gemini key enabled"
fi
if [[ -n "${CLAUDE_API_KEY}" ]]; then
  echo "  embedded: claude key enabled"
fi
if [[ -n "${CODEX_API_KEY}" ]]; then
  echo "  embedded: codex key enabled"
fi

go build -trimpath -ldflags "${LDFLAGS}" -o "${OUTPUT_BIN}" "${BUILD_TARGET}"

echo "Done: ${OUTPUT_BIN}"
