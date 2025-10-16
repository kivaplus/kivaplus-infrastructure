package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// CreateBastionHost creates a bastion host for secure database access
func CreateBastionHost(scope constructs.Construct, vpc awsec2.Vpc, dbSecurityGroup awsec2.SecurityGroup) awsec2.BastionHostLinux {
	// Security Group for Bastion Host
	bastionSecurityGroup := awsec2.NewSecurityGroup(scope, jsii.String("BastionSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              vpc,
		Description:      jsii.String("Security group for bastion host"),
		AllowAllOutbound: jsii.Bool(true),
	})

	// Allow SSH access from anywhere (can be restricted later)
	bastionSecurityGroup.AddIngressRule(
		awsec2.Peer_AnyIpv4(),
		awsec2.Port_Tcp(jsii.Number(22)),
		jsii.String("Allow SSH access for database connection"),
		jsii.Bool(false),
	)

	// Allow bastion to access RDS
	dbSecurityGroup.AddIngressRule(
		bastionSecurityGroup,
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow bastion to access RDS"),
		jsii.Bool(false),
	)

	// Create bastion host
	bastion := awsec2.NewBastionHostLinux(scope, jsii.String("KivaplusBastion"), &awsec2.BastionHostLinuxProps{
		Vpc:           vpc,
		SecurityGroup: bastionSecurityGroup,
		InstanceType:  awsec2.InstanceType_Of(awsec2.InstanceClass_BURSTABLE3, awsec2.InstanceSize_NANO),
		SubnetSelection: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PUBLIC,
		},
	})

	return bastion
}
