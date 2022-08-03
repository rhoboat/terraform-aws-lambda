# ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
# CREATE A CONTAINER BASED LAMBDA FUNCTION
# This function passes a token to the handler as an environment variable using secrets manager.
# ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

terraform {
  # This module is now only being tested with Terraform 1.1.x. However, to make upgrading easier, we are setting 1.0.0 as the minimum version.
  required_version = ">= 1.0.0"
}

# ---------------------------------------------------------------------------------------------------------------------
# CONFIGURE OUR AWS CONNECTION
# ---------------------------------------------------------------------------------------------------------------------

provider "aws" {
  region = var.aws_region
}

# ---------------------------------------------------------------------------------------------------------------------
# CREATE THE LAMBDA FUNCTION
# ---------------------------------------------------------------------------------------------------------------------

module "lambda" {
  # When using these modules in your own templates, you will need to use a Git URL with a ref attribute that pins you
  # to a specific version of the modules, such as the following example:
  # source = "git::git@github.com:gruntwork-io/terraform-aws-lambda.git//modules/lambda?ref=v1.0.8"
  source = "../../modules/lambda"

  name        = var.name
  description = "A docker based lambda function that reflects the environment variable SECRET_TOKEN."

  image_uri = var.docker_lambda_image_uri
  environment_variables = merge(
    {
      ENTRYPOINT_LOG_LEVEL = "debug"
    },
    var.docker_lambda_secrets_manager_arns,
    var.additional_environment_variables,
  )

  timeout     = 30
  memory_size = 128
}

# ---------------------------------------------------------------------------------------------------------------------
# ALLOW LAMBDA TO READ SECRETS MANAGER ENTRY
# ---------------------------------------------------------------------------------------------------------------------

locals {
  secrets_manager_arns = values(var.docker_lambda_secrets_manager_arns)
}

resource "aws_iam_policy" "service_policy" {
  name_prefix = "${var.name}-secrets-policy"
  policy      = data.aws_iam_policy_document.service_policy.json
}

resource "aws_iam_role_policy_attachment" "service_policy" {
  role       = module.lambda.iam_role_id
  policy_arn = aws_iam_policy.service_policy.arn
}

data "aws_iam_policy_document" "service_policy" {
  statement {
    effect = "Allow"
    actions = [
      "secretsmanager:GetSecretValue",
      "secretsmanager:DescribeSecret",
      "secretsmanager:GetResourcePolicy",
    ]
    resources = local.secrets_manager_arns
  }
}
