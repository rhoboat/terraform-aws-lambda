//go:build upgrade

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
)

const (
	repoName          = "terraform-aws-lambda"
	defaultBranchName = "master"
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
var examplesToTest = map[string]struct {
	createTFOptsFunc func(t *testing.T, workingDir string, uniqueID string) *terraform.Options
	modulesToUpgrade []string
}{
	"api-gateway-account-settings": {
		createTFOptsFunc: createAPIGatewayAccountSettingsTerraformOptions,
		modulesToUpgrade: []string{
			"api-gateway-account-settings",
		},
	},
	// "lambda-build": {},
	"lambda-dead-letter-queue": {
		createTFOptsFunc: createBaseTerraformOptions,
		modulesToUpgrade: []string{
			"lambda",
		},
	},
	// "lambda-docker": {},
	"lambda-edge": {
		createTFOptsFunc: createBaseTerraformOptions,
		modulesToUpgrade: []string{
			"lambda-edge",
		},
	},
	"lambda-http-api-gateway": {
		createTFOptsFunc: createHTTPAPIGatewayTerraformOptions,
		modulesToUpgrade: []string{
			"lambda",
			"lambda-http-api-gateway",
		},
	},
	"lambda-keep-warm": {
		createTFOptsFunc: createKeepWarmTerraformOptions,
		modulesToUpgrade: []string{
			"lambda",
			"keep-warm",
		},
	},
	// "lambda-s3": {},
	// "lambda-s3-deployment-package": {},
	// "lambda-service": {},
	// "lambda-vpc": {},
	"scheduled-lambda-job": {
		createTFOptsFunc: createBaseTerraformOptions,
		modulesToUpgrade: []string{
			"lambda",
			"scheduled-lambda-job",
		},
	},
}

func TestUpgradeModule(t *testing.T) {
	for exampleTested, config := range examplesToTest {
		// Capture range variables to avoid it changing during the loop due to concurrency.
		config := config

		t.Run(exampleTested, func(t *testing.T) {
			upgrades.RunUpgradeModuleTest(
				t,
				repoName,
				exampleTested,
				config.createTFOptsFunc,
				config.modulesToUpgrade,
				false,
			)
		})
	}
}

func createBaseTerraformOptions(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	awsRegion := aws.GetRandomRegion(t, regionsForUpgradeTesting, nil)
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

func createAPIGatewayAccountSettingsTerraformOptions(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	tfOpts := createBaseTerraformOptions(t, workingDir, uniqueID)
	tfOpts.Vars = map[string]interface{}{
		"aws_region":    tfOpts.Vars["aws_region"],
		"iam_role_name": tfOpts.Vars["name"],
	}
	return tfOpts
}

func createHTTPAPIGatewayTerraformOptions(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	domainName := fmt.Sprintf("%s.%s", strings.ToLower(uniqueID), test.DefaultDomainNameForTest)

	tfOpts := createBaseTerraformOptions(t, workingDir, uniqueID)
	tfOpts.Vars["domain_name"] = domainName
	tfOpts.Vars["route53_hosted_zone_name"] = test.DefaultDomainNameForTest
	tfOpts.Vars["route53_tags"] = test.DefaultDomainTagForTest
	tfOpts.Vars["certificate_domain"] = fmt.Sprintf("*.%s", test.DefaultDomainNameForTest)
	return tfOpts
}

func createKeepWarmTerraformOptions(t *testing.T, workingDir string, uniqueID string) *terraform.Options {
	tfOpts := createBaseTerraformOptions(t, workingDir, uniqueID)
	tfOpts.Vars["schedule_expression"] = "rate(1 minute)"
	tfOpts.Vars["concurrency"] = 1
	return tfOpts
}
