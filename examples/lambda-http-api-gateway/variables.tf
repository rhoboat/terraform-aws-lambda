# ---------------------------------------------------------------------------------------------------------------------
# OPTIONAL PARAMETERS
# ---------------------------------------------------------------------------------------------------------------------

variable "aws_region" {
  description = "The AWS region to deploy into"
  type        = string
  default     = "eu-west-1"
}

variable "name" {
  description = "The name used to namespace all the resources, including the API Gateway and Lambda functions."
  type        = string
  default     = "lambda-http-api-gateway"
}

variable "domain_name" {
  description = "A Route 53 domain name to associate with the API Gateway endpoint. This should be the full domain including the hosted zone domain (e.g., if var.route53_hosted_zone_name is gruntwork-dev.io and we want to use the subdomain api, then this should be api.gruntwork-dev.io)."
  type        = string
  default     = null
}

variable "route53_hosted_zone_name" {
  description = "The name of the Route53 Hosted Zone where we will create a DNS record for this service (e.g. gruntwork-dev.io). Only used if var.domain_name is set."
  type        = string
  default     = "gruntwork-dev.io"
}

variable "route53_tags" {
  description = "Search for the domain in var.route53_hosted_zone_name by filtering using these tags. Only used if var.domain_name is set."
  type        = map(string)
  default     = {}
}

variable "certificate_domain" {
  description = "The domain to use when looking up the ACM certificate. This is useful for looking up wild card certificates that will match the given domain name. When null (default), var.domain_name will be used to look up the certificate."
  type        = string
  default     = null
}
