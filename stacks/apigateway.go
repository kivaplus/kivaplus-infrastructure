package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigateway"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateBackendApi(scope constructs.Construct, authLambda awslambda.Function) awsapigateway.RestApi {
	api := awsapigateway.NewRestApi(scope, jsii.String("BackendApi"), &awsapigateway.RestApiProps{
		RestApiName: jsii.String("Kivaplus Backend API"),
		Description: jsii.String("API para autenticação e gestão de usuários"),
		DefaultCorsPreflightOptions: &awsapigateway.CorsOptions{
			AllowHeaders: jsii.Strings("Content-Type", "Authorization", "X-Amz-Date", "X-Api-Key", "X-Amz-Security-Token"),
			AllowMethods: jsii.Strings("GET", "POST", "DELETE", "PUT", "OPTIONS"),
			AllowOrigins: jsii.Strings("*"),
		},
		DeployOptions: &awsapigateway.StageOptions{
			LoggingLevel: awsapigateway.MethodLoggingLevel_INFO,
		},
		CloudWatchRole: jsii.Bool(true),
	})

	// login := api.Root().AddResource(jsii.String("login"), nil)
	// register := api.Root().AddResource(jsii.String("register"), nil)
	// protected := api.Root().AddResource(jsii.String("protected"), nil)
	// // Migration endpoint (proteger em prod!)

	// login.AddMethod(jsii.String("POST"), awsapigateway.NewLambdaIntegration(authLambda, nil), nil)
	// register.AddMethod(jsii.String("POST"), awsapigateway.NewLambdaIntegration(authLambda, nil), nil)
	// protected.AddMethod(jsii.String("GET"), awsapigateway.NewLambdaIntegration(authLambda, nil), nil)
	// migrationResource := api.Root().AddResource(jsii.String("migrate"), nil)
	// migrationResource.AddMethod(jsii.String("POST"),
	// 	awsapigateway.NewLambdaIntegration(migrationLambda, &awsapigateway.LambdaIntegrationOptions{
	// 		Proxy: jsii.Bool(true),
	// 	}),
	// 	&awsapigateway.MethodOptions{})

	return api
}
