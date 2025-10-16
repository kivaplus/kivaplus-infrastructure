package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type RDSProxyProps struct {
	Vpc                 awsec2.Vpc
	Database            awsrds.DatabaseInstance
	DatabaseSecret      awssecretsmanager.Secret
	LambdaSecurityGroup awsec2.SecurityGroup
}

func CreateRDSProxy(scope constructs.Construct, props *RDSProxyProps) awsrds.DatabaseProxy {
	// Create IAM role for RDS Proxy
	proxyRole := awsiam.NewRole(scope, jsii.String("RDSProxyRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("rds.amazonaws.com"), nil),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("AmazonRDSEnhancedMonitoringRole")),
		},
		InlinePolicies: &map[string]awsiam.PolicyDocument{
			"SecretsManagerAccess": awsiam.NewPolicyDocument(&awsiam.PolicyDocumentProps{
				Statements: &[]awsiam.PolicyStatement{
					awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
						Effect: awsiam.Effect_ALLOW,
						Actions: &[]*string{
							jsii.String("secretsmanager:GetSecretValue"),
							jsii.String("secretsmanager:DescribeSecret"),
						},
						Resources: &[]*string{
							props.DatabaseSecret.SecretArn(),
						},
					}),
					awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
						Effect: awsiam.Effect_ALLOW,
						Actions: &[]*string{
							jsii.String("kms:Decrypt"),
						},
						Resources: &[]*string{
							jsii.String("*"),
						},
						Conditions: &map[string]interface{}{
							"StringEquals": map[string]interface{}{
								"kms:ViaService": jsii.String("secretsmanager.us-east-1.amazonaws.com"),
							},
						},
					}),
				},
			}),
		},
	})

	// Create security group for RDS Proxy
	proxySecurityGroup := awsec2.NewSecurityGroup(scope, jsii.String("RDSProxySecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              props.Vpc,
		Description:      jsii.String("Security group for RDS Proxy"),
		AllowAllOutbound: jsii.Bool(false),
	})

	// Allow Lambda to connect to RDS Proxy
	proxySecurityGroup.AddIngressRule(
		props.LambdaSecurityGroup,
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow Lambda to connect to RDS Proxy"),
		jsii.Bool(false),
	)

	// Allow RDS Proxy to connect to RDS
	dbSecurityGroups := props.Database.Connections().SecurityGroups()
	proxySecurityGroup.AddEgressRule(
		awsec2.Peer_SecurityGroupId((*dbSecurityGroups)[0].SecurityGroupId(), nil),
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow RDS Proxy to connect to RDS"),
		jsii.Bool(false),
	)

	// Create log group for RDS Proxy
	// logGroup := awslogs.NewLogGroup(scope, jsii.String("RDSProxyLogGroup"), &awslogs.LogGroupProps{
	// 	Retention:     awslogs.RetentionDays_ONE_MONTH,
	// 	RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
	// })
	// Create RDS Proxy
	proxy := awsrds.NewDatabaseProxy(scope, jsii.String("KivaplusRDSProxy"), &awsrds.DatabaseProxyProps{
		ProxyTarget: awsrds.ProxyTarget_FromInstance(props.Database),
		Secrets:     &[]awssecretsmanager.ISecret{props.DatabaseSecret},
		Vpc:         props.Vpc,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups: &[]awsec2.ISecurityGroup{proxySecurityGroup},
		Role:           proxyRole,

		// Proxy configuration
		BorrowTimeout:             awscdk.Duration_Seconds(jsii.Number(120)),
		IdleClientTimeout:         awscdk.Duration_Minutes(jsii.Number(30)),
		MaxConnectionsPercent:     jsii.Number(100),
		MaxIdleConnectionsPercent: jsii.Number(50),

		// Enable logging
		DebugLogging: jsii.Bool(true),
		RequireTLS:   jsii.Bool(true),
	})

	// Add tags
	awscdk.Tags_Of(proxy).Add(jsii.String("Name"), jsii.String("KivaPlus RDS Proxy"), nil)
	awscdk.Tags_Of(proxy).Add(jsii.String("Environment"), jsii.String("production"), nil)

	return proxy
}
