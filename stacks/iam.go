package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateLambdaRole(scope constructs.Construct, dbCredentials awssecretsmanager.Secret, jwtSecret awssecretsmanager.Secret) awsiam.Role {
	role := awsiam.NewRole(scope, jsii.String("LambdaExecutionRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("lambda.amazonaws.com"), nil),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("service-role/AWSLambdaBasicExecutionRole")),
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("service-role/AWSLambdaVPCAccessExecutionRole")),
		},
	})

	// Permissões para Secrets Manager
	dbCredentials.GrantRead(role, nil)
	jwtSecret.GrantRead(role, nil)

	return role
}

// // CreateGitHubActionsUser cria um usuário IAM para GitHub Actions com permissões para Secrets Manager
// func CreateGitHubActionsUser(scope constructs.Construct, dbCredentials awssecretsmanager.Secret) awsiam.User {
// 	// Criar usuário IAM
// 	user := awsiam.NewUser(scope, jsii.String("GitHubActionsMigrationsUser"), &awsiam.UserProps{
// 		UserName: jsii.String("github-actions-migrations"),
// 	})

// 	// Conceder permissão de leitura ao secret de credenciais do banco
// 	dbCredentials.GrantRead(user, nil)

// 	// Criar access key para o usuário
// 	accessKey := awsiam.NewAccessKey(scope, jsii.String("GitHubActionsAccessKey"), &awsiam.AccessKeyProps{
// 		User: user,
// 	})

// 	// Exportar as credenciais como outputs do CloudFormation
// 	// IMPORTANTE: Essas credenciais aparecerão nos outputs do CloudFormation
// 	// Você deve salvá-las imediatamente e depois deletar do CloudFormation outputs
// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsAccessKeyId"), &awscdk.CfnOutputProps{
// 		Value:       accessKey.AccessKeyId(),
// 		Description: jsii.String("Access Key ID for GitHub Actions (SALVE IMEDIATAMENTE!)"),
// 		ExportName:  jsii.String("kivaplus-github-actions-access-key-id"),
// 	})

// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsSecretAccessKey"), &awscdk.CfnOutputProps{
// 		Value:       accessKey.SecretAccessKey().UnsafeUnwrap(),
// 		Description: jsii.String("Secret Access Key for GitHub Actions (SALVE IMEDIATAMENTE!)"),
// 		ExportName:  jsii.String("kivaplus-github-actions-secret-access-key"),
// 	})

// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsUserArn"), &awscdk.CfnOutputProps{
// 		Value:       user.UserArn(),
// 		Description: jsii.String("ARN do usuário GitHub Actions"),
// 		ExportName:  jsii.String("kivaplus-github-actions-user-arn"),
// 	})

// 	return user
// }

// // CreateGitHubActionsUserWithPolicy cria usuário com política customizada mais restritiva
// func CreateGitHubActionsUserWithPolicy(scope constructs.Construct, dbCredentials awssecretsmanager.Secret, region string, accountId string) awsiam.User {
// 	// Criar usuário IAM
// 	user := awsiam.NewUser(scope, jsii.String("GitHubActionsMigrationsUser"), &awsiam.UserProps{
// 		UserName: jsii.String("github-actions-migrations"),
// 	})

// 	// Criar política inline customizada
// 	policyStatement := awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
// 		Sid:    jsii.String("ReadDatabaseCredentials"),
// 		Effect: awsiam.Effect_ALLOW,
// 		Actions: jsii.Strings(
// 			"secretsmanager:GetSecretValue",
// 			"secretsmanager:DescribeSecret",
// 		),
// 		Resources: jsii.Strings(
// 			*dbCredentials.SecretArn(),
// 		),
// 	})

// 	policy := awsiam.NewPolicy(scope, jsii.String("GitHubActionsSecretsManagerReadPolicy"), &awsiam.PolicyProps{
// 		PolicyName: jsii.String("GithubActionsSecretsManagerRead"),
// 		Statements: &[]awsiam.PolicyStatement{policyStatement},
// 	})

// 	policy.AttachToUser(user)

// 	// Criar access key
// 	accessKey := awsiam.NewAccessKey(scope, jsii.String("GitHubActionsAccessKey"), &awsiam.AccessKeyProps{
// 		User: user,
// 	})

// 	// Outputs
// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsAccessKeyId"), &awscdk.CfnOutputProps{
// 		Value:       accessKey.AccessKeyId(),
// 		Description: jsii.String("Access Key ID for GitHub Actions (SALVE IMEDIATAMENTE!)"),
// 	})

// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsSecretAccessKey"), &awscdk.CfnOutputProps{
// 		Value:       accessKey.SecretAccessKey().UnsafeUnwrap(),
// 		Description: jsii.String("Secret Access Key for GitHub Actions (SALVE IMEDIATAMENTE!)"),
// 	})

// 	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsUserArn"), &awscdk.CfnOutputProps{
// 		Value:       user.UserArn(),
// 		Description: jsii.String("ARN do usuário GitHub Actions"),
// 	})

// 	awscdk.NewCfnOutput(scope, jsii.String("DBCredentialsSecretArn"), &awscdk.CfnOutputProps{
// 		Value:       dbCredentials.SecretArn(),
// 		Description: jsii.String("ARN do secret de credenciais do banco"),
// 	})

// 	return user
// }

// CreateGitHubActionsUserSecure cria usuário sem expor credenciais nos outputs
// Você precisará gerar as access keys manualmente via console ou CLI
func CreateGitHubActionsUserSecure(scope constructs.Construct, dbCredentials awssecretsmanager.Secret) awsiam.User {
	// Criar usuário IAM
	user := awsiam.NewUser(scope, jsii.String("GitHubActionsMigrationsUser"), &awsiam.UserProps{
		UserName: jsii.String("github-actions-migrations"),
	})

	// Conceder permissão de leitura ao secret
	dbCredentials.GrantRead(user, nil)

	// Apenas exportar o ARN do usuário (sem credenciais)
	awscdk.NewCfnOutput(scope, jsii.String("GitHubActionsUserArn"), &awscdk.CfnOutputProps{
		Value:       user.UserArn(),
		Description: jsii.String("ARN do usuário GitHub Actions - gere access keys via AWS CLI"),
	})

	awscdk.NewCfnOutput(scope, jsii.String("DBCredentialsSecretName"), &awscdk.CfnOutputProps{
		Value:       dbCredentials.SecretName(),
		Description: jsii.String("Nome do secret de credenciais do banco"),
	})

	return user
}
