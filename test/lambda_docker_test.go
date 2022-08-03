package test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	awsgo "github.com/aws/aws-sdk-go/aws"
	"github.com/gruntwork-io/go-commons/collections"
	"github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/docker"
	"github.com/gruntwork-io/terratest/modules/environment"
	"github.com/gruntwork-io/terratest/modules/git"
	http_helper "github.com/gruntwork-io/terratest/modules/http-helper"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/shell"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ghPATEnvName = "GITHUB_OAUTH_TOKEN"

	// This is almost always localhost, unless you are using a remote docker host in which case this should be set to
	// the IP address of the remote docker daemon.
	// You can set this using ldflags:
	// go test -v -ldflags "-X github.com/gruntwork-io/package-lambda/test.DockerHost=DOCKER_HOST" .
	DockerHost = "localhost"
)

func TestLambdaDockerPython(t *testing.T) {
	testLambdaDocker(t, 9000, "python")
}

func TestLambdaDockerGo(t *testing.T) {
	testLambdaDocker(t, 9001, "go")
}

func testLambdaDocker(t *testing.T, portNum int, dockerType string) {
	t.Parallel()

	environment.RequireEnvVar(t, ghPATEnvName)

	//os.Setenv("SKIP_setup", "true")
	//os.Setenv("SKIP_create_ecr", "true")
	//os.Setenv("SKIP_create_secrets_manager", "true")
	//os.Setenv("SKIP_build_docker_image", "true")
	//os.Setenv("SKIP_test_docker_image", "true")
	//os.Setenv("SKIP_deploy", "true")
	//os.Setenv("SKIP_validate", "true")
	//os.Setenv("SKIP_destroy", "true")
	//os.Setenv("SKIP_delete_secrets_manager", "true")
	//os.Setenv("SKIP_delete_ecr", "true")

	workingDir := test_structure.CopyTerraformFolderToTemp(t, "../", "examples/lambda-docker")
	secretsManagerARNsPath := test_structure.FormatTestDataPath(workingDir, "secretsManagerARNs.json")

	test_structure.RunTestStage(t, "setup", func() {
		// A unique ID we can use to namespace resources so we don't clash with anything already in the AWS account or
		// tests running in parallel
		uniqueID := random.UniqueId()
		test_structure.SaveString(t, workingDir, "uniqueID", uniqueID)

		// Pick a random AWS region to test in. This helps ensure your code works in all regions.
		awsRegion := aws.GetRandomStableRegion(t, []string{}, []string{"ap-northeast-1"})
		test_structure.SaveString(t, workingDir, "awsRegion", awsRegion)
	})
	uniqueID := test_structure.LoadString(t, workingDir, "uniqueID")
	name := fmt.Sprintf("lambda-docker-%s", uniqueID)
	awsRegion := test_structure.LoadString(t, workingDir, "awsRegion")
	repository := fmt.Sprintf("gruntwork/run-lambda-%s", strings.ToLower(uniqueID))

	defer test_structure.RunTestStage(t, "delete_ecr", func() {
		repo := aws.GetECRRepo(t, awsRegion, repository)
		aws.DeleteECRRepo(t, awsRegion, repo)
	})
	test_structure.RunTestStage(t, "create_ecr", func() {
		repositoryUri := awsgo.StringValue(aws.CreateECRRepo(t, awsRegion, repository).RepositoryUri)
		test_structure.SaveString(t, workingDir, "EcrRepositoryUri", repositoryUri)
	})
	repositoryUri := test_structure.LoadString(t, workingDir, "EcrRepositoryUri")
	dockerLambdaImg := fmt.Sprintf("%s:%s", repositoryUri, "v1")

	defer test_structure.RunTestStage(t, "delete_secrets_manager", func() {
		var secretsManagerARNs map[string]string
		test_structure.LoadTestData(t, secretsManagerARNsPath, &secretsManagerARNs)
		for _, arn := range secretsManagerARNs {
			aws.DeleteSecret(t, awsRegion, arn, true)
		}
	})
	test_structure.RunTestStage(t, "create_secrets_manager", func() {
		legacySecretsManagerArn := aws.CreateSecretStringWithDefaultKey(
			t,
			awsRegion,
			name, fmt.Sprintf("legacy-%s", name),
			fmt.Sprintf(`{"SECRET_TOKEN": "%s"}`, uniqueID),
		)
		secretsManagerArnFirst := aws.CreateSecretStringWithDefaultKey(
			t,
			awsRegion,
			name, fmt.Sprintf("first-%s", name),
			fmt.Sprintf(`{"FIRST": "first-%s", "OVERRIDE": "first-%s"}`, uniqueID, uniqueID),
		)

		// Track the second Secrets Manager entry name so that we can pass by name to the lambda runtime.
		secondSecretName := fmt.Sprintf("second-%s", name)
		test_structure.SaveString(t, workingDir, "secondSecretName", secondSecretName)
		secretsManagerArnSecond := aws.CreateSecretStringWithDefaultKey(
			t,
			awsRegion,
			name, secondSecretName,
			fmt.Sprintf(`{"SECOND": "second-%s", "OVERRIDE": "second-%s"}`, uniqueID, uniqueID),
		)

		secretsManagerARNs := map[string]string{
			"SECRETS_MANAGER_ARN":                      legacySecretsManagerArn,
			"LAMBDA_ENV_SECRETS_MANAGER_ARN_P0_FIRST":  secretsManagerArnFirst,
			"LAMBDA_ENV_SECRETS_MANAGER_ARN_P1_SECOND": secretsManagerArnSecond,
		}
		test_structure.SaveTestData(t, secretsManagerARNsPath, secretsManagerARNs)
	})
	var secretsManagerARNs map[string]string
	test_structure.LoadTestData(t, secretsManagerARNsPath, &secretsManagerARNs)
	secondSecretName := test_structure.LoadString(t, workingDir, "secondSecretName")

	test_structure.RunTestStage(t, "build_docker_image", func() {
		otherOpts := []string{
			"--no-cache",
			"--secret", "id=github-token,env=GITHUB_OAUTH_TOKEN",
			"--platform", "linux/amd64",
		}

		// steampipe-runner docker image
		dockerLambdaBuildOpts := &docker.BuildOptions{
			Tags: []string{dockerLambdaImg},
			BuildArgs: []string{
				fmt.Sprintf("modules_branch=%s", git.GetCurrentBranchName(t)),
			},
			OtherOptions: otherOpts,
		}
		docker.Build(t, fmt.Sprintf("../examples/lambda-docker/secret-reflector-%s", dockerType), dockerLambdaBuildOpts)

		// Auth docker to ECR repo
		cmd := shell.Command{
			Command: "bash",
			Args: []string{
				"-c",
				fmt.Sprintf(
					"aws ecr get-login-password --region %s | docker login -u AWS --password-stdin %s",
					awsRegion,
					repositoryUri,
				),
			},
		}
		shell.RunCommand(t, cmd)

		pushCmd := shell.Command{
			Command: "docker",
			Args: []string{
				"push",
				dockerLambdaImg,
			},
		}
		shell.RunCommand(t, pushCmd)
	})

	test_structure.RunTestStage(t, "test_docker_image", func() {
		runOpts := &docker.RunOptions{
			Detach: true,
			Remove: true,
			EnvironmentVariables: append(
				[]string{
					"AWS_ACCESS_KEY_ID",
					"AWS_SECRET_ACCESS_KEY",
					"AWS_SESSION_TOKEN",
					"AWS_SECRET_TOKEN",
					"ENTRYPOINT_LOG_LEVEL=debug",
				},
				collections.KeyValueStringSlice(secretsManagerARNs)...,
			),
			OtherOptions: []string{"-p", fmt.Sprintf("%d:8080", portNum)},
		}
		containerID := docker.RunAndGetID(t, dockerLambdaImg, runOpts)

		defer docker.Stop(t, []string{containerID}, &docker.StopOptions{})

		endpoint := fmt.Sprintf("http://%s:%d/2015-03-31/functions/function/invocations", DockerHost, portNum)
		rawRespData := http_helper.HTTPDoWithRetry(
			t,
			"POST",
			endpoint,
			[]byte("{}"),
			nil,
			200,
			// Retry up to 1 minute: 12 tries, 5 seconds in between each trial.
			12, 5*time.Second,
			nil,
		)
		validateDockerLambdaResponse(t, rawRespData, uniqueID)
	})

	// Override the second secrets manager env var name to reference by secret name instead of ARN to test lookup
	// functionality.
	terraformOptions := &terraform.Options{
		TerraformDir: workingDir,
		Vars: map[string]interface{}{
			"name":                               name,
			"aws_region":                         awsRegion,
			"docker_lambda_image_uri":            dockerLambdaImg,
			"docker_lambda_secrets_manager_arns": secretsManagerARNs,
			"additional_environment_variables": map[string]string{
				"LAMBDA_ENV_SECRETS_MANAGER_ARN_P1_SECOND": secondSecretName,
			},
		},
	}

	defer test_structure.RunTestStage(t, "destroy", func() {
		terraform.Destroy(t, terraformOptions)
	})
	test_structure.RunTestStage(t, "deploy", func() {
		terraform.InitAndApply(t, terraformOptions)
	})

	test_structure.RunTestStage(t, "validate", func() {
		functionName := terraform.OutputRequired(t, terraformOptions, "function_name")
		requestPayload := []byte("{}")
		rawRespData := triggerLambdaFunction(t, functionName, requestPayload, awsRegion)
		validateDockerLambdaResponse(t, rawRespData, uniqueID)
	})
}

func validateDockerLambdaResponse(t *testing.T, rawRespData, uniqueID string) {
	var respData struct {
		StatusCode int    `json:"statusCode"`
		Body       string `json:"body"`
	}
	require.NoError(t, json.Unmarshal([]byte(rawRespData), &respData))
	assert.Equal(t, respData.StatusCode, 200)

	var respToken struct {
		SecretToken string `json:"secret_token"`
		First       string `json:"first"`
		Second      string `json:"second"`
		Override    string `json:"override"`
	}
	require.NoError(t, json.Unmarshal([]byte(respData.Body), &respToken))
	assert.Equal(t, respToken.SecretToken, uniqueID)
	assert.Equal(t, respToken.First, fmt.Sprintf("first-%s", uniqueID))
	assert.Equal(t, respToken.Second, fmt.Sprintf("second-%s", uniqueID))
	assert.Equal(t, respToken.Override, fmt.Sprintf("second-%s", uniqueID))
}
