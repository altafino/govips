#!/usr/bin/env bash
# Build and install a pinned libvips release under /opt/vips-<version>.
# Distro packages stay untouched. Re-run is a no-op when that prefix exists.
set -euo pipefail

VERSION="${1:-8.19.0}"
PREFIX="${PREFIX:-/opt/vips-${VERSION}}"
TARBALL="vips-${VERSION}.tar.xz"
URL="https://github.com/libvips/libvips/releases/download/v${VERSION}/${TARBALL}"
# Published checksum for 8.19.0. Other versions must set VIPS_SHA256.
SHA256="${VIPS_SHA256:-a2eb91459bd12bbe25c5a76e186efb410f56291bec4b8939a40f80228c153464}"

if [[ -x "${PREFIX}/bin/vips" ]]; then
	echo "libvips ${VERSION} already installed at ${PREFIX}"
	exit 0
fi

if [[ "$(id -u)" -ne 0 ]]; then
	SUDO="sudo"
else
	SUDO=""
fi

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
cd "${work}"
curl -fsSL -o "${TARBALL}" "${URL}"
if [[ "${VERSION}" == "8.19.0" || -n "${VIPS_SHA256:-}" ]]; then
	echo "${SHA256}  ${TARBALL}" | sha256sum -c -
fi
tar -xf "${TARBALL}"
cd "vips-${VERSION}"

# deprecated=true keeps entry points govips still calls.
# modules=disabled links loaders into libvips so the prefix is relocatable.
CC="${CC:-gcc}" CXX="${CXX:-g++}" meson setup build \
	--prefix="${PREFIX}" \
	--buildtype=release \
	-Ddeprecated=true \
	-Dintrospection=disabled \
	-Dmodules=disabled
meson compile -C build
${SUDO} meson install -C build
echo "installed libvips ${VERSION} to ${PREFIX}"
echo "PKG_CONFIG_PATH=${PREFIX}/lib/x86_64-linux-gnu/pkgconfig:\$PKG_CONFIG_PATH"
echo "LD_LIBRARY_PATH=${PREFIX}/lib/x86_64-linux-gnu:\$LD_LIBRARY_PATH"
