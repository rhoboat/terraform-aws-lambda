# ---------------------------------------------------------------------------------------------------------------------
# SET TERRAFORM REQUIREMENTS FOR RUNNING THIS MODULE
# ---------------------------------------------------------------------------------------------------------------------

terraform {
  # This module is now only being tested with Terraform 1.1.x. However, to make upgrading easier, we are setting 1.0.0 as the minimum version.
  required_version = ">= 1.0.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 3.75.1"
    }
  }
}


# ---------------------------------------------------------------------------------------------------------------------
# CREATE THE API GATEWAY RESOURCE TO HOUSE THE API
# ---------------------------------------------------------------------------------------------------------------------

resource "aws_apigatewayv2_api" "api" {
  name          = var.name
  description   = var.description
  protocol_type = "HTTP"
  version       = var.api_version
  tags          = var.api_tags

  dynamic "cors_configuration" {
    # The content of the final list doesn't matter, as it is only used to turn this block off or on.
    for_each = var.cors_configuration != null ? ["once"] : []
    content {
      allow_credentials = lookup(var.cors_configuration, "allow_credentials", null)
      allow_headers     = lookup(var.cors_configuration, "allow_headers", null)
      allow_methods     = lookup(var.cors_configuration, "allow_methods", null)
      allow_origins     = lookup(var.cors_configuration, "allow_origins", null)
      expose_headers    = lookup(var.cors_configuration, "expose_headers", null)
      max_age           = lookup(var.cors_configuration, "max_age", null)
    }
  }
}

resource "aws_apigatewayv2_stage" "default" {
  api_id      = aws_apigatewayv2_api.api.id
  name        = "$default"
  auto_deploy = true
  tags        = var.stage_tags


  dynamic "access_log_settings" {
    # The content of the final list doesn't matter, as it is only used to turn this block off or on.
    for_each = var.access_log_cloudwatch_log_group_name != null ? ["once"] : []
    content {
      destination_arn = aws_cloudwatch_log_group.access_logs[0].arn
      format = (
        var.access_log_format_type == "CUSTOM"
        ? var.custom_access_log_format
        : (
          var.access_log_format_type == "CLF"
          ? local.clf_log_format
          : (
            var.access_log_format_type == "JSON"
            ? local.json_log_format
            : null
          )
        )
      )
    }
  }
}

# Common log formats that we offer as convenience, based off of AWS:
# https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-logging.html#apigateway-cloudwatch-log-formats
locals {
  clf_log_format = <<EOF
$context.identity.sourceIp $context.identity.caller  $context.identity.user [$context.requestTime] "$context.httpMethod $context.resourcePath $context.protocol" $context.status $context.responseLength $context.requestId $context.extendedRequestId
EOF

  json_log_format = <<EOF
{ "requestId":"$context.requestId", "extendedRequestId":"$context.extendedRequestId", "ip": "$context.identity.sourceIp", "caller":"$context.identity.caller", "user":"$context.identity.user", "requestTime":"$context.requestTime", "httpMethod":"$context.httpMethod", "resourcePath":"$context.resourcePath", "status":"$context.status", "protocol":"$context.protocol", "responseLength":"$context.responseLength" }
EOF

}


# ---------------------------------------------------------------------------------------------------------------------
# DEFINE THE ROUTES AND FUNCTION INTEGRATIONS
# ---------------------------------------------------------------------------------------------------------------------

resource "aws_apigatewayv2_integration" "lambda_function_target" {
  for_each = var.route_config

  description      = lookup(each.value, "description", null)
  api_id           = aws_apigatewayv2_api.api.id
  integration_type = "AWS_PROXY"
  integration_uri  = each.value.lambda_function_arn

  # NOTE: The integration method here is always POST regardless of the route config, as the Lambda function runtime
  # expects a POST request for invoke calls.
  integration_method = "POST"

  payload_format_version = lookup(each.value, "payload_format_version", null)
  timeout_milliseconds   = lookup(each.value, "timeout_milliseconds", null)
}

resource "aws_apigatewayv2_route" "lambda_route" {
  for_each = var.route_config

  api_id    = aws_apigatewayv2_api.api.id
  route_key = each.key
  target    = "integrations/${aws_apigatewayv2_integration.lambda_function_target[each.key].id}"
}

resource "aws_lambda_permission" "allow_invoke" {
  for_each = var.route_config

  statement_id  = "AllowAPIGateway${var.name}"
  action        = "lambda:InvokeFunction"
  function_name = each.value.lambda_function_arn
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.api.execution_arn}/*/${local.route_key_split[each.key].method}${local.route_key_split[each.key].path}"
}

locals {
  route_key_split = {
    for route_key, _ in var.route_config :
    route_key => {
      method = split(" ", route_key)[0]
      path   = split(" ", route_key)[1]
    }
  }
}


# ---------------------------------------------------------------------------------------------------------------------
# CONFIGURE DOMAINS
# ---------------------------------------------------------------------------------------------------------------------

resource "aws_apigatewayv2_api_mapping" "api" {
  count = var.create_route53_entry ? 1 : 0

  api_id      = aws_apigatewayv2_api.api.id
  domain_name = aws_apigatewayv2_domain_name.api[0].id
  stage       = aws_apigatewayv2_stage.default.id
}

resource "aws_apigatewayv2_domain_name" "api" {
  count = var.create_route53_entry ? 1 : 0

  domain_name = var.domain_name

  domain_name_configuration {
    certificate_arn = data.aws_acm_certificate.issued[0].arn
    security_policy = "TLS_1_2"
    # NOTE: Currently API Gateway V2 only supports regional endpoints.
    endpoint_type = "REGIONAL"
  }
}

resource "aws_route53_record" "api" {
  count = var.create_route53_entry ? 1 : 0

  name    = aws_apigatewayv2_domain_name.api[0].domain_name
  type    = "A"
  zone_id = var.hosted_zone_id

  alias {
    name                   = aws_apigatewayv2_domain_name.api[0].domain_name_configuration[0].target_domain_name
    zone_id                = aws_apigatewayv2_domain_name.api[0].domain_name_configuration[0].hosted_zone_id
    evaluate_target_health = false
  }
}

data "aws_acm_certificate" "issued" {
  count = var.create_route53_entry ? 1 : 0

  domain = (
    var.certificate_domain != null
    ? var.certificate_domain
    : var.domain_name
  )
  types       = ["AMAZON_ISSUED"]
  most_recent = true
}


# ---------------------------------------------------------------------------------------------------------------------
# OPTIONALLY CREATE A CLOUDWATCH LOG GROUP FOR THE ACCESS LOGS
# ---------------------------------------------------------------------------------------------------------------------

resource "aws_cloudwatch_log_group" "access_logs" {
  count = var.access_log_cloudwatch_log_group_name != null ? 1 : 0

  name              = var.access_log_cloudwatch_log_group_name
  retention_in_days = var.access_log_cloudwatch_log_group_retention_in_days
  kms_key_id        = var.access_log_cloudwatch_log_group_kms_key_id
  tags              = var.access_log_cloudwatch_log_group_tags
}

resource "aws_cloudwatch_log_subscription_filter" "access_logs" {
  count = (
    var.access_log_cloudwatch_log_group_name != null && var.access_log_cloudwatch_log_group_subscription_destination_arn != null ?
    1 : 0
  )

  name            = "${aws_cloudwatch_log_group.access_logs[0].id}-subscription"
  log_group_name  = aws_cloudwatch_log_group.access_logs[0].id
  filter_pattern  = var.access_log_cloudwatch_log_group_subscription_filter_pattern
  destination_arn = var.access_log_cloudwatch_log_group_subscription_destination_arn
  role_arn        = var.access_log_cloudwatch_log_group_subscription_role_arn
  distribution    = var.access_log_cloudwatch_log_group_subscription_distribution
}
