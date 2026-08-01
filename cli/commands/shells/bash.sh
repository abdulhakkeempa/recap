# Recap shell integration — bash
# Source this in your ~/.bashrc:
#   source <(recap init bash)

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
  # The DEBUG trap fires for every simple command, including those run inside
  # PROMPT_COMMAND itself.  We only want to capture the command the *user*
  # typed, so we ignore any DEBUG firing that happens after _recap_precmd has
  # already started (indicated by _RECAP_IN_PRECMD being set).
  [[ -n "$_RECAP_IN_PRECMD" ]] && return
  RECAP_CMD_START=$(_recap_ms)
  RECAP_CMD="$BASH_COMMAND"
}

_recap_precmd() {
  local exit_code=$?
  _RECAP_IN_PRECMD=1
  [[ -z "$RECAP_CMD" ]] && { unset _RECAP_IN_PRECMD; return; }
  recap record \
    --cmd "$RECAP_CMD" \
    --exit-code "$exit_code" \
    --cwd "$PWD" \
    --start-ms "$RECAP_CMD_START"
  unset RECAP_CMD RECAP_CMD_START _RECAP_IN_PRECMD
}

trap '_recap_preexec' DEBUG

# Install precmd via PROMPT_COMMAND if not already present.
if [[ "$PROMPT_COMMAND" != *"_recap_precmd"* ]]; then
  PROMPT_COMMAND="_recap_precmd${PROMPT_COMMAND:+; $PROMPT_COMMAND}"
fi
