/*
 * Run test to make sure the modules have no backward incompatible changes when upgrading from the release version
 * to the branch version that runs in CI.
 */
package upgrades

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gruntwork-io/module-ci/test/upgrades"
	"github.com/gruntwork-io/terraform-aws-lambda/test"
	"github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

// Use a subset of regions that are stable for lambda testing for testing upgrades. This is ok because the full region
// is tested in the regular tests.
var regionsForUpgradeTesting = []string{
	"us-east-1",
	"us-west-2",
	"eu-west-1",
}

// The following lists are to keep track of which of the examples we've added upgrade tests for,
// and which modules we've tested upgrading. Commented ones are not covered in upgrade tests yet.
var examplesToTest = upgrades.ExampleConfig{
	"api-gateway-account-settings": {
		SetupFn: setupForAPIGatewayAccountSettings,
	},
	// "lambda-build": {},
	"lambda-dead-letter-queue": {
		SetupFn: createBaseTFOpts,
	},
	// "lambda-docker": {},
	"lambda-edge": {
		SetupFn: createBaseTFOpts,
	},
	"lambda-http-api-gateway": {
		SetupFn: setupForHTTPAPIGateway,
	},
	"lambda-keep-warm": {
		SetupFn: setupForKeepWarm,
	},
	// "lambda-s3": {},
	// "lambda-s3-deployment-package": {},
	// "lambda-service": {},
	// "lambda-vpc": {},
	"scheduled-lambda-job": {
		SetupFn: createBaseTFOpts,
	},
}

var modulesToTest = []string{
	"api-gateway-account-settings",
	//"api-gateway-proxy-methods",
	//"api-gateway-proxy",
	"keep-warm",
	"lambda-edge",
	"lambda-http-api-gateway",
	"lambda",
	//"run-lambda-entrypoint",
	"scheduled-lambda-job",
}

func TestUpgradeModules(t *testing.T) {
	config := upgrades.UpgradeModuleTestConfig{
		RepoName:      "terraform-aws-lambda",
		ModulesToTest: modulesToTest,
		ExampleConfig: examplesToTest,
	}

	upgrades.RunUpgradeModuleTests(t, config)
}

func createBaseTFOpts(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	awsRegion := aws.GetRandomRegion(t, regionsForUpgradeTesting, nil)
	test_structure.SaveString(t, workingDir, "awsRegion", awsRegion)

	testName := strings.Replace(t.Name(), "/", "-", -1)
	name := fmt.Sprintf("%s-%s", testName, uniqueID)

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		Vars: map[string]interface{}{
			"aws_region": awsRegion,
			"name":       name,
		},
		Upgrade: true,
	})
	return terraformOptions
}

func setupForAPIGatewayAccountSettings(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	tfOpts := createBaseTFOpts(t, workingDir, uniqueID)
	tfOpts.Vars = map[string]interface{}{
		"aws_region":    tfOpts.Vars["aws_region"],
		"iam_role_name": tfOpts.Vars["name"],
	}
	return tfOpts
}

func setupForHTTPAPIGateway(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	domainName := fmt.Sprintf("%s.%s", strings.ToLower(uniqueID), test.DefaultDomainNameForTest)

	tfOpts := createBaseTFOpts(t, workingDir, uniqueID)
	tfOpts.Vars["domain_name"] = domainName
	tfOpts.Vars["route53_hosted_zone_name"] = test.DefaultDomainNameForTest
	tfOpts.Vars["route53_tags"] = test.DefaultDomainTagForTest
	tfOpts.Vars["certificate_domain"] = fmt.Sprintf("*.%s", test.DefaultDomainNameForTest)
	return tfOpts
}

func setupForKeepWarm(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	tfOpts := createBaseTFOpts(t, workingDir, uniqueID)
	tfOpts.Vars["schedule_expression"] = "rate(1 minute)"
	tfOpts.Vars["concurrency"] = 1
	return tfOpts
}
