# ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
# CREATE TWO SIMPLE LAMBDA FUNCTIONS AND FRONT IT WITH API GATEWAY UNDER DIFFERENT ROUTES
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
# CREATE THE LAMBDA FUNCTIONS
# ---------------------------------------------------------------------------------------------------------------------

module "hello_lambda" {
  # When using these modules in your own templates, you will need to use a Git URL with a ref attribute that pins you
  # to a specific version of the modules, such as the following example:
  # source = "git::git@github.com:gruntwork-io/terraform-aws-lambda.git//modules/lambda?ref=v1.0.8"
  source = "../../modules/lambda"

  name        = "${var.name}-hello"
  description = "A simple lambda function that returns the text Hello when invoked."

  source_path = "${path.module}/echo-text"
  runtime     = "python3.9"
  handler     = "handler.handler"
  environment_variables = {
    TEXT = "Hello"
  }

  timeout     = 30
  memory_size = 128
}

module "world_lambda" {
  # When using these modules in your own templates, you will need to use a Git URL with a ref attribute that pins you
  # to a specific version of the modules, such as the following example:
  # source = "git::git@github.com:gruntwork-io/terraform-aws-lambda.git//modules/lambda?ref=v1.0.8"
  source = "../../modules/lambda"

  name        = "${var.name}-world"
  description = "A simple lambda function that returns the text World when invoked."

  source_path = "${path.module}/echo-text"
  runtime     = "python3.9"
  handler     = "handler.handler"
  environment_variables = {
    TEXT = "World"
  }

  timeout     = 30
  memory_size = 128
}

# ---------------------------------------------------------------------------------------------------------------------
# CREATE AN API GATEWAY API THAT INTEGRATES WITH THE LAMBDA FUNCTION
# ---------------------------------------------------------------------------------------------------------------------

module "api" {
  # When using these modules in your own templates, you will need to use a Git URL with a ref attribute that pins you
  # to a specific version of the modules, such as the following example:
  # source = "git::git@github.com:gruntwork-io/terraform-aws-lambda.git//modules/lambda-http-api-gateway?ref=v1.0.8"
  source = "../../modules/lambda-http-api-gateway"

  name = var.name
  route_config = {
    "GET /hello" = {
      lambda_function_arn = module.hello_lambda.function_arn
    }
    "GET /world" = {
      lambda_function_arn = module.world_lambda.function_arn
    }
  }
  access_log_cloudwatch_log_group_name = "/aws/api-gateway/${var.name}"

  create_route53_entry = var.domain_name != null
  domain_name          = var.domain_name
  hosted_zone_id = (
    length(data.aws_route53_zone.sample) > 0
    ? data.aws_route53_zone.sample[0].zone_id
    : null
  )
  certificate_domain = var.certificate_domain
}

data "aws_route53_zone" "sample" {
  count = var.domain_name != null ? 1 : 0

  name = var.route53_hosted_zone_name
  tags = var.route53_tags
}
