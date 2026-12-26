# shellcheck shell=bash
# code-proof 用に、このシェルの PATH へ Lean と Python 3.11 以上を通す。bash と zsh の両方から source できる。
# シェルの設定ファイルは書き換えない。使い方: source .claude/code-proof/env.sh

code_proof_python_ok() {
  "$1" -c 'import sys; sys.exit(sys.version_info < (3, 11))' >/dev/null 2>&1
}

# macOS 標準の python3 は 3.9 のため、古いときだけ Homebrew などの python3 を優先する
if ! code_proof_python_ok python3; then
  for code_proof_dir in /opt/homebrew/bin /usr/local/bin; do
    if code_proof_python_ok "$code_proof_dir/python3"; then
      export PATH="$code_proof_dir:$PATH"
      break
    fi
  done
  unset code_proof_dir
fi

case ":$PATH:" in
  *":${ELAN_HOME:-$HOME/.elan}/bin:"*) ;;
  *) export PATH="${ELAN_HOME:-$HOME/.elan}/bin:$PATH" ;;
esac
