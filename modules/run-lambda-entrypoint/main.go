package main

import (
	"encoding/json"
	"os"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/google/shlex"
	"github.com/gruntwork-io/go-commons/awscommons/v2"
	"github.com/gruntwork-io/go-commons/collections"
	"github.com/gruntwork-io/go-commons/entrypoint"
	"github.com/gruntwork-io/go-commons/errors"
	"github.com/gruntwork-io/go-commons/logging"
	"github.com/gruntwork-io/go-commons/shell"
	"github.com/gruntwork-io/go-commons/version"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

const (
	secretsManagerARNEnvVarPrefix = "LAMBDA_ENV_SECRETS_MANAGER_ARN_"
)

var (
	logLevelFlag = cli.StringFlag{
		Name:    "loglevel",
		Usage:   "The logging level for the entrypoint CLI. Can also be provided using the env var ENTRYPOINT_LOG_LEVEL.",
		Value:   logrus.InfoLevel.String(),
		EnvVars: []string{"ENTRYPOINT_LOG_LEVEL"},
	}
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

// initCli initializes the CLI app before any command is actually executed. This function will handle all the setup
// code, such as setting up the logger with the appropriate log level.
func initCli(cliContext *cli.Context) error {
	// Set logging level
	logLevel := cliContext.String(logLevelFlag.Name)
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		return errors.WithStackTrace(err)
	}
	logging.SetGlobalLogLevel(level)
	return nil
}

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
		&logLevelFlag,
		&entrypointCmdFlag,
		&runtimeInterfaceEmulatorPathFlag,
		&secretsManagerARNFlag,
	}
	app.Before = initCli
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

	envVars, err := processSecretsManagerEntries(ctx)
	if err != nil {
		return err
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

// processSecretsManagerEntries looks for Secrets Manager entries to load as environment variables from the following
// locations:
// - The CLI arg --secrets-manager-arn
// - The environment variable SECRETS_MANAGER_ARN
// - Any environment variable prefixed with LAMBDA_ENV_SECRETS_MANAGER_ARN_
// When there are multiple, the Secrets Manager ARN environment variable names are sorted and processed in lexicographic
// order.
func processSecretsManagerEntries(ctx *cli.Context) (map[string]string, error) {
	logger := logging.GetLogger("run-lambda-entrypoint")

	secretsManagerARNs := []string{}

	cliARN := ctx.String(secretsManagerARNFlag.Name)
	if cliARN != "" {
		secretsManagerARNs = append(secretsManagerARNs, cliARN)
	}

	entrypointEnvVarMap := collections.KeyValueStringSliceAsMap(os.Environ())
	// First, collect all the env var keys that contain secrets manager entries. This allows us to sort them and process
	// in lexicographic order.
	envVarKeys := []string{}
	for key := range entrypointEnvVarMap {
		if strings.HasPrefix(key, secretsManagerARNEnvVarPrefix) {
			envVarKeys = append(envVarKeys, key)
		}
	}
	sort.Strings(envVarKeys)
	// Now collect the secrets manager ARNs
	for _, key := range envVarKeys {
		secretsManagerARNs = append(secretsManagerARNs, entrypointEnvVarMap[key]...)
	}

	// Finally, look up the secrets manager entries and load them as environment variables.
	envVars := map[string]string{}
	for _, arn := range secretsManagerARNs {
		logger.Debugf("Loading Secret Manager entry %s as environment variables.", arn)
		secretsEnvVars, err := getSecretsManagerAsEnvVars(arn)
		if err != nil {
			return nil, err
		}
		for key, val := range secretsEnvVars {
			envVars[key] = val
		}
	}
	return envVars, nil
}

// getSecretsManagerAsEnvVars retrieves the Secrets Manager entry referenced by the given input. If the given value is
// not a valid ARN, we assume it is referencing a name and this routine will lookup the Secrets Manager entry in the
// same region as the Lambda function.
func getSecretsManagerAsEnvVars(secretsManagerARNOrName string) (map[string]string, error) {
	var region string
	if arn.IsARN(secretsManagerARNOrName) {
		parsed, err := arn.Parse(secretsManagerARNOrName)
		if err != nil {
			return nil, errors.WithStackTrace(err)
		}
		region = parsed.Region
	} else {
		region = os.Getenv("AWS_REGION")
	}

	opts := awscommons.NewOptions(region)
	rawData, err := awscommons.GetSecretsManagerSecretString(opts, secretsManagerARNOrName)
	if err != nil {
		return nil, errors.WithStackTrace(err)
	}

	var envVars map[string]string
	if err := json.Unmarshal([]byte(rawData), &envVars); err != nil {
		return nil, errors.WithStackTrace(err)
	}
	return envVars, nil
}
