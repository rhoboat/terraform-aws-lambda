# Lambda Function HTTP API Gateway Example

This is an example of how to use the [lambda-http-api-gateway module](/networking/lambda-http-api-gateway) to deploy an
Amazon HTTP API Gateway that integrates with Lambda functions on a per route basis.

In this example, we deploy the same Lambda function ([echo-text](./echo-text), which will return the text stored in the
environment variable `TEXT`) twice with different configurations:

- One that returns `Hello` for the message text.
- One that returns `World` for the message text.

The example then hooks up the Hello Lambda function to the route path `/hello`, while hooking up the path `/world` to
the World Lambda function.


## Deploy instructions

1. Install [Terraform](https://www.terraform.io/).
1. Configure your AWS credentials
   ([instructions](https://blog.gruntwork.io/a-comprehensive-guide-to-authenticating-to-aws-on-the-command-line-63656a686799)).
1. Open [variables.tf](variables.tf) and set all required parameters (plus any others you wish to override). We
   recommend setting these variables in a `terraform.tfvars` file (see
   [here](https://www.terraform.io/docs/configuration/variables.html#assigning-values-to-root-module-variables) for all
   the ways you can set Terraform variables).
1. Run `terraform init`.
1. Run `terraform apply`.
1. The module will output the endpoint to access the API Gateway.
1. When you're done testing, to undeploy everything, run `terraform destroy`.
