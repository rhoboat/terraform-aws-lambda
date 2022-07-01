#!/usr/bin/env bash

source /opt/gruntwork/bash-commons/log.sh

# This patch script helps avoid downtime by running terraform state mv against the affected resources using the wrong name.
# It will check if the resource and its related data source (both with the wrong name 'lamda') exist.
# If these resources exist, it will rename them by running terraform state mv (with the new name 'lambda')

SCRIPT_NAME="run_terraform_state_mv_iam_role_policy.sh"

cat <<EOF > "$SCRIPT_NAME"
#!/usr/bin/env bash
# In order to complete the upgrade of gruntwork-io/terraform-aws-lambda to v0.14.0, execute this script.
# It will run "terraform state mv" against your aws_iam_role_policy and aws_iam_policy_document to rename them and help avoid downtime.
# After running this script, make sure you run your own tests to ensure that the resource is still behaving as expected.

# The below commands need to be run as an authenticated AWS & terraform user
echo "Running terraform init"
terraform init -backend=false

RESOURCE_ADDRESS="$PATCHER_MODULE_ADDRESS.aws_iam_role_policy.network_interfaces_for_lamda"
DATA_SOURCE_ADDRESS="$PATCHER_MODULE_ADDRESS.data.aws_iam_policy_document.network_interfaces_for_lamda"

RESOURCE_EXISTS_IN_STATE="\$(terraform state list | grep "\$RESOURCE_ADDRESS")"

if [[ "\$RESOURCE_EXISTS_IN_STATE" != "" ]]; then
  echo "Running terraform state mv"
  terraform state mv "\$RESOURCE_ADDRESS" "\$PATCHER_MODULE_ADDRESS".aws_iam_role_policy.network_interfaces_for_lambda
  terraform state mv "\$DATA_SOURCE_ADDRESS" "\$PATCHER_MODULE_ADDRESS".data.aws_iam_policy_document.network_interfaces_for_lambda
else
  echo "No resources to be moved with terraform state mv."
fi
EOF

chmod +x "$SCRIPT_NAME"
log_info "Generated a new script $SCRIPT_NAME"
log_info "Please review and run manually to finish updating with Patcher."
