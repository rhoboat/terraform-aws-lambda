output "api_endpoint" {
  description = "The URI of the API. The domain_name input, if create_route53_entry is set, will route to this endpoint."
  value       = aws_apigatewayv2_api.api.api_endpoint
}

output "apigatewayv2_api_id" {
  description = "The ID of the API Gateway V2 API resource."
  value       = aws_apigatewayv2_api.api.id
}

output "apigatewayv2_default_stage_id" {
  description = "The ID of the default stage created for the API Gateway V2 API."
  value       = aws_apigatewayv2_stage.default.id
}

output "apigatewayv2_integration_ids" {
  description = "A map from the route keys to the IDs of the corresponding API Gateway V2 Integration resource."
  value = {
    for route_key, integration in aws_apigatewayv2_integration.lambda_function_target :
    route_key => integration.id
  }
}

output "apigatewayv2_route_ids" {
  description = "A map from the route keys to the IDs of the corresponding API Gateway V2 Route resource."
  value = {
    for route_key, route in aws_apigatewayv2_route.lambda_route :
    route_key => route.id
  }
}
