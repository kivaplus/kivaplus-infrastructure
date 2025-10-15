package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateJWTCredentials(scope constructs.Construct) (awssecretsmanager.Secret, awssecretsmanager.Secret) {
	dbCredentials := awssecretsmanager.NewSecret(scope, jsii.String("DBCredentials"), &awssecretsmanager.SecretProps{
		SecretName:  jsii.String("kivaplus/db-credentials"),
		Description: jsii.String("Database credentials for Kivaplus"),
		GenerateSecretString: &awssecretsmanager.SecretStringGenerator{
			SecretStringTemplate: jsii.String(`{"username": "kivaplusadmin"}`),
			GenerateStringKey:    jsii.String("password"),
			ExcludeCharacters:    jsii.String(`"@/\`),
			PasswordLength:       jsii.Number(32),
		},
	})
	jwtSecret := awssecretsmanager.NewSecret(scope, jsii.String("JWTSecret"), &awssecretsmanager.SecretProps{
		SecretName:  jsii.String("kivaplus/jwt-secret"),
		Description: jsii.String("JWT Secret for authentication"),
		GenerateSecretString: &awssecretsmanager.SecretStringGenerator{
			SecretStringTemplate: jsii.String(`{"jwt_secret": ""}`),
			GenerateStringKey:    jsii.String("jwt_secret"),
			ExcludeCharacters:    jsii.String(`"@/\`),
			PasswordLength:       jsii.Number(64),
		},
	})

	return dbCredentials, jwtSecret
}
