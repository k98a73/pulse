#!/usr/bin/env bash
# code-proof(breeze)の実行環境を用意する。何度実行してもよい。macOS と Claude Code のクラウド環境で動く。
# 使い方: bash .claude/code-proof/setup.sh [preflight の追加引数。例: --semantics wp,sc]
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
skill="$here/../../.agents/skills/code-proof"
toolchain="$(tr -d '[:space:]' <"$skill/breeze/lean/lean-toolchain")" # 例: leanprover/lean4:v4.35.0
lean_version="${toolchain##*:v}"
elan_home="${ELAN_HOME:-$HOME/.elan}"
platform="$(uname -s)-$(uname -m)"

# チェックサムは GitHub Releases の digest。版を上げるときは一緒に更新する(手順は SOURCE.md)
elan_version=4.5.0
lean_pinned=4.35.0
lean_linux_x86_64_zst=7289597a44543246c9227b8cae501767e095ce17f6d448b95fc4a8dc97268f6d
lean_linux_x86_64_zip=c8531faaa4a93d5a4dae0c742cbc1bd42a2993594d02f93a9d629ebf299fb2c8

die() {
  echo "STOP  $*" >&2
  exit 1
}

work=""
trap '[[ -z "$work" ]] || rm -rf "$work"' EXIT

# download URL SHA256 FILE
download() {
  local actual
  echo "ダウンロード: $1"
  curl -fsSL --retry 3 -o "$3" "$1" || die "ダウンロードに失敗しました: $1"
  if command -v sha256sum >/dev/null; then
    actual="$(sha256sum "$3")"
  else
    actual="$(shasum -a 256 "$3")"
  fi
  [[ "${actual%% *}" == "$2" ]] || die "チェックサムが一致しません: $1 (期待値 $2、実際 ${actual%% *})"
}

install_elan() {
  local target sha
  case "$platform" in
    Linux-x86_64) target=x86_64-unknown-linux-gnu sha=797beeb1244d07a6887942f85b32b5c03339c5a69adbb24ffa6ca747eb6bd5e4 ;;
    Darwin-arm64) target=aarch64-apple-darwin sha=168e74a381e01c4d6d322f04dc72ab08fec416cbfb3aaa7805f209231f61acf6 ;;
    Darwin-x86_64) target=x86_64-apple-darwin sha=bc2d0b6e303237480fe03080469f758748775a3f84d84c979e6ecce0517f425e ;;
    *) die "$platform は未対応です。elan を手動で入れてください: https://github.com/leanprover/elan" ;;
  esac
  work="$(mktemp -d)"
  download "https://github.com/leanprover/elan/releases/download/v$elan_version/elan-$target.tar.gz" "$sha" "$work/elan.tar.gz"
  tar -xzf "$work/elan.tar.gz" -C "$work"
  "$work/elan-init" -y --no-modify-path --default-toolchain none
  rm -rf "$work"
  work=""
}

# elan が使う release.lean-lang.org はクラウドの既定の許可ドメインにないため、GitHub Releases から直接置く
install_lean_from_github() {
  local base="https://github.com/leanprover/lean4/releases/download/v$lean_version/lean-$lean_version-linux"
  [[ "$lean_version" == "$lean_pinned" ]] ||
    die "Lean $lean_version のチェックサムが未登録です。setup.sh の lean_pinned と lean_linux_x86_64_* を更新してください"
  mkdir -p "$elan_home/toolchains"
  work="$(mktemp -d "$elan_home/code-proof.XXXXXX")" # 最後の mv が同じファイルシステム内で済む場所
  if command -v zstd >/dev/null; then
    download "$base.tar.zst" "$lean_linux_x86_64_zst" "$work/lean.archive"
    mkdir "$work/unpacked"
    zstd -dc "$work/lean.archive" | tar -xf - -C "$work/unpacked"
  else
    echo "zstd がないため zip 版を使います"
    download "$base.zip" "$lean_linux_x86_64_zip" "$work/lean.archive"
    # zipfile は実行権限を復元しないため、自前で戻す(zip 版にシンボリックリンクは含まれない)
    python3 -I - "$work/lean.archive" "$work/unpacked" <<'PY'
import os, stat, sys, zipfile

with zipfile.ZipFile(sys.argv[1]) as archive:
    for info in archive.infolist():
        path = archive.extract(info, sys.argv[2])
        mode = stat.S_IMODE(info.external_attr >> 16)
        if mode and not info.is_dir():
            os.chmod(path, mode)
PY
  fi
  mv "$work/unpacked/lean-$lean_version-linux" "$toolchain_dir"
  rm -rf "$work"
  work=""
}

# shellcheck source=env.sh
source "$here/env.sh"
code_proof_python_ok python3 ||
  die "Python 3.11 以上が必要です(現在: $(python3 --version 2>&1 || true))。macOS なら brew install python3 で入ります"
echo "OK    $(python3 --version) ($(command -v python3))"

if ! command -v elan >/dev/null; then
  install_elan
fi
echo "OK    $(elan --version)"

toolchain_dir="$elan_home/toolchains/$(sed 's|/|--|g; s|:|---|g' <<<"$toolchain")"
if [[ ! -d "$toolchain_dir" ]]; then
  if [[ "$platform" == Linux-x86_64 ]]; then
    install_lean_from_github
  else
    elan toolchain install "$toolchain"
  fi
fi
lean_reported="$(elan run "$toolchain" lean --version)" || die "Lean を起動できません: $toolchain_dir"
echo "OK    $lean_reported"

# クラウドは root で動くので、env.sh を読まないシェルからも使えるように既定の PATH へリンクを置く
if [[ "$platform" == Linux-* && -w /usr/local/bin ]]; then
  for tool in elan lake lean; do
    [[ -e "/usr/local/bin/$tool" ]] || ln -sf "$elan_home/bin/$tool" "/usr/local/bin/$tool"
  done
fi

bash "$skill/scripts/preflight.sh" --lane breeze "$@"

echo
echo "Lean を使うシェルでは、先に次を実行してください: source .claude/code-proof/env.sh"
