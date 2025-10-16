package main

import (
	"os"
	"stacks/config"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/jsii-runtime-go"

	"stacks/stacks"
)

func main() {
	defer jsii.Close()

	app := awscdk.NewApp(nil)

	// Get environment configuration
	environment := config.GetEnvironmentFromContext(app)
	cfg := config.GetConfig(environment)

	// Create environment-specific stack names
	// backendStackName := "KivaPlus-Backend-" + string(environment)
	backendStackName := "KivaPlusBackendStack"

	// Backend Stack
	backendProps := &stacks.BackendStackProps{
		StackProps: awscdk.StackProps{
			Env:         env(),
			StackName:   jsii.String(backendStackName),
			Description: jsii.String("KivaPlus Backend Infrastructure - " + string(environment)),
			Tags: &map[string]*string{
				"Environment": jsii.String(string(environment)),
				"Project":     jsii.String("KivaPlus"),
				"Stack":       jsii.String("Backend"),
			},
		},
	}

	stacks.NewKivaPlusBackendStack(app, backendStackName, backendProps, cfg)

	app.Synth(nil)
}

// env determines the AWS environment (account+region) in which our stack is to
// be deployed. For more information see: https://docs.aws.amazon.com/cdk/latest/guide/environments.html
func env() *awscdk.Environment {
	return &awscdk.Environment{
		Account: jsii.String(os.Getenv("CDK_DEFAULT_ACCOUNT")),
		Region:  jsii.String(os.Getenv("CDK_DEFAULT_REGION")),
	}
}
