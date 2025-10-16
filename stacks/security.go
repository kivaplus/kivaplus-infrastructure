package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudtrail"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsconfig"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsguardduty"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/awss3"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type SecurityStackProps struct {
	Vpc              awsec2.Vpc
	EnableGuardDuty  bool
	EnableConfig     bool
	EnableCloudTrail bool
	EnableFlowLogs   bool
	LogRetentionDays awslogs.RetentionDays
}

func CreateSecurityStack(scope constructs.Construct, props *SecurityStackProps) {
	// Enable GuardDuty
	if props.EnableGuardDuty {
		awsguardduty.NewCfnDetector(scope, jsii.String("GuardDutyDetector"), &awsguardduty.CfnDetectorProps{
			Enable:                     jsii.Bool(true),
			FindingPublishingFrequency: jsii.String("FIFTEEN_MINUTES"),
		})
	}

	// Enable AWS Config
	if props.EnableConfig {
		createAWSConfig(scope)
	}

	// Enable CloudTrail
	if props.EnableCloudTrail {
		createCloudTrail(scope, props.LogRetentionDays)
	}

	// Enable VPC Flow Logs
	if props.EnableFlowLogs {
		createVPCFlowLogs(scope, props.Vpc, props.LogRetentionDays)
	}
}

func createAWSConfig(scope constructs.Construct) {
	// Create S3 bucket for Config
	configBucket := awss3.NewBucket(scope, jsii.String("ConfigBucket"), &awss3.BucketProps{
		BucketName:        jsii.String("kivaplus-config-" + *awscdk.Aws_ACCOUNT_ID() + "-" + *awscdk.Aws_REGION()),
		Encryption:        awss3.BucketEncryption_S3_MANAGED,
		BlockPublicAccess: awss3.BlockPublicAccess_BLOCK_ALL(),
		RemovalPolicy:     awscdk.RemovalPolicy_DESTROY,
		LifecycleRules: &[]*awss3.LifecycleRule{
			{
				Id:         jsii.String("DeleteOldConfigFiles"),
				Enabled:    jsii.Bool(true),
				Expiration: awscdk.Duration_Days(jsii.Number(90)),
			},
		},
	})

	// Create IAM role for Config
	configRole := awsiam.NewRole(scope, jsii.String("ConfigRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("config.amazonaws.com"), nil),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("service-role/ConfigRole")),
		},
	})

	// Grant Config access to the bucket
	configBucket.GrantReadWrite(configRole, nil)

	// Create Config Configuration Recorder
	awsconfig.NewCfnConfigurationRecorder(scope, jsii.String("ConfigRecorder"), &awsconfig.CfnConfigurationRecorderProps{
		Name:    jsii.String("kivaplus-config-recorder"),
		RoleArn: configRole.RoleArn(),
		RecordingGroup: &awsconfig.CfnConfigurationRecorder_RecordingGroupProperty{
			AllSupported:               jsii.Bool(true),
			IncludeGlobalResourceTypes: jsii.Bool(true),
			ResourceTypes:              &[]*string{},
		},
	})

	// Create Config Delivery Channel
	awsconfig.NewCfnDeliveryChannel(scope, jsii.String("ConfigDeliveryChannel"), &awsconfig.CfnDeliveryChannelProps{
		Name:         jsii.String("kivaplus-config-delivery-channel"),
		S3BucketName: configBucket.BucketName(),
	})

	// Add some basic Config Rules
	createConfigRules(scope)
}

func createConfigRules(scope constructs.Construct) {
	// Rule: RDS instances should have encryption enabled
	awsconfig.NewManagedRule(scope, jsii.String("RDSEncryptionRule"), &awsconfig.ManagedRuleProps{
		Identifier:  jsii.String("RDS_STORAGE_ENCRYPTED"),
		Description: jsii.String("Checks if RDS instances have encryption enabled"),
	})

	// Rule: Security groups should not allow unrestricted SSH access
	awsconfig.NewManagedRule(scope, jsii.String("SecurityGroupSSHRule"), &awsconfig.ManagedRuleProps{
		Identifier:  jsii.String("INCOMING_SSH_DISABLED"),
		Description: jsii.String("Checks if security groups disallow unrestricted SSH access"),
	})

	// Rule: Lambda functions should be in VPC
	awsconfig.NewManagedRule(scope, jsii.String("LambdaInVPCRule"), &awsconfig.ManagedRuleProps{
		Identifier:  jsii.String("LAMBDA_INSIDE_VPC"),
		Description: jsii.String("Checks if Lambda functions are configured to access VPC"),
	})

	// Rule: S3 buckets should have public access blocked
	awsconfig.NewManagedRule(scope, jsii.String("S3PublicAccessRule"), &awsconfig.ManagedRuleProps{
		Identifier:  jsii.String("S3_BUCKET_PUBLIC_ACCESS_PROHIBITED"),
		Description: jsii.String("Checks if S3 buckets have public access blocked"),
	})

	// Rule: Root access key check
	awsconfig.NewManagedRule(scope, jsii.String("RootAccessKeyRule"), &awsconfig.ManagedRuleProps{
		Identifier:  jsii.String("ROOT_ACCESS_KEY_CHECK"),
		Description: jsii.String("Checks if root access keys exist"),
	})
}

func createCloudTrail(scope constructs.Construct, logRetention awslogs.RetentionDays) {
	// Create S3 bucket for CloudTrail
	trailBucket := awss3.NewBucket(scope, jsii.String("CloudTrailBucket"), &awss3.BucketProps{
		BucketName:        jsii.String("kivaplus-cloudtrail-" + *awscdk.Aws_ACCOUNT_ID() + "-" + *awscdk.Aws_REGION()),
		Encryption:        awss3.BucketEncryption_S3_MANAGED,
		BlockPublicAccess: awss3.BlockPublicAccess_BLOCK_ALL(),
		RemovalPolicy:     awscdk.RemovalPolicy_DESTROY,
		LifecycleRules: &[]*awss3.LifecycleRule{
			{
				Id:         jsii.String("DeleteOldTrailFiles"),
				Enabled:    jsii.Bool(true),
				Expiration: awscdk.Duration_Days(jsii.Number(90)),
			},
		},
	})

	// Create CloudWatch log group for CloudTrail
	trailLogGroup := awslogs.NewLogGroup(scope, jsii.String("CloudTrailLogGroup"), &awslogs.LogGroupProps{
		LogGroupName:  jsii.String("/aws/cloudtrail/kivaplus"),
		Retention:     logRetention,
		RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
	})

	// Create CloudTrail
	awscloudtrail.NewTrail(scope, jsii.String("KivaplusCloudTrail"), &awscloudtrail.TrailProps{
		TrailName:                  jsii.String("kivaplus-trail"),
		Bucket:                     trailBucket,
		CloudWatchLogGroup:         trailLogGroup,
		IncludeGlobalServiceEvents: jsii.Bool(true),
		IsMultiRegionTrail:         jsii.Bool(true),
		EnableFileValidation:       jsii.Bool(true),
		SendToCloudWatchLogs:       jsii.Bool(true),
	})
}

func createVPCFlowLogs(scope constructs.Construct, vpc awsec2.Vpc, logRetention awslogs.RetentionDays) {
	// Create CloudWatch log group for VPC Flow Logs
	flowLogGroup := awslogs.NewLogGroup(scope, jsii.String("VPCFlowLogGroup"), &awslogs.LogGroupProps{
		LogGroupName:  jsii.String("/aws/vpc/flowlogs"),
		Retention:     logRetention,
		RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
	})

	// Create IAM role for VPC Flow Logs
	flowLogRole := awsiam.NewRole(scope, jsii.String("VPCFlowLogRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("vpc-flow-logs.amazonaws.com"), nil),
		InlinePolicies: &map[string]awsiam.PolicyDocument{
			"FlowLogPolicy": awsiam.NewPolicyDocument(&awsiam.PolicyDocumentProps{
				Statements: &[]awsiam.PolicyStatement{
					awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
						Effect: awsiam.Effect_ALLOW,
						Actions: &[]*string{
							jsii.String("logs:CreateLogGroup"),
							jsii.String("logs:CreateLogStream"),
							jsii.String("logs:PutLogEvents"),
							jsii.String("logs:DescribeLogGroups"),
							jsii.String("logs:DescribeLogStreams"),
						},
						Resources: &[]*string{
							flowLogGroup.LogGroupArn(),
						},
					}),
				},
			}),
		},
	})

	// Create VPC Flow Logs
	awsec2.NewFlowLog(scope, jsii.String("VPCFlowLog"), &awsec2.FlowLogProps{
		ResourceType:           awsec2.FlowLogResourceType_FromVpc(vpc),
		Destination:            awsec2.FlowLogDestination_ToCloudWatchLogs(flowLogGroup, flowLogRole),
		TrafficType:            awsec2.FlowLogTrafficType_ALL,
		MaxAggregationInterval: awsec2.FlowLogMaxAggregationInterval_ONE_MINUTE,
	})
}
