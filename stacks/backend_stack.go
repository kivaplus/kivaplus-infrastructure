package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigateway"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// BackendInfrastructure holds all the infrastructure components
type BackendInfrastructure struct {
	Stack             awscdk.Stack
	VPC               awsec2.Vpc
	Database          awsrds.DatabaseInstance
	DbCredentials     awssecretsmanager.Secret
	JwtSecret         awssecretsmanager.Secret
	LambdaRole        awsiam.Role
	GithubCredentials awsiam.User
	AuthLambda        awslambda.Function
	MigrationLambda   awslambda.Function
	API               awsapigateway.RestApi
	BastionHost       awsec2.BastionHostLinux
	SecurityGroups    *SecurityGroups
}

type SecurityGroups struct {
	Database awsec2.SecurityGroup
	Lambda   awsec2.SecurityGroup
}

// NewKivaPlusBackendStack creates and configures the complete backend infrastructure
func NewKivaPlusBackendStack(scope constructs.Construct, id string, props *BackendStackProps) (*awscdk.Stack, *BackendStackOutputs) {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	infra := &BackendInfrastructure{Stack: stack}

	// Build infrastructure in logical order
	infra.createNetworking()
	infra.createSecrets()
	infra.createDatabase()
	infra.createIAM()
	infra.createLambdas()
	infra.createAPI()
	infra.setupAPIRoutes()
	infra.createBastionHost()

	// Create outputs
	outputs := CreateBackendOutputs(
		stack,
		infra.API,
		infra.Database,
		infra.JwtSecret,
		infra.DbCredentials,
		infra.VPC,
	)

	return &stack, outputs
}

// createNetworking sets up VPC and security groups
func (infra *BackendInfrastructure) createNetworking() {
	vpc, dbSecurityGroup, lambdaSecurityGroup := CreateVPC(infra.Stack)

	infra.VPC = vpc
	infra.SecurityGroups = &SecurityGroups{
		Database: dbSecurityGroup,
		Lambda:   lambdaSecurityGroup,
	}
}

// createSecrets sets up all required secrets
func (infra *BackendInfrastructure) createSecrets() {
	dbCredentials, jwtSecret := CreateJWTCredentials(infra.Stack)

	infra.DbCredentials = dbCredentials
	infra.JwtSecret = jwtSecret
}

// createDatabase sets up the RDS database
func (infra *BackendInfrastructure) createDatabase() {
	infra.Database = CreateDatabase(
		infra.Stack,
		infra.VPC,
		infra.DbCredentials,
		infra.SecurityGroups.Database,
	)
}

// createIAM sets up IAM roles and policies
func (infra *BackendInfrastructure) createIAM() {
	infra.LambdaRole = CreateLambdaRole(
		infra.Stack,
		infra.DbCredentials,
		infra.JwtSecret,
	)
	infra.GithubCredentials = CreateGitHubActionsUserSecure(
		infra.Stack,
		infra.DbCredentials,
	)
}

// createLambdas sets up all Lambda functions
func (infra *BackendInfrastructure) createLambdas() {
	commonEnv := infra.buildLambdaEnvironment()

	// Auth Lambda (handles login, register, protected routes)
	infra.AuthLambda = CreateLambda(
		infra.Stack,
		"AuthFunction",
		"../kivaplus-backend/dist/auth.zip",
		infra.LambdaRole,
		commonEnv,
		awscdk.Duration_Seconds(jsii.Number(30)),
		infra.VPC,
		infra.SecurityGroups.Lambda,
	)

	// Migration Lambda (handles database migrations)
	infra.MigrationLambda = CreateLambda(
		infra.Stack,
		"MigrationFunction",
		"../kivaplus-backend/dist/migrations.zip",
		infra.LambdaRole,
		commonEnv,
		awscdk.Duration_Minutes(jsii.Number(5)),
		infra.VPC,
		infra.SecurityGroups.Lambda,
	)
}

// buildLambdaEnvironment creates common environment variables for Lambda functions
func (infra *BackendInfrastructure) buildLambdaEnvironment() map[string]*string {
	return map[string]*string{
		"JWT_SECRET_NAME": infra.JwtSecret.SecretName(),
		"DB_SECRET_NAME":  infra.DbCredentials.SecretName(),
		"DB_HOST":         infra.Database.DbInstanceEndpointAddress(),
		"DB_PORT":         infra.Database.DbInstanceEndpointPort(),
		"DB_NAME":         jsii.String("kivaplusdb"),
	}
}

// createAPI sets up the API Gateway
func (infra *BackendInfrastructure) createAPI() {
	infra.API = CreateBackendApi(infra.Stack, infra.AuthLambda)
}

// setupAPIRoutes configures all API routes and their Lambda integrations
func (infra *BackendInfrastructure) setupAPIRoutes() {
	routes := []APIRoute{
		{Path: "login", Method: "POST", Lambda: infra.AuthLambda},
		{Path: "register", Method: "POST", Lambda: infra.AuthLambda},
		{Path: "protected", Method: "GET", Lambda: infra.AuthLambda},
		{Path: "migration", Method: "POST", Lambda: infra.MigrationLambda},
	}

	for _, route := range routes {
		CreateLambdaIntegration(infra.API, route.Path, route.Lambda, route.Method)
	}
}

// APIRoute represents an API Gateway route configuration
type APIRoute struct {
	Path   string
	Method string
	Lambda awslambda.Function
}

// createBastionHost sets up a bastion host for database access
func (infra *BackendInfrastructure) createBastionHost() {
	infra.BastionHost = CreateBastionHost(
		infra.Stack,
		infra.VPC,
		infra.SecurityGroups.Database,
	)
}

// CreateLambdaIntegration creates a Lambda integration for API Gateway
func CreateLambdaIntegration(api awsapigateway.RestApi, resource string, lambda awslambda.Function, method string) {
	api.Root().AddResource(jsii.String(resource), nil).AddMethod(
		jsii.String(method),
		awsapigateway.NewLambdaIntegration(lambda, &awsapigateway.LambdaIntegrationOptions{
			Proxy: jsii.Bool(true),
		}),
		&awsapigateway.MethodOptions{},
	)
}
