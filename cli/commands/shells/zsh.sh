# Recap shell integration — zsh
# Source this in your ~/.zshrc:
#   eval "$(recap init zsh)"

# Portable millisecond timestamp: uses GNU date on Linux, falls back to
# second-precision on macOS/BSD (avoids requiring perl Time::HiRes).
_recap_ms() {
  local t
  t=$(date +%s%3N 2>/dev/null)
  case "$t" in
    *N*) printf '%s000' "$(date +%s)" ;;
    *)   printf '%s' "$t" ;;
  esac
}

_recap_preexec() {
  RECAP_CMD_START=$(_recap_ms)
  RECAP_CMD="$1"
}

_recap_precmd() {
  local exit_code=$?
  [[ -z "$RECAP_CMD" ]] && return
  recap record \
    --cmd "$RECAP_CMD" \
    --exit-code "$exit_code" \
    --cwd "$PWD" \
    --start-ms "$RECAP_CMD_START"
  unset RECAP_CMD RECAP_CMD_START
}

autoload -Uz add-zsh-hook
add-zsh-hook preexec _recap_preexec
add-zsh-hook precmd _recap_precmd
