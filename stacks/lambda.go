package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateLambda(scope constructs.Construct, name string, path string, role awsiam.Role, env map[string]*string, timeout awscdk.Duration, vpc awsec2.Vpc, lambdaSecurityGroup awsec2.SecurityGroup) awslambda.Function {
	return awslambda.NewFunction(scope, jsii.String(name), &awslambda.FunctionProps{
		Runtime:     awslambda.Runtime_PROVIDED_AL2023(),
		Code:        awslambda.Code_FromAsset(jsii.String(path), nil),
		Handler:     jsii.String("main"),
		Role:        role,
		Environment: &env,
		Timeout:     timeout,
		MemorySize:  jsii.Number(512),
		Vpc:         vpc,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroups: &[]awsec2.ISecurityGroup{lambdaSecurityGroup},
	})
}
