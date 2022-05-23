# ---------------------------------------------------------------------------------------------------------------------
# REQUIRED PARAMETERS
# ---------------------------------------------------------------------------------------------------------------------

variable "name" {
  description = "The name of the API Gateway. This will be used to namespace all resources created by this module."
  type        = string
}

variable "route_config" {
  description = "Routing configurations for the API Gateway, encoded as a map from route to lambda function configuration. The keys should be the routes to match (e.g., 'GET /pet')."

  # Ideally, we will use a more strict type here but since we want to support required and optional values, and since
  # Terraform's type system only supports maps that have the same type for all values, we have to use the less useful
  # `any` type.
  type = any

  # The values support the following attributes:
  #
  # REQUIRED (must be provided for every entry):
  # - lambda_function_arn     string   : ARN of the Lambda function that should be invoked for requests to this route.
  #
  # OPTIONAL:
  # - description             string   : The description of the integration.
  # - payload_format_version  string   : The format of the payload to use as specified by API Gateway. Defaults to 1.0.
  # - timeout_milliseconds    number   : Custom timeout between 50 and 30,000 milliseconds for HTTP APIs. The default
  #                                      timeout is 30 seconds.
  #
  # Example:
  # {
  #   "ANY /" = {
  #     lambda_function_arn = "default-function-arn"
  #   }
  #   "GET /pet" = {
  #     lambda_function_arn  = "pet-function-arn"
  #     timeout_milliseconds = 100
  #   }
  # }
}


# ---------------------------------------------------------------------------------------------------------------------
# OPTIONAL PARAMETERS
# ---------------------------------------------------------------------------------------------------------------------

variable "description" {
  description = "The description of the API."
  type        = string
  default     = null
}

variable "cors_configuration" {
  description = "The cross-origin resource sharing (CORS) configuration to apply to the API."

  # Ideally, we will use a more strict type here but since we want to support required and optional values, and since
  # Terraform's type system only supports maps that have the same type for all values, we have to use the less useful
  # `any` type.
  type = any

  # The values support the following attributes:
  # OPTIONAL (at least one must be set):
  # - allow_credentials   bool          : Whether credentials are included in the CORS request.
  # - allow_headers       list(string)  : The set of allowed HTTP headers in the CORS request.
  # - allow_methods       list(string)  : The set of allowed HTTP methods in the CORS request.
  # - allow_origins       list(string)  : The set of allowed origins in the CORS request.
  # - expose_headers      list(string)  : The set of exposed HTTP headers in the CORS request.
  # - max_age             number        : The number of seconds that the browser should cache preflight request results.
  #
  # Example:
  # {
  #   allow_credentials = true
  #   allow_headers     = ["Authorization", "*"]
  # }
  default = null
}

variable "api_tags" {
  description = "A map of tags to assign to the API."
  type        = map(string)
  default     = {}
}

variable "stage_tags" {
  description = "A map of tags to assign to the API Gateway stage."
  type        = map(string)
  default     = {}
}

variable "api_version" {
  description = "A version identifier for the API."
  type        = string
  default     = null
}

variable "access_log_cloudwatch_log_group_name" {
  description = "The name of the CloudWatch Log Group where API Gateway access logs should be stored. When null, access logs will be disabled."
  type        = string
  default     = null
}

variable "access_log_format_type" {
  description = "The format of the access logs as they are logged by API Gateway. Refer to https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-logging.html#apigateway-cloudwatch-log-formats for how each format appears. When set to CUSTOM, the format specified in var.custom_access_log_format will be used. Valid values are CLF, JSON, and CUSTOM. Only used when var.access_log_cloudwatch_log_group_name is set."
  type        = string
  default     = "JSON"
}

variable "custom_access_log_format" {
  description = "A single line format of the access logs of data, as specified by selected $context variables. Only used when var.access_log_format_type is CUSTOM."
  type        = string
  default     = null
}

variable "access_log_cloudwatch_log_group_retention_in_days" {
  description = "The number of days to retain log events in the log group. Refer to https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/cloudwatch_log_group#retention_in_days for all the valid values. When null, the log events are retained forever. Only used if var.access_log_cloudwatch_log_group_name is set."
  type        = number
  default     = null
}

variable "access_log_cloudwatch_log_group_kms_key_id" {
  description = "The ID (ARN, alias ARN, AWS ID) of a customer managed KMS Key to use for encrypting log data. Only used if var.access_log_cloudwatch_log_group_name is set."
  type        = string
  default     = null
}

variable "access_log_cloudwatch_log_group_tags" {
  description = "Tags to apply on the CloudWatch Log Group, encoded as a map where the keys are tag keys and values are tag values. Only used if var.access_log_cloudwatch_log_group_name is set."
  type        = map(string)
  default     = null
}

variable "access_log_cloudwatch_log_group_subscription_destination_arn" {
  description = "The ARN of the destination to deliver matching log events to. Kinesis stream or Lambda function ARN. Only used if var.access_log_cloudwatch_log_group_name is set."
  type        = string
  default     = null
}

variable "access_log_cloudwatch_log_group_subscription_filter_pattern" {
  description = "A valid CloudWatch Logs filter pattern for subscribing to a filtered stream of log events. Only used if var.access_log_cloudwatch_log_group_name is set."
  type        = string
  default     = ""
}

variable "access_log_cloudwatch_log_group_subscription_role_arn" {
  description = "ARN of an IAM role that grants Amazon CloudWatch Logs permissions to deliver ingested log events to the destination. Only applicable when var.cloudwatch_log_group_subscription_destination_arn is a kinesis stream."
  type        = string
  default     = null
}

variable "access_log_cloudwatch_log_group_subscription_distribution" {
  description = "The method used to distribute log data to the destination. Only applicable when var.cloudwatch_log_group_subscription_destination_arn is a kinesis stream. Valid values are `Random` and `ByLogStream`."
  type        = string
  default     = null
}

variable "create_route53_entry" {
  description = "Set to true if you want a DNS record automatically created and pointed at the API Gateway endpoint."
  type        = bool
  default     = false
}

variable "domain_name" {
  description = "The domain name to create a route 53 record for. This DNS record will point to the API Gateway endpoint."
  type        = string
  default     = null
}

variable "hosted_zone_id" {
  description = "The ID of the Route 53 hosted zone into which the Route 53 DNS record should be written."
  type        = string
  default     = null
}

variable "certificate_domain" {
  description = "The domain to use when looking up the ACM certificate. This is useful for looking up wild card certificates that will match the given domain name. When null (default), var.domain_name will be used to look up the certificate."
  type        = string
  default     = null
}
