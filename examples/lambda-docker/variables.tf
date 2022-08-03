# ---------------------------------------------------------------------------------------------------------------------
# REQUIRED PARAMETERS
# ---------------------------------------------------------------------------------------------------------------------

variable "docker_lambda_image_uri" {
  description = "The ECR image URI containing the function's deployment package. Example: 01234501234501.dkr.ecr.us-east-1.amazonaws.com/image_name:image_tag"
  type        = string
}

variable "docker_lambda_secrets_manager_arns" {
  description = "Map of ARNs to an entry in Secrets Manager that contains key - value pairs to use for setting environment variables in the lambda container runtime. The key is the environment variable for the lambda entrypoint."
  type        = map(string)
}

# ---------------------------------------------------------------------------------------------------------------------
# OPTIONAL MODULE PARAMETERS
# These variables have defaults, but may be overridden by the operator.
# ---------------------------------------------------------------------------------------------------------------------

variable "name" {
  description = "The name for the Lambda function. Used to namespace all resources created by this module."
  type        = string
  default     = "lambda-docker-example"
}

variable "aws_region" {
  description = "The AWS region to deploy to (e.g. us-east-1)"
  type        = string
  default     = "us-east-1"
}

variable "additional_environment_variables" {
  description = "Additional environment variables to inject into the Lambda function."
  type        = map(string)
  default     = {}
}
