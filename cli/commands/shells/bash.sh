# Recap shell integration — bash
# Source this in your ~/.bashrc:
#   source <(recap init bash)

_recap_preexec() {
  RECAP_CMD_START=$(perl -MTime::HiRes=time -e 'printf "%d\n", time()*1000')
  RECAP_CMD="$BASH_COMMAND"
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

trap '_recap_preexec' DEBUG

# Install precmd via PROMPT_COMMAND if not already present.
if [[ "$PROMPT_COMMAND" != *"_recap_precmd"* ]]; then
  PROMPT_COMMAND="_recap_precmd${PROMPT_COMMAND:+; $PROMPT_COMMAND}"
fi
