package test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/environment"
	http_helper "github.com/gruntwork-io/terratest/modules/http-helper"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

func TestLambdaHttpAPIGateway(t *testing.T) {
	t.Parallel()

	environment.RequireEnvVar(t, ghPATEnvName)

	//os.Setenv("SKIP_setup", "true")
	//os.Setenv("SKIP_deploy", "true")
	//os.Setenv("SKIP_validate", "true")
	//os.Setenv("SKIP_destroy", "true")

	workingDir := test_structure.CopyTerraformFolderToTemp(t, "../", "examples/lambda-http-api-gateway")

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
	name := fmt.Sprintf("api-gateway-lambda-http-%s", uniqueID)
	awsRegion := test_structure.LoadString(t, workingDir, "awsRegion")

	terraformOptions := &terraform.Options{
		TerraformDir: workingDir,
		Vars: map[string]interface{}{
			"name":       name,
			"aws_region": awsRegion,
		},
	}

	defer test_structure.RunTestStage(t, "destroy", func() {
		terraform.Destroy(t, terraformOptions)
	})
	test_structure.RunTestStage(t, "deploy", func() {
		terraform.InitAndApply(t, terraformOptions)
	})

	test_structure.RunTestStage(t, "validate", func() {
		baseEndpoint := terraform.Output(t, terraformOptions, "api_endpoint")
		validateAPIGatewayEndpoint(t, baseEndpoint+"/hello", "Hello")
		validateAPIGatewayEndpoint(t, baseEndpoint+"/world", "World")
	})
}

func validateAPIGatewayEndpoint(
	t *testing.T,
	endpoint string,
	expectedMsg string,
	otherValidators ...func(map[string]interface{}) bool,
) {
	http_helper.HttpGetWithRetryWithCustomValidation(
		t,
		endpoint,
		nil,
		// Try for up to 2 minutes
		12, 10*time.Second,
		func(statusCode int, body string) bool {
			if statusCode != 200 {
				return false
			}
			var data map[string]interface{}
			if err := json.Unmarshal([]byte(body), &data); err != nil {
				return false
			}
			msg, ok := data["message"]
			if !ok {
				return false
			}
			if msg != expectedMsg {
				return false
			}

			for _, validatorFn := range otherValidators {
				if !validatorFn(data) {
					return false
				}
			}
			return true
		},
	)
}
