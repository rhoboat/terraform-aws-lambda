# Lambda Docker example

This folder shows an example of how to build [a conatiner based Lambda
function](https://docs.aws.amazon.com/lambda/latest/dg/images-create.html) that supports secrets management using the
[run-lambda-entrypoint module](/modules/run-lambda-entrypoint).

The Lambda function in this example expects a token to be passed in via the environment variable `SECRET_TOKEN`, which
will be returned in a json response from the handler.


## Deploy instructions

1. [Build Lambda Docker Image](#build-lambda-docker-image)
1. [Deploy Lambda Functions](#deploy-lambda-functions)


### Build Lambda Docker Image

This example depends on a container based Lambda function. You can choose any of the `secret-reflector` container
functions for this example. We provide two samples:

- [secret-reflector-python](./secret-reflector-python): A Go based image that uses the base Python Lambda container
  image.
- [secret-reflector-go](./secret-reflector-go): A Go Lambda function that uses a distroless approach for distributing
  the container image.

To build the container image:

1. Create an [ECR Repo](https://docs.aws.amazon.com/AmazonECR/latest/userguide/getting-started-console.html) to house
   the `secret-reflector` container image.
1. Set the environment variable `ECR_REPO_URL` to the ECR repository URL.
1. If you do not have one, set up a [GitHub Personal Access
   Token](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/creating-a-personal-access-token)
   so you can download the entrypoint.
1. Set the environment variable `GITHUB_OAUTH_TOKEN` to the personal access token.
1. Build the docker image with Buildkit:

       DOCKER_BUILDKIT=1 docker build --secret id=github-token,env=GITHUB_OAUTH_TOKEN --tag "$ECR_REPO_URL":v0.1.0 .

1. Authenticate to ECR following [the steps
   here](https://docs.aws.amazon.com/AmazonECR/latest/userguide/getting-started-cli.html#cli-authenticate-registry).
1. Push the built image:

       docker push "$ECR_REPO_URL":v0.1.0


### Deploy Lambda Functions

1. Install [Terraform](https://www.terraform.io/).
1. Configure your AWS credentials
   ([instructions](https://blog.gruntwork.io/a-comprehensive-guide-to-authenticating-to-aws-on-the-command-line-63656a686799)).
1. Create a Secrets Manager entry containing a JSON that maps the `SECRET_TOKEN` key to a random string of your
   choosing. The ARN of the Secrets Manager entry should be recorded as the input variable
   `docker_lambda_secrets_manager_arn`.
1. Open [variables.tf](variables.tf) and set all required parameters (plus any others you wish to override). We
   recommend setting these variables in a `terraform.tfvars` file (see
   [here](https://www.terraform.io/docs/configuration/variables.html#assigning-values-to-root-module-variables) for all
   the ways you can set Terraform variables).
1. Run `terraform init`.
1. Run `terraform apply`.
1. When you're done testing, to undeploy everything, run `terraform destroy`.


## How do you test the Lambda function?

Open up the [AWS Console UI](https://console.aws.amazon.com/lambda/home), find the function, click the "Test" button,
and enter an empty json for the test data (`{}`).

Click "Save and test" and AWS will show you the log output and returned value in the browser.
