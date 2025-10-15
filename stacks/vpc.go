package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateVPC(scope constructs.Construct) (awsec2.Vpc, awsec2.SecurityGroup, awsec2.SecurityGroup) {
	vpc := awsec2.NewVpc(scope, jsii.String("KivaplusVPC"), &awsec2.VpcProps{
		VpcName:            jsii.String("kivaplus-vpc"),
		MaxAzs:             jsii.Number(2),
		NatGateways:        jsii.Number(0), // Use 0 para economizar em dev
		EnableDnsHostnames: jsii.Bool(true),
		EnableDnsSupport:   jsii.Bool(true),
		SubnetConfiguration: &[]*awsec2.SubnetConfiguration{
			{
				Name:       jsii.String("Public"),
				SubnetType: awsec2.SubnetType_PUBLIC,
				CidrMask:   jsii.Number(24),
			},
			{
				Name:       jsii.String("Private"),
				SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
				CidrMask:   jsii.Number(24),
			},
			{
				Name:       jsii.String("Isolated"),
				SubnetType: awsec2.SubnetType_PRIVATE_ISOLATED,
				CidrMask:   jsii.Number(24),
			},
		},
	})

	// ========== Security Groups ==========
	// Security Group para RDS
	dbSecurityGroup := awsec2.NewSecurityGroup(scope, jsii.String("DBSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              vpc,
		Description:      jsii.String("Security group for RDS database"),
		AllowAllOutbound: jsii.Bool(true),
	})

	// Security Group para Lambda
	lambdaSecurityGroup := awsec2.NewSecurityGroup(scope, jsii.String("LambdaSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              vpc,
		Description:      jsii.String("Security group for Lambda functions"),
		AllowAllOutbound: jsii.Bool(true),
	})

	// Permitir Lambda acessar RDS na porta 5432 (PostgreSQL)
	dbSecurityGroup.AddIngressRule(
		lambdaSecurityGroup,
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow Lambda to access RDS"),
		jsii.Bool(false),
	)

	// Permitir acesso de toda a VPC (inclui bastion host)
	dbSecurityGroup.AddIngressRule(
		awsec2.Peer_Ipv4(vpc.VpcCidrBlock()),
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow VPC access to RDS (includes bastion)"),
		jsii.Bool(false),
	)

	// Permitir acesso local para desenvolvimento (REMOVER EM PRODUÇÃO!)
	dbSecurityGroup.AddIngressRule(
		awsec2.Peer_AnyIpv4(),
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow local development access - REMOVE IN PRODUCTION"),
		jsii.Bool(false),
	)

	return vpc, dbSecurityGroup, lambdaSecurityGroup
}
