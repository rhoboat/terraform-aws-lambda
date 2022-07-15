#!/usr/bin/env bash

source /opt/gruntwork/bash-commons/log.sh

NEW_TERRAFORM_VERSION=">= 1.0"

# Look for the required_version attribute in any of the module files
for MODULE_FILE in *.tf; do
  CURRENT_TERRAFORM_VERSION=$(hcledit -f "$MODULE_FILE" attribute get terraform.required_version)

  if [[ $CURRENT_TERRAFORM_VERSION != "" ]]; then
    log_info "required_version found in $MODULE_FILE and will be updated"
    break
  fi
done

# If the required_version attribute was found, update it
if [[ $CURRENT_TERRAFORM_VERSION != "" ]]; then
  tfupdate terraform -v "$NEW_TERRAFORM_VERSION" "$MODULE_FILE"
  log_info "required_version in $MODULE_FILE updated to $NEW_TERRAFORM_VERSION"
else
  log_info "no required_version found in module - no action needed"
fi
