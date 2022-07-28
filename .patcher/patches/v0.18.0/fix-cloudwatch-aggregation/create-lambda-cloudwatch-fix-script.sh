#!/usr/bin/env bash

source /opt/gruntwork/bash-commons/log.sh

# This patch will generate a script to help migrate over to v0.18.0. The script will:
# - run terraform init -upgrade
# - run terraform state rm for the old log group, so Terraform doesn't destroy it when we finish the update
# - try to import a log group from the us-east-1 region
# - create a log group if it doesn't exist yet (Lambda@edge works with CloudFront only in the us-east-1 region)
# - remind you to finish the update by running terraform apply
#
# What to expect?
# - We've discovered the bug with the CloudWatch Log Groups here: https://github.com/gruntwork-io/terraform-aws-lambda/issues/112
# - This bug will be fixed with a separate and newer patch and release for this module.
# - This patch will not try to fix the bug
# - But it will try to prevent any destroys of your infrastructure to ensure a smoother upgrade to v0.18.0.
#
# How to run this script?
# - as an authenticated AWS user by using a tool such as aws-vault, or passing in your AWS credentials
# - e.g. `aws-vault exec <your-profile> -- ./fix_lambda_edge_cloudwatch_log_groups.sh`
# - You need to have jq installed on the system where this script will be executed.

SCRIPT_NAME="fix_lambda_edge_cloudwatch_log_groups.sh"

cat <<EOF > $SCRIPT_NAME
#!/usr/bin/env bash

if ! command -v jq &> /dev/null; then
  echo "[PATCHER] jq could not be found. Please install jq as this script needs it to execute successfully."
  echo "[PATCHER] You can download jq from here: https://stedolan.github.io/jq/download/"
  exit
fi

# This prefix is set by the underlying module, and is not configurable, so we can hardcode the value. For context, please refer to:
# https://github.com/gruntwork-io/terraform-aws-lambda/blob/3a17f65abf10be43ee83bf217b64fb8fa0a0af12/modules/lambda-edge/main.tf#L95
DEFAULT_CLOUDWATCH_PREFIX="/aws/lambda/us-east-1."

LOG_GROUP_ADDRESS="aws_cloudwatch_log_group.log_aggregation[0]"
TEMP_STATE_JSON="temp_state.json"

echo "[PATCHER] Running terraform init"
terraform init -upgrade

# Remove old group from terraform state so when we apply the new module version, Terraform doesn't destroy it
echo "[PATCHER] Running terraform state show"
CURRENT_CREATED_LOGS_GROUP=\$(terraform state show "$PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS")

if [[ "\$CURRENT_CREATED_LOGS_GROUP" != "" ]]; then
  terraform state rm "$PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS"

  echo "[PATCHER] Patcher has removed $PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS from the Terraform state. You can still find it via the AWS UI in the us-east-1 region under the name $PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS"
  echo "[PATCHER] Continuing ..."
else
  echo "[PATCHER] Could not find a CloudWatch Log Group with the name $PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS to remove from the Terraform state."
  echo "[PATCHER] Continuing ..."
fi

echo "[PATCHER] Saving Terraform state into a temp file to get the new CloudWatch Log Group name"
terraform show -json > "./\$TEMP_STATE_JSON"
LOG_GROUP_NAME=\$(cat < "./\$TEMP_STATE_JSON" | jq --raw-output '.values.root_module.child_modules[] | select(.address == "module.lambda_edge") | .resources[] | select(.address == "module.lambda_edge.aws_lambda_function.function").values.function_name')

NEW_LOG_GROUP_NAME="\$DEFAULT_CLOUDWATCH_PREFIX\$LOG_GROUP_NAME"

echo "[PATCHER] New CloudWatch Log Group name is \$NEW_LOG_GROUP_NAME"
echo "[PATCHER] Removing \$TEMP_STATE_JSON as no longer needed."
rm "\$TEMP_STATE_JSON"

# The only region in which lambda@edge function will work is us-east-1.
# For context see: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/edge-functions-restrictions.html#lambda-at-edge-function-restrictions
AWS_REGION="us-east-1"

echo "[PATCHER] Trying to import the new CloudWatch Log Group \$NEW_LOG_GROUP_NAME in case it has been auto-created by Lambda@edge"
LOG_GROUP_RESPONSE=\$(aws logs describe-log-groups --log-group-name-prefix "\$NEW_LOG_GROUP_NAME" --region "\$AWS_REGION")

LOG_GROUP_ALREADY_EXISTS=\$(echo \$LOG_GROUP_RESPONSE | jq --raw-output '.logGroups[]')

if [[ \$LOG_GROUP_ALREADY_EXISTS != "" ]]; then
  if terraform import "$PATCHER_MODULE_ADDRESS.\$LOG_GROUP_ADDRESS" "\$NEW_LOG_GROUP_NAME"; then
    echo "[PATCHER] The CloudWatch Log Group \$NEW_LOG_GROUP_NAME has been found in the \$AWS_REGION region and imported successfully."
    echo "[PATCHER] Continuing ..."
  else
    echo "[PATCHER] Terraform did not find \$NEW_LOG_GROUP_NAME CloudWatch Log Group to import in the \$AWS_REGION region."
    echo "[PATCHER] When you run terraform apply for this module @ v0.18.0, it will create the necessary log group for you."
  fi
else
  echo "[PATCHER] No CloudWatch Log Group \$NEW_LOG_GROUP_NAME found to import in the \$AWS_REGION region."
  echo "[PATCHER] Continuing..."
fi

echo "[PATCHER] To finish this update to v0.18.0, please run terraform apply"
EOF

chmod +x fix_lambda_edge_cloudwatch_log_groups.sh

log_info "Please review and run the generated script $SCRIPT_NAME to finish this update."