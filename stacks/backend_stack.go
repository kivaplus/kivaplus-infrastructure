package stacks

import (
	"stacks/config"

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
	Config            *config.Config
	VPC               awsec2.Vpc
	Database          awsrds.DatabaseInstance
	RDSProxy          awsrds.DatabaseProxy
	DbCredentials     awssecretsmanager.Secret
	JwtSecret         awssecretsmanager.Secret
	LambdaRole        awsiam.Role
	GithubCredentials awsiam.User
	AuthLambda        awslambda.Function
	API               awsapigateway.RestApi
	BastionHost       awsec2.BastionHostLinux
	SecurityGroups    *SecurityGroups
}

type SecurityGroups struct {
	Database awsec2.SecurityGroup
	Lambda   awsec2.SecurityGroup
}

// NewKivaPlusBackendStack creates and configures the complete backend infrastructure
func NewKivaPlusBackendStack(scope constructs.Construct, id string, props *BackendStackProps, cfg *config.Config) (*awscdk.Stack, *BackendStackOutputs) {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	infra := &BackendInfrastructure{
		Stack:  stack,
		Config: cfg,
	}

	// Build infrastructure in logical order
	infra.createNetworking()
	infra.createSecrets()
	infra.createDatabase()
	infra.createRDSProxy() // Only for production
	infra.createIAM()
	infra.createLambdas()
	infra.createAPI()
	infra.setupAPIRoutes()
	infra.createBastionHost() // Only for dev/staging
	infra.createSecurity()    // Security and monitoring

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

	// Create VPC endpoints for production
	if infra.Config.Network.EnableVPCEndpoints {
		CreateVPCEndpoints(infra.Stack, vpc)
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
	infra.Database = CreateDatabase(infra.Stack, &DatabaseProps{
		Vpc:             infra.VPC,
		DbCredentials:   infra.DbCredentials,
		DbSecurityGroup: infra.SecurityGroups.Database,
		Config:          infra.Config,
	})
}

// createRDSProxy sets up RDS Proxy for production
func (infra *BackendInfrastructure) createRDSProxy() {
	// Only create RDS Proxy for production
	if infra.Config.Environment == config.Production {
		infra.RDSProxy = CreateRDSProxy(infra.Stack, &RDSProxyProps{
			Vpc:                 infra.VPC,
			Database:            infra.Database,
			DatabaseSecret:      infra.DbCredentials,
			LambdaSecurityGroup: infra.SecurityGroups.Lambda,
		})
	}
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
		{Path: "protected", Method: "POST", Lambda: infra.AuthLambda}, // Changed to POST to match test script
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

// createBastionHost sets up a bastion host for database access (dev/staging only)
func (infra *BackendInfrastructure) createBastionHost() {
	// Only create bastion host for development and staging
	if infra.Config.Network.EnableBastion {
		infra.BastionHost = CreateBastionHost(
			infra.Stack,
			infra.VPC,
			infra.SecurityGroups.Database,
		)
	} else if infra.Config.Environment == config.Development {
		// Create Session Manager instance for development
		CreateSessionManagerInstance(infra.Stack, &SessionManagerInstanceProps{
			Vpc:                   infra.VPC,
			DatabaseSecurityGroup: infra.SecurityGroups.Database,
		})
	}
}

// createSecurity sets up security and monitoring
func (infra *BackendInfrastructure) createSecurity() {
	CreateSecurityStack(infra.Stack, &SecurityStackProps{
		Vpc:              infra.VPC,
		EnableGuardDuty:  infra.Config.Security.EnableGuardDuty,
		EnableConfig:     infra.Config.Security.EnableConfig,
		EnableCloudTrail: infra.Config.Security.EnableCloudTrail,
		EnableFlowLogs:   infra.Config.Network.EnableFlowLogs,
		LogRetentionDays: infra.Config.Monitoring.LogRetentionDays,
	})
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
