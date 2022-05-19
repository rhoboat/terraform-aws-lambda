package test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	awsgo "github.com/aws/aws-sdk-go/aws"
	"github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/docker"
	"github.com/gruntwork-io/terratest/modules/environment"
	"github.com/gruntwork-io/terratest/modules/git"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/shell"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ghPATEnvName = "GITHUB_OAUTH_TOKEN"
)

func TestLambdaDocker(t *testing.T) {
	t.Parallel()

	environment.RequireEnvVar(t, ghPATEnvName)

	//os.Setenv("SKIP_setup", "true")
	//os.Setenv("SKIP_create_ecr", "true")
	//os.Setenv("SKIP_create_secrets_manager", "true")
	//os.Setenv("SKIP_build_docker_image", "true")
	//os.Setenv("SKIP_deploy", "true")
	//os.Setenv("SKIP_validate", "true")
	//os.Setenv("SKIP_destroy", "true")
	//os.Setenv("SKIP_delete_secrets_manager", "true")
	//os.Setenv("SKIP_delete_ecr", "true")

	workingDir := test_structure.CopyTerraformFolderToTemp(t, "../", "examples/lambda-docker")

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
		secretsManagerArn := test_structure.LoadString(t, workingDir, "SecretsManagerArn")
		aws.DeleteSecret(t, awsRegion, secretsManagerArn, true)
	})
	test_structure.RunTestStage(t, "create_secrets_manager", func() {
		secretsManagerArn := aws.CreateSecretStringWithDefaultKey(
			t,
			awsRegion,
			name, name,
			fmt.Sprintf(`{"SECRET_TOKEN": "%s"}`, uniqueID),
		)
		test_structure.SaveString(t, workingDir, "SecretsManagerArn", secretsManagerArn)
	})
	secretsManagerArn := test_structure.LoadString(t, workingDir, "SecretsManagerArn")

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
		docker.Build(t, "../examples/lambda-docker/secret-reflector", dockerLambdaBuildOpts)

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

	terraformOptions := &terraform.Options{
		TerraformDir: workingDir,
		Vars: map[string]interface{}{
			"name":                              name,
			"aws_region":                        awsRegion,
			"docker_lambda_image_uri":           dockerLambdaImg,
			"docker_lambda_secrets_manager_arn": secretsManagerArn,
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

		var respData struct {
			StatusCode int    `json:"statusCode"`
			Body       string `json:"body"`
		}
		require.NoError(t, json.Unmarshal([]byte(rawRespData), &respData))
		assert.Equal(t, respData.StatusCode, 200)

		var respToken struct {
			SecretToken string `json:"secret_token"`
		}
		require.NoError(t, json.Unmarshal([]byte(respData.Body), &respToken))
		assert.Equal(t, respToken.SecretToken, uniqueID)
	})
}
