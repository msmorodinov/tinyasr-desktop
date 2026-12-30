#!/bin/sh
# Собирает tasr-bin и кладёт его вместе с моделями в ресурсы приложения.
# Запускать перед mygo build.
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64)
    TARGET=darwin-arm64 LIBS=
    # Та же минимальная macOS, что у приложения: иначе движок соберётся под текущую.
    export MACOSX_DEPLOYMENT_TARGET=13.0 ;;
  Linux-x86_64) TARGET=linux-amd64 LIBS="-lpthread -lm -ldl" ;;
  Linux-aarch64) TARGET=linux-arm64 LIBS="-lpthread -lm -ldl" ;;
  *) echo "unsupported system: $(uname -sm)" >&2; exit 1 ;;
esac
DEST="$HERE/../resources/$TARGET"
SRC="$HERE/.build/tinyasr"
REV=c2e03f26442ab2e4b9e14c3919a85eede2f86d84
HF=https://huggingface.co/TelegramMessenger/TinyASR/resolve/0b8ad96c026b90e3d47e20fa2b3d7b0c87a68239/models
CACHE="$HERE/.build"
mkdir -p "$CACHE" "$DEST/models"
if [ ! -d "$SRC/.git" ]; then
  git clone -q --filter=blob:none --sparse --no-checkout https://github.com/dkaraush/tinyasr.git "$SRC"
  git -C "$SRC" sparse-checkout set src include
  git -C "$SRC" checkout -q --detach "$REV"
fi
if [ "$(git -C "$SRC" rev-parse HEAD)" != "$REV" ] || [ -n "$(git -C "$SRC" status --porcelain)" ]; then
  echo "Expected clean TinyASR $REV at $SRC" >&2
  exit 1
fi

model() {
  file="$CACHE/$1.gz"
  if [ ! -f "$file" ]; then
    curl --proto '=https' --proto-redir '=https' -fsSL --retry 3 "$HF/$1.gz" -o "$file.part"
    mv "$file.part" "$file"
  fi
  if [ "$(shasum -a 256 "$file" | cut -d' ' -f1)" != "$2" ]; then
    echo "SHA-256 mismatch: $file" >&2
    exit 1
  fi
  gzip -dc "$file" > "$DEST/models/$1.part"
  mv "$DEST/models/$1.part" "$DEST/models/$1"
}
model en-ru-uk.tzf 5215d4e6c90b9c119f1267862d83833ba5b6ea9c28c5df4ebefe4265e26f2f53
model silero_vad.onnx 4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13

# This revision has no external crates.
cargo build --offline --release --features c-api --manifest-path "$SRC/Cargo.toml"
cc -O2 -I"$SRC/include" "$HERE/tasr.c" "$SRC/target/release/libtinyasr.a" $LIBS -o "$DEST/tasr-bin"
echo "OK: $DEST"
