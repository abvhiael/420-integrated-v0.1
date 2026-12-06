#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
    echo "usage: $0 OUTPUT_DIRECTORY" >&2
    exit 2
fi
if [ "$(uname -s):$(uname -m)" != Linux:x86_64 ] ||
   [ "$(gcc -dumpfullversion)" != 14.2.0 ] ||
   [ "$(ld --version | sed -n '1s/.* //p')" != 2.44 ]; then
    echo "required toolchain: x86_64 Linux, GCC 14.2.0, binutils 2.44" >&2
    exit 2
fi

source_directory=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$1"
out=$(CDPATH= cd -- "$1" && pwd)
# Nim includes its absolute source path in internal runtime type names.
# Use a fixed path across independent builds and fail securely on contention.
scratch=/tmp/random420-native-build
if ! mkdir -m 700 "$scratch"; then
    echo "native build staging unavailable: $scratch" >&2
    exit 2
fi
export LC_ALL=C
export SOURCE_DATE_EPOCH=1794557459
trap 'rm -rf "$scratch"' EXIT
trap 'exit 1' HUP INT TERM
commit=4083170f19ec8dba15604bf0d443b5d852d634d6
nim_sha=942e047879fd81193b2ff3c105436a0c5016800c4e97864f90039ae204f89ded
cd "$scratch"
curl --fail --silent --show-error --location --retry 3 --output nim.tar.xz \
    https://nim-lang.org/download/nim-2.2.0-linux_x64.tar.xz
printf '%s  nim.tar.xz\n' "$nim_sha" | sha256sum --check
tar -xf nim.tar.xz
export PATH="$scratch/nim-2.2.0/bin:$PATH"
git init -q constantine
git -C constantine fetch -q --depth 1 https://github.com/mratsim/constantine "$commit"
git -C constantine checkout -q --detach FETCH_HEAD
test "$(git -C constantine rev-parse HEAD)" = "$commit"
cd constantine
nim c --skipUserCfg:on --skipParentCfg:on --path:. --cc:gcc --threads:on --tlsEmulation=off -d:danger --panics:on -d:noSignalHandler \
    --mm:arc -d:useMalloc --noMain --app:lib --nimMainPrefix:ctt_init_ \
    --passC:-fPIC --passC:-fno-semantic-interposition --passC:-falign-functions=64 \
    --passC:-fmerge-all-constants --verbosity:0 --hints:off --warnings:off \
    --parallelBuild:2 --nimcache:"$scratch/nim-cache" --out:"$scratch/libconstantine.so" \
    bindings/lib_constantine.nim
cp "$scratch/libconstantine.so" "$out/libconstantine.so"
gcc -Wall -Wextra -Werror -O2 -fPIC -fvisibility=hidden -fstack-protector-strong \
    -D_FORTIFY_SOURCE=3 -shared -Iinclude "$source_directory/backend420.c" \
    -L"$out" -lconstantine -Wl,-z,defs,-z,relro,-z,now,-rpath,'$ORIGIN' \
    -pthread -o "$out/librandom420.so"
cp LICENSE-APACHEv2 "$out/constantine-LICENSE-APACHE"
cp LICENSE-MIT "$out/constantine-LICENSE-MIT"
{
    printf 'Constantine 0.2.0 source %s\n' "$commit"
    printf 'Nim archive SHA-256 %s\n' "$nim_sha"
    nim --version
    gcc --version
    ld --version
    getconf GNU_LIBC_VERSION
    (cd "$source_directory" && sha256sum build.sh backend420.c timing420.c)
    cd "$out"
    sha256sum librandom420.so libconstantine.so
} > "$out/native-build-identity.txt"
gcc -Wall -Wextra -Werror -O2 "$source_directory/timing420.c" \
    -L"$out" -lrandom420 -lm -Wl,-rpath,'$ORIGIN' -o "$out/random420-timing"
(cd "$out" && sha256sum random420-timing) >> "$out/native-build-identity.txt"
