package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
)

type BackendStackProps struct {
	awscdk.StackProps
}

type BackendStackOutputs struct {
	ApiEndpoint   awscdk.CfnOutput
	Database      awsrds.DatabaseInstance
	JwtSecret     awssecretsmanager.Secret
	DbCredentials awssecretsmanager.Secret
	VPC           awsec2.Vpc
}
