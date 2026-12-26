#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
ENV=""
COMMAND=""
ARGUMENTS=""

# Extract the environment from the parameters
while (( "$#" )); do
  case "$1" in
    -e|--env)
      if [ -n "$2" ] && [ "${2:0:1}" != "-" ]; then
        ENV="$2"
        shift 2
      else
        echo "Error: Argument for $1 is missing" >&2
        exit 1
      fi
      ;;
    *)
      # Store the first argument as the command,
      # and the rest as additional arguments.
      if [ -z "$COMMAND" ]; then
        COMMAND="$1"
      else
        ARGUMENTS="$ARGUMENTS $1"
      fi
      shift
      ;;
  esac
done

# Check that the environment is specified
if [ -z "$ENV" ]; then
  echo "Error: Missing environment flag" >&2
  exit 1
fi

# shellcheck disable=SC2086
(cd "${SCRIPT_DIR}/../terraform" &&
  (terraform workspace select "${ENV}" || terraform workspace new "${ENV}") &&
  terraform "$COMMAND" -var-file="environments/${ENV}.tfvars" $ARGUMENTS
)