# Recap shell integration — zsh
# Source this in your ~/.zshrc:
#   eval "$(recap init zsh)"

_recap_preexec() {
  RECAP_CMD_START=$(perl -MTime::HiRes=time -e 'printf "%d\n", time()*1000')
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
