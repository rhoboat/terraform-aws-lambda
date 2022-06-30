#!/bin/bash

source /opt/gruntwork/bash-commons/log.sh

if [ "$PATCHER_INPUT_MANAGE_CLOUDWATCH_LOG_GROUP" = "1" ] ; then
  log_info "Nothing to do. CloudWatch log group will be created."

elif [ "$PATCHER_INPUT_MANAGE_CLOUDWATCH_LOG_GROUP" = "2" ] ; then
  VAR="$PATCHER_MODULE_ADDRESS.should_create_cloudwatch_log_group"

  for MODULE_FILE in *.tf; do
    BLOCK_FOUND=$(hcledit -f "$MODULE_FILE" block get "$PATCHER_MODULE_ADDRESS")

    if [[ "$BLOCK_FOUND" != "" ]]; then
      log_info "Setting the variable should_create_cloudwatch_log_group in file $MODULE_FILE to false..."
      hcledit attribute append "$VAR" 'false' --file "$MODULE_FILE" --update
      log_info "The module will not attempt to create the cloudwatch log group."
      break
    fi
  done

elif [ "$PATCHER_INPUT_MANAGE_CLOUDWATCH_LOG_GROUP" = "3" ] ; then
  SCRIPT_NAME="run_terraform_import.sh"
  log_info "Generating script $SCRIPT_NAME"

  cat <<EOF > $SCRIPT_NAME
#!/usr/bin/env bash

# In order to complete the upgrade to v0.16.0, execute this script.
# It will run "terraform import" in order to import your existing CloudWatch log group into the Terraform state.
# Note that this script requires AWS auth.

terraform init
FUNCTION_NAME=\$(terraform show -json | jq -r .values.outputs.function_name.value)

if [[ "\$FUNCTION_NAME" = "" || "\$FUNCTION_NAME" = "null" ]]; then
  echo "Could not find lambda function in state."
else
  echo "Importing CloudWatch log group into state"
  terraform import $PATCHER_MODULE_ADDRESS.aws_cloudwatch_log_group.log_aggregation[0] /aws/lambda/"\$FUNCTION_NAME"
  echo "Done"
fi

EOF
  chmod +x $SCRIPT_NAME
  log_info "Done generating script $SCRIPT_NAME"

else
  log_error "Invalid input: $PATCHER_INPUT_MANAGE_CLOUDWATCH_LOG_GROUP"
  exit 1
fi
