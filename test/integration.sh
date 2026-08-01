#!/usr/bin/env bash
# Integration tests for the recap CLI.
#
# Usage:
#   RECAP_BIN=./recap test/integration.sh
#
# The script is intentionally self-contained (no test framework required) and
# works on any POSIX-ish system with bash ≥ 4.  Every assertion calls `fail`
# which prints a clear message and exits 1 so CI surfaces the exact failure.
#
# Test coverage:
#   1. recap start          — creates lock + session metadata
#   2. recap record         — appends command events (simulates shell hooks)
#   3. recap stop           — finalises session and releases lock
#   4. recap export         — produces markdown, html, and txt files whose
#                             content is verified against the recorded commands
#   5. recap init           — prints shell hook code for bash and zsh
#   6. Shell hook timestamp — _recap_ms() never emits an empty or non-numeric value

set -euo pipefail

# ── helpers ──────────────────────────────────────────────────────────────────

RECAP_BIN="${RECAP_BIN:-./recap}"
PASS=0
FAIL=0

pass() { echo "  PASS  $1"; (( PASS++ )) || true; }
fail() { echo "  FAIL  $1"; (( FAIL++ )) || true; exit 1; }

assert_exit0() {
  local label="$1"; shift
  if "$@"; then pass "$label"; else fail "$label — expected exit 0, got $?"; fi
}

assert_exit_nonzero() {
  local label="$1"; shift
  if ! "$@" 2>/dev/null; then pass "$label"; else fail "$label — expected non-zero exit"; fi
}

assert_file_exists() {
  local label="$1" path="$2"
  [[ -f "$path" ]] && pass "$label" || fail "$label — file not found: $path"
}

assert_file_contains() {
  local label="$1" path="$2" pattern="$3"
  grep -q "$pattern" "$path" \
    && pass "$label" \
    || fail "$label — pattern '$pattern' not found in $path"
}

assert_file_not_empty() {
  local label="$1" path="$2"
  [[ -s "$path" ]] && pass "$label" || fail "$label — file is empty: $path"
}

# ── setup ─────────────────────────────────────────────────────────────────────

if [[ ! -x "$RECAP_BIN" ]]; then
  echo "error: binary not found or not executable: $RECAP_BIN" >&2
  exit 1
fi

RECAP_HOME=$(mktemp -d)
export HOME="$RECAP_HOME"          # store reads ~/.recap, so redirect home
PROJECT="ci-test-$$"
EXPORT_DIR="$RECAP_HOME/.recap/exports"

echo "recap binary : $RECAP_BIN"
echo "test home    : $RECAP_HOME"
echo "project      : $PROJECT"
echo ""
echo "── 1. start ─────────────────────────────────────────────────────────────"

assert_exit0 "recap start succeeds" \
  "$RECAP_BIN" start "$PROJECT"

assert_file_exists "active.lock created" \
  "$RECAP_HOME/.recap/active.lock"

assert_file_exists "session.json created" \
  "$RECAP_HOME/.recap/sessions/$PROJECT/session.json"

assert_file_contains "active.lock contains project name" \
  "$RECAP_HOME/.recap/active.lock" "$PROJECT"

echo ""
echo "── 2. recap start while already active must fail ────────────────────────"

assert_exit_nonzero "duplicate start rejected" \
  "$RECAP_BIN" start "other-project"

echo ""
echo "── 3. record ────────────────────────────────────────────────────────────"

NOW_MS=$(date +%s%3N 2>/dev/null)
case "$NOW_MS" in *N*) NOW_MS=$(( $(date +%s) * 1000 )) ;; esac

assert_exit0 "record ls" \
  "$RECAP_BIN" record --cmd "ls -la" --exit-code 0 --cwd "/tmp" --start-ms "$NOW_MS"

assert_exit0 "record failing command" \
  "$RECAP_BIN" record --cmd "false" --exit-code 1 --cwd "/tmp" --start-ms "$NOW_MS"

assert_exit0 "record with spaces in cmd" \
  "$RECAP_BIN" record --cmd "echo hello world" --exit-code 0 --cwd "/home/user" --start-ms "$NOW_MS"

EVENTS_FILE="$RECAP_HOME/.recap/sessions/$PROJECT/events.jsonl"
assert_file_exists "events.jsonl created" "$EVENTS_FILE"

LINES=$(wc -l < "$EVENTS_FILE" | tr -d ' ')
[[ "$LINES" -ge 4 ]] \
  && pass "events.jsonl has ≥ 4 lines (1 session_start + 3 commands)" \
  || fail "events.jsonl has only $LINES lines — expected ≥ 4"

assert_file_contains "ls command recorded" "$EVENTS_FILE" "ls -la"
assert_file_contains "false command recorded" "$EVENTS_FILE" "false"
assert_file_contains "echo command recorded" "$EVENTS_FILE" "echo hello world"

echo ""
echo "── 4. record is no-op without active session ────────────────────────────"
# Temporarily rename the lock file to simulate no active session.
mv "$RECAP_HOME/.recap/active.lock" "$RECAP_HOME/.recap/active.lock.bak"
assert_exit0 "record no-ops without active session" \
  "$RECAP_BIN" record --cmd "should-not-appear" --exit-code 0 --cwd "/tmp" --start-ms "$NOW_MS"
grep -q "should-not-appear" "$EVENTS_FILE" \
  && fail "no-op guard failed — command was recorded without active session" \
  || pass "command not recorded when no session active"
mv "$RECAP_HOME/.recap/active.lock.bak" "$RECAP_HOME/.recap/active.lock"

echo ""
echo "── 5. stop ──────────────────────────────────────────────────────────────"

assert_exit0 "recap stop succeeds" \
  "$RECAP_BIN" stop

[[ ! -f "$RECAP_HOME/.recap/active.lock" ]] \
  && pass "active.lock removed after stop" \
  || fail "active.lock still present after stop"

assert_file_contains "session.json has stopped_at" \
  "$RECAP_HOME/.recap/sessions/$PROJECT/session.json" "stopped_at"

echo ""
echo "── 6. stop without active session must fail ─────────────────────────────"

assert_exit_nonzero "stop without session rejected" \
  "$RECAP_BIN" stop

echo ""
echo "── 7. export (markdown) ─────────────────────────────────────────────────"

assert_exit0 "export markdown" \
  "$RECAP_BIN" export "$PROJECT" --format markdown

MD_FILE=$(find "$EXPORT_DIR" -name "${PROJECT}*.md" | head -1)
assert_file_exists   "markdown file created"            "$MD_FILE"
assert_file_not_empty "markdown file is not empty"      "$MD_FILE"
assert_file_contains "markdown contains project name"   "$MD_FILE" "$PROJECT"
assert_file_contains "markdown contains ls command"     "$MD_FILE" "ls -la"
assert_file_contains "markdown contains echo command"   "$MD_FILE" "echo hello world"
assert_file_contains "markdown contains exit code"      "$MD_FILE" "exit"
assert_file_contains "markdown has shell field"         "$MD_FILE" "Shell"
assert_file_contains "markdown has working directory"   "$MD_FILE" "Working directory"

echo ""
echo "── 8. export (html) ─────────────────────────────────────────────────────"

assert_exit0 "export html" \
  "$RECAP_BIN" export "$PROJECT" --format html

HTML_FILE=$(find "$EXPORT_DIR" -name "${PROJECT}*.html" | head -1)
assert_file_exists    "html file created"            "$HTML_FILE"
assert_file_not_empty "html file is not empty"       "$HTML_FILE"
assert_file_contains  "html contains project name"   "$HTML_FILE" "$PROJECT"
assert_file_contains  "html contains ls command"     "$HTML_FILE" "ls -la"
assert_file_contains  "html has doctype or html tag" "$HTML_FILE" "<html"

echo ""
echo "── 9. export (txt) ──────────────────────────────────────────────────────"

assert_exit0 "export txt" \
  "$RECAP_BIN" export "$PROJECT" --format txt

TXT_FILE=$(find "$EXPORT_DIR" -name "${PROJECT}*.txt" | head -1)
assert_file_exists    "txt file created"            "$TXT_FILE"
assert_file_not_empty "txt file is not empty"       "$TXT_FILE"
assert_file_contains  "txt contains ls command"     "$TXT_FILE" "ls -la"

echo ""
echo "── 10. export unknown format must fail ──────────────────────────────────"

assert_exit_nonzero "unknown format rejected" \
  "$RECAP_BIN" export "$PROJECT" --format pdf

echo ""
echo "── 11. recap init ───────────────────────────────────────────────────────"

BASH_HOOKS=$("$RECAP_BIN" init bash)
echo "$BASH_HOOKS" | grep -q "_recap_preexec" \
  && pass "bash hooks contain _recap_preexec" \
  || fail "bash hooks missing _recap_preexec"
echo "$BASH_HOOKS" | grep -q "_recap_precmd" \
  && pass "bash hooks contain _recap_precmd" \
  || fail "bash hooks missing _recap_precmd"
echo "$BASH_HOOKS" | grep -q "PROMPT_COMMAND" \
  && pass "bash hooks wire PROMPT_COMMAND" \
  || fail "bash hooks missing PROMPT_COMMAND"
echo "$BASH_HOOKS" | grep -q "trap.*DEBUG" \
  && pass "bash hooks set DEBUG trap" \
  || fail "bash hooks missing DEBUG trap"

ZSH_HOOKS=$("$RECAP_BIN" init zsh)
echo "$ZSH_HOOKS" | grep -q "_recap_preexec" \
  && pass "zsh hooks contain _recap_preexec" \
  || fail "zsh hooks missing _recap_preexec"
echo "$ZSH_HOOKS" | grep -q "add-zsh-hook" \
  && pass "zsh hooks use add-zsh-hook" \
  || fail "zsh hooks missing add-zsh-hook"

assert_exit_nonzero "unsupported shell rejected" \
  "$RECAP_BIN" init fish

echo ""
echo "── 12. shell hook timestamp (_recap_ms) ─────────────────────────────────"
# Extract and eval only the _recap_ms function body — stop before the
# trap/PROMPT_COMMAND lines so the DEBUG trap is never installed.
RECAP_MS_DEF=$("$RECAP_BIN" init bash | awk '/^_recap_preexec\(\)/{exit} {print}')
TS=$(bash -c "${RECAP_MS_DEF}"$'\n_recap_ms')
[[ -n "$TS" ]] \
  && pass "_recap_ms produces non-empty output" \
  || fail "_recap_ms produced empty output"
[[ "$TS" =~ ^[0-9]+$ ]] \
  && pass "_recap_ms output is numeric ($TS)" \
  || fail "_recap_ms output is not numeric: '$TS'"
[[ "$TS" -gt 1000000000000 ]] \
  && pass "_recap_ms value looks like a Unix millisecond timestamp" \
  || fail "_recap_ms value too small to be a ms timestamp: $TS"

echo ""
echo "── cleanup ──────────────────────────────────────────────────────────────"
rm -rf "$RECAP_HOME"

echo ""
echo "══════════════════════════════════════════════════════"
echo "  Results: $PASS passed, $FAIL failed"
echo "══════════════════════════════════════════════════════"

[[ "$FAIL" -eq 0 ]]
