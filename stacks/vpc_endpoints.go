package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateVPCEndpoints(scope constructs.Construct, vpc awsec2.Vpc) {
	// Security group for VPC endpoints
	endpointSecurityGroup := awsec2.NewSecurityGroup(scope, jsii.String("VPCEndpointsSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              vpc,
		Description:      jsii.String("Security group for VPC endpoints"),
		AllowAllOutbound: jsii.Bool(false),
	})

	// Allow HTTPS traffic from VPC
	endpointSecurityGroup.AddIngressRule(
		awsec2.Peer_Ipv4(vpc.VpcCidrBlock()),
		awsec2.Port_Tcp(jsii.Number(443)),
		jsii.String("Allow HTTPS from VPC"),
		jsii.Bool(false),
	)

	// S3 Gateway Endpoint (free)
	vpc.AddGatewayEndpoint(jsii.String("S3Endpoint"), &awsec2.GatewayVpcEndpointOptions{
		Service: awsec2.GatewayVpcEndpointAwsService_S3(),
		Subnets: &[]*awsec2.SubnetSelection{
			{SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS},
			{SubnetType: awsec2.SubnetType_PRIVATE_ISOLATED},
		},
	})

	// Secrets Manager Interface Endpoint
	vpc.AddInterfaceEndpoint(jsii.String("SecretsManagerEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_SECRETS_MANAGER(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	// Systems Manager Interface Endpoints (for Session Manager)
	vpc.AddInterfaceEndpoint(jsii.String("SSMEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_SSM(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	vpc.AddInterfaceEndpoint(jsii.String("SSMMessagesEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_SSM_MESSAGES(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	vpc.AddInterfaceEndpoint(jsii.String("EC2MessagesEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_EC2_MESSAGES(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	// CloudWatch Logs Interface Endpoint
	vpc.AddInterfaceEndpoint(jsii.String("CloudWatchLogsEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_CLOUDWATCH_LOGS(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	// Lambda Interface Endpoint
	vpc.AddInterfaceEndpoint(jsii.String("LambdaEndpoint"), &awsec2.InterfaceVpcEndpointOptions{
		Service: awsec2.InterfaceVpcEndpointAwsService_LAMBDA(),
		Subnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups:    &[]awsec2.ISecurityGroup{endpointSecurityGroup},
		PrivateDnsEnabled: jsii.Bool(true),
	})

	// Add tags
	awscdk.Tags_Of(endpointSecurityGroup).Add(jsii.String("Name"), jsii.String("VPC Endpoints Security Group"), nil)
}
