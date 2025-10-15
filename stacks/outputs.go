package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigateway"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/jsii-runtime-go"
)

func CreateBackendOutputs(stack awscdk.Stack, api awsapigateway.RestApi, database awsrds.DatabaseInstance, secret awssecretsmanager.Secret, dbCredentials awssecretsmanager.Secret, vpc awsec2.Vpc) *BackendStackOutputs {
	apiOutput := awscdk.NewCfnOutput(stack, jsii.String("BackendApiEndpoint"), &awscdk.CfnOutputProps{
		Value:       api.Url(),
		Description: jsii.String("Backend API Gateway URL"),
		ExportName:  jsii.String("BackendApiEndpoint"),
	})

	awscdk.NewCfnOutput(stack, jsii.String("DBEndpoint"), &awscdk.CfnOutputProps{
		Value:       database.DbInstanceEndpointAddress(),
		Description: jsii.String("RDS Database Endpoint"),
	})

	awscdk.NewCfnOutput(stack, jsii.String("DBSecretArn"), &awscdk.CfnOutputProps{
		Value:       dbCredentials.SecretArn(),
		Description: jsii.String("Database credentials secret ARN"),
	})

	return &BackendStackOutputs{
		ApiEndpoint:   apiOutput,
		Database:      database,
		JwtSecret:     secret,
		DbCredentials: dbCredentials,
		VPC:           vpc,
	}
}
