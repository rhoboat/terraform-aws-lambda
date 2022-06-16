package main

import (
	"encoding/json"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/google/shlex"
	"github.com/gruntwork-io/go-commons/awscommons/v2"
	"github.com/gruntwork-io/go-commons/entrypoint"
	"github.com/gruntwork-io/go-commons/errors"
	"github.com/gruntwork-io/go-commons/shell"
	"github.com/gruntwork-io/go-commons/version"
	"github.com/urfave/cli/v2"
)

var (
	entrypointCmdFlag = cli.StringFlag{
		Name:  "entrypoint",
		Usage: "Original entrypoint command for the lambda runtime interface client. E.g., set to '/usr/local/bin/npx aws-lambda-ric' for nodejs.",
	}
	runtimeInterfaceEmulatorPathFlag = cli.StringFlag{
		Name:  "rie-path",
		Usage: "If provided, wrap the entrypoint call with the provided RIE path when running locally and not on Lambda.",
	}
	secretsManagerARNFlag = cli.StringFlag{
		Name:    "secrets-manager-arn",
		Usage:   "ARN of a Secrets Manager entry that contains key value pairs (encoded in JSON) to inject as environment variables into the lambda runtime. Can also be provided using the env var SECRETS_MANAGER_ARN.",
		EnvVars: []string{"SECRETS_MANAGER_ARN"},
	}
)

func main() {
	app := entrypoint.NewApp()
	entrypoint.HelpTextLineWidth = 120

	app.Name = "run-lambda-entrypoint"
	app.Authors = []*cli.Author{
		{
			Name:  "Gruntwork",
			Email: "www.gruntwork.io",
		},
	}
	app.Description = `Wrapper entrypoint command for running lambda functions in a docker container. This wrapper handles secrets management for Lambda functions with Secrets Manager by injecting a secrets manager entry as environment variables.`

	// Set the version number from your app from the Version variable that is passed in at build time in `version` package
	// for more understanding see github.com/gruntwork-io/go-commons/version
	app.Version = version.GetVersion()

	app.Flags = []cli.Flag{
		&entrypointCmdFlag,
		&runtimeInterfaceEmulatorPathFlag,
		&secretsManagerARNFlag,
	}
	app.Action = action
	entrypoint.RunApp(app)
}

func action(ctx *cli.Context) error {
	entrypointCmd, err := entrypoint.StringFlagRequiredE(ctx, entrypointCmdFlag.Name)
	if err != nil {
		return err
	}
	entrypointCmdSplit, err := shlex.Split(entrypointCmd)
	if err != nil {
		return errors.WithStackTrace(err)
	}

	riePath := ctx.String(runtimeInterfaceEmulatorPathFlag.Name)

	secretsManagerARN := ctx.String(secretsManagerARNFlag.Name)
	var envVars map[string]string
	if secretsManagerARN != "" {
		envVars, err = getSecretsManagerAsEnvVars(secretsManagerARN)
		if err != nil {
			return err
		}
	}

	options := shell.NewShellOptions()
	options.Env = envVars
	allEntrypointArgs := append(entrypointCmdSplit[1:], ctx.Args().Slice()...)

	// If RIE path is not provided or running in Lambda environment, proceed to directly call the entrypoint. Otherwise,
	// wrap the call with RIE, using the provided path to invoke it.
	if riePath == "" || os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		return shell.RunShellCommand(options, entrypointCmdSplit[0], allEntrypointArgs...)
	}
	allEntrypointArgs = append([]string{entrypointCmdSplit[0]}, allEntrypointArgs...)
	return shell.RunShellCommand(options, riePath, allEntrypointArgs...)
}

func getSecretsManagerAsEnvVars(secretsManagerARN string) (map[string]string, error) {
	parsed, err := arn.Parse(secretsManagerARN)
	if err != nil {
		return nil, errors.WithStackTrace(err)
	}
	region := parsed.Region

	opts := awscommons.NewOptions(region)
	rawData, err := awscommons.GetSecretsManagerSecretString(opts, secretsManagerARN)
	if err != nil {
		return nil, errors.WithStackTrace(err)
	}

	var envVars map[string]string
	if err := json.Unmarshal([]byte(rawData), &envVars); err != nil {
		return nil, errors.WithStackTrace(err)
	}
	return envVars, nil
}
