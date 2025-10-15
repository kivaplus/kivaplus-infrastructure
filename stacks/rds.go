package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateDatabase(scope constructs.Construct, vpc awsec2.Vpc, dbCredentials awssecretsmanager.Secret, dbSecurityGroup awsec2.SecurityGroup) awsrds.DatabaseInstance {
	// Create parameter group to allow non-SSL connections for development
	parameterGroup := awsrds.NewParameterGroup(scope, jsii.String("KivaplusDBParameterGroup"), &awsrds.ParameterGroupProps{
		Engine: awsrds.DatabaseInstanceEngine_Postgres(&awsrds.PostgresInstanceEngineProps{
			Version: awsrds.PostgresEngineVersion_VER_17(),
		}),
		Parameters: &map[string]*string{
			"rds.force_ssl": jsii.String("0"), // Allow non-SSL connections for dev
		},
	})

	return awsrds.NewDatabaseInstance(scope, jsii.String("KivaplusDatabase"), &awsrds.DatabaseInstanceProps{
		Engine: awsrds.DatabaseInstanceEngine_Postgres(&awsrds.PostgresInstanceEngineProps{
			Version: awsrds.PostgresEngineVersion_VER_17(),
		}),
		InstanceType: awsec2.InstanceType_Of(
			awsec2.InstanceClass_BURSTABLE3,
			awsec2.InstanceSize_SMALL, // Para dev, use SMALL ou MEDIUM em prod
		),
		Vpc: vpc,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_ISOLATED,
		},
		SecurityGroups:         &[]awsec2.ISecurityGroup{dbSecurityGroup},
		DatabaseName:           jsii.String("kivaplusdb"),
		Credentials:            awsrds.Credentials_FromSecret(dbCredentials, jsii.String("kivaplusadmin")),
		ParameterGroup:         parameterGroup,
		AllocatedStorage:       jsii.Number(20),
		MaxAllocatedStorage:    jsii.Number(100),
		BackupRetention:        awscdk.Duration_Days(jsii.Number(7)),
		DeleteAutomatedBackups: jsii.Bool(true),
		RemovalPolicy:          awscdk.RemovalPolicy_SNAPSHOT, // Use RETAIN em prod
		PubliclyAccessible:     jsii.Bool(false),
		MultiAz:                jsii.Bool(false), // true em prod
	})
}
