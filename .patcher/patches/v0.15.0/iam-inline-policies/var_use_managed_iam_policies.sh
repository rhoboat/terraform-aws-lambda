#!/bin/bash
# Script to add variable "use_managed_iam_policies" to the module.

# Using the inputs section is a temporary workaround, since we don't yet support confirmation of proceeding to apply patch at the Patch Engine level.
# See issue on the patcher repo #349 for more context.

# Set the input to "false"
#   - does not enable using Managed IAM policies
#   - avoids downtime
# Set the input to "true"
#   - chooses to enable and use the Managed IAM policies
#   - there will be downtime as per the release notes: https://github.com/gruntwork-io/terraform-aws-lambda/releases/tag/v0.15.0
# Set the input to anything else
#   - the default value is false
#   - fall back to the "false" flow

source /opt/gruntwork/bash-commons/log.sh

if [ "$PATCHER_INPUT_USE_MANAGED_IAM_POLICIES" = true ] ; then
  log_info "Not adding new code & no changes to apply!"
  log_info "User opted to use Managed IAM policies."
  log_warn "Note that you might observe some downtime on applying these changes to your infrastructure."

  log_info "Done."
else
  ATTRIBUTE="$PATCHER_MODULE_ADDRESS.use_managed_iam_policies"
  # Look for the block containing the module resource address ($PATCHER_MODULE_ADDRESS) in any of the files
  # It is expected to be found only main.tf for Terraform
  for MODULE_FILE in *.tf; do
    BLOCK_FOUND=$(hcledit -f "$MODULE_FILE" block get "$PATCHER_MODULE_ADDRESS")

    if [[ $BLOCK_FOUND != "" ]]; then
      log_info "Block found in $MODULE_FILE and will be updated"

      log_info "Adding the attribute $ATTRIBUTE to the module in file $MODULE_FILE..."

      hcledit attribute append "$ATTRIBUTE" 'false' --file "$MODULE_FILE" --update

      log_info "The module won't use inline policies for IAM roles."
      log_info "Update finished! There are no further actions for this patch."
      log_info "These changes are not expected to cause downtime on deployment."
      log_info "Done."

      break
    fi
  done
fi

log_info "Patch execution finished."
