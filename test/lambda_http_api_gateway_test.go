package test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/environment"
	http_helper "github.com/gruntwork-io/terratest/modules/http-helper"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

const (
	// This is a Hosted Zone in the Gruntwork Phoenix DevOps AWS account
	defaultDomainNameForTest = "gruntwork.in"
)

var defaultDomainTagForTest = map[string]string{"original": "true"}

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

		// This test registers a Route 53 domain, so we need to use a region that has ACM certificates.
		awsRegion := getRandomRegionWithACMCerts(t)
		test_structure.SaveString(t, workingDir, "awsRegion", awsRegion)
	})
	uniqueID := test_structure.LoadString(t, workingDir, "uniqueID")
	name := fmt.Sprintf("api-gateway-lambda-http-%s", strings.ToLower(uniqueID))
	awsRegion := test_structure.LoadString(t, workingDir, "awsRegion")
	domainName := fmt.Sprintf("%s.%s", name, defaultDomainNameForTest)

	terraformOptions := &terraform.Options{
		TerraformDir: workingDir,
		Vars: map[string]interface{}{
			"name":                     name,
			"aws_region":               awsRegion,
			"domain_name":              domainName,
			"route53_hosted_zone_name": defaultDomainNameForTest,
			"route53_tags":             defaultDomainTagForTest,
			"certificate_domain":       fmt.Sprintf("*.%s", defaultDomainNameForTest),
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
		// Try the base API endpoint for up to 2 minutes (12 max * 10 seconds inbetween), since these will come up fast.
		validateAPIGatewayEndpoint(t, baseEndpoint+"/hello", "Hello", 12, 10*time.Second)
		validateAPIGatewayEndpoint(t, baseEndpoint+"/world", "World", 12, 10*time.Second)

		// Repeat the check with the route53 domain.
		// Try the custom domain endpoint for up to 10 minutes (60 max * 10 seconds inbetween), since these are
		// dependent on domain propagation which can be slow.
		validateAPIGatewayEndpoint(t, fmt.Sprintf("https://%s/hello", domainName), "Hello", 60, 10*time.Second)
		validateAPIGatewayEndpoint(t, fmt.Sprintf("https://%s/world", domainName), "World", 60, 10*time.Second)
	})
}

func validateAPIGatewayEndpoint(
	t *testing.T,
	endpoint string,
	expectedMsg string,
	maxTries int,
	sleepBetweenTries time.Duration,
	otherValidators ...func(map[string]interface{}) bool,
) {
	http_helper.HttpGetWithRetryWithCustomValidation(
		t,
		endpoint,
		nil,
		maxTries, sleepBetweenTries,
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
