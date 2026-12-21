#!/bin/bash
set -e

APP_NAME="go-catandmouse"
BUILD_DIR="./build"
GITHUB_PAGES_DIR="./docs"
RECURSOS_DIR="./recursos"
VERSION_FILE="./VERSION"
README_FILE="./README.md"


#################################################################################
# 0. Ler e calcular a próxima versão (MAJOR.MINOR.PATCH)
#################################################################################
echo "Carregando versão..."

if [ -f "$VERSION_FILE" ]; then
    CLEAN_VERSION=$(tr -d '\r\n ' < "$VERSION_FILE")
    IFS='.' read -r MAJOR MINOR PATCH <<< "$CLEAN_VERSION"
else
    MAJOR=0; MINOR=0; PATCH=0
fi

PATCH=$((PATCH + 1))
VERSION="${MAJOR}.${MINOR}.${PATCH}"
LDFLAGS="-X github.com/gleberphant/go-cat-and-mouse/internal/globals.Versao=${VERSION}"

echo "Gerando build versão v${VERSION}..."

echo "Limpando builds anteriores..."
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/.tmp"

# Arquivo VERSION temporário com o número NOVO para incluir dentro dos pacotes
TMP_VERSION_FILE="${BUILD_DIR}/.tmp/VERSION"
echo "${VERSION}" > "${TMP_VERSION_FILE}"

#################################################################################
# 1. Compilar para Windows e compactar em ZIP
#################################################################################
echo "Compilando para Windows (v${VERSION})..."

rlpkg package --os windows \
    --name "${APP_NAME}-windows" \
    --version "${VERSION}" \
    --ldflags "${LDFLAGS}" \
    --out "${BUILD_DIR}/.windows" .

echo "- Copiando recursos..."
cp -rv "${RECURSOS_DIR}" "${BUILD_DIR}/.windows/"
cp -v "${README_FILE}" "${BUILD_DIR}/.windows/"
cp -v "${TMP_VERSION_FILE}" "${BUILD_DIR}/.windows/"

echo "- Compactando pasta..."
(cd "$BUILD_DIR/.windows" && zip -r "../${APP_NAME}-v${VERSION}-windows.zip" ".")

echo "- Limpando pasta temporária..."
rm -rf "${BUILD_DIR}/.windows"

#################################################################################
# 2. Compilar para WebAssembly (./docs/wasm/index.html)
#################################################################################
echo "Compilando para WebAssembly (v${VERSION})..."

rlpkg package --os js \
    --name "${APP_NAME}-wasm" \
    --version "${VERSION}" \
    --ldflags "${LDFLAGS}" \
    --data "${RECURSOS_DIR}" \
    --data "${README_FILE}" \
    --data "${TMP_VERSION_FILE}" \
    --out "${BUILD_DIR}/.wasm" .

echo "- Copiando README e VERSION..."
cp -v "${README_FILE}" "${BUILD_DIR}/.wasm/${APP_NAME}/"
cp -v "${TMP_VERSION_FILE}" "${BUILD_DIR}/.wasm/${APP_NAME}/"

echo "- Compactando pasta..."
(cd "${BUILD_DIR}/.wasm/${APP_NAME}" && zip -rv "../../${APP_NAME}-v${VERSION}-wasm.zip" ".")

echo "- Atualizando página do GitHub Pages (${GITHUB_PAGES_DIR}/wasm)..."
rm -rf "${GITHUB_PAGES_DIR}/wasm"
mv "${BUILD_DIR}/.wasm/${APP_NAME}" "${GITHUB_PAGES_DIR}/wasm"
rm -rf "${BUILD_DIR}/.wasm/"

#################################################################################
# 3. Compilar para Linux e compactar
#################################################################################
echo "Compilando para Linux (v${VERSION})..."

rlpkg package --os linux \
    --name "${APP_NAME}-linux" \
    --version "${VERSION}" \
    --ldflags "${LDFLAGS}" \
    --data "${RECURSOS_DIR}" \
    --data "${README_FILE}" \
    --data "${TMP_VERSION_FILE}" \
    --out "${BUILD_DIR}/.linux" .

echo "- Movendo arquivos para ${BUILD_DIR}..."
mv -v "${BUILD_DIR}/.linux/"* "${BUILD_DIR}/"

echo "- Limpando pastas temporárias..."
rm -rf "${BUILD_DIR}/.linux" "${BUILD_DIR}/.tmp"

#################################################################################
# 4. Salvar nova versão na raiz apenas após sucesso de todos os builds
#################################################################################
echo "${VERSION}" > "${VERSION_FILE}"

echo "Build v${VERSION} concluído com sucesso! Arquivos disponíveis em ${BUILD_DIR}:"
ls -lha "${BUILD_DIR}"