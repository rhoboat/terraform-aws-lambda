#!/usr/bin/env bash
#
# Script used by gruntwork-install to install the run-lambda-entrypoint entrypoint CLI. This should be installed in
# Docker containers used by Lambda.

set -e

readonly ENTRYPOINT_COMMAND=run-lambda-entrypoint

# Locate the directory in which this script is located
readonly SCRIPT_PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

function log {
  >&2 echo -e "$@"
}

# Check that the given binary is available on the PATH. If it's not, exit with an error.
function assert_is_installed {
  local -r name="$1"

  if ! command -v "$name" > /dev/null; then
    log "ERROR: The command '$name' is required by this script but is not installed or in the system's PATH."
    exit 1
  fi
}

function install_entrypoint {
  log 'Installing entrypoint command /usr/local/bin'
  cp "$SCRIPT_PATH"/bin/"$ENTRYPOINT_COMMAND" /usr/local/bin
  chmod +x /usr/local/bin/"$ENTRYPOINT_COMMAND"
}

function build_entrypoint {
  log 'Building entrypoint command'
  mkdir -p "$SCRIPT_PATH/bin"
  (cd "$SCRIPT_PATH" && CGO_ENABLED=0 go build -o "$SCRIPT_PATH"/bin/"$ENTRYPOINT_COMMAND" .)
}

function print_usage {
  log
  log "Usage: install.sh [OPTIONS]"
  log
  log "Installer script for installing and configuring the entrypoint script into containers used by Lambda."
  log
}

function run {
  while [[ $# -gt 0 ]]; do
    local key="$1"

    case "$key" in
      --help)
        print_usage
        exit
        ;;
      *)
        log "Unrecognized argument: $key"
        print_usage
        exit 1
        ;;
    esac

    shift
  done

  assert_is_installed "go"
  build_entrypoint "$trigger_directory"
  install_entrypoint
}

run "$@"
