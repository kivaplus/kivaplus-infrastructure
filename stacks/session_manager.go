package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type SessionManagerInstanceProps struct {
	Vpc                   awsec2.Vpc
	DatabaseSecurityGroup awsec2.SecurityGroup
}

func CreateSessionManagerInstance(scope constructs.Construct, props *SessionManagerInstanceProps) awsec2.Instance {
	// Create IAM role for Session Manager instance
	sessionManagerRole := awsiam.NewRole(scope, jsii.String("SessionManagerInstanceRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("ec2.amazonaws.com"), nil),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			// Core Session Manager permissions
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("AmazonSSMManagedInstanceCore")),
			// CloudWatch agent permissions
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("CloudWatchAgentServerPolicy")),
		},
		InlinePolicies: &map[string]awsiam.PolicyDocument{
			"DatabaseAccess": awsiam.NewPolicyDocument(&awsiam.PolicyDocumentProps{
				Statements: &[]awsiam.PolicyStatement{
					awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
						Effect: awsiam.Effect_ALLOW,
						Actions: &[]*string{
							jsii.String("secretsmanager:GetSecretValue"),
							jsii.String("secretsmanager:DescribeSecret"),
						},
						Resources: &[]*string{
							jsii.String("arn:aws:secretsmanager:*:*:secret:kivaplus/*"),
						},
					}),
				},
			}),
		},
	})

	// Create security group for Session Manager instance
	sessionManagerSG := awsec2.NewSecurityGroup(scope, jsii.String("SessionManagerSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:              props.Vpc,
		Description:      jsii.String("Security group for Session Manager instance"),
		AllowAllOutbound: jsii.Bool(true),
	})

	// Allow Session Manager instance to connect to RDS
	props.DatabaseSecurityGroup.AddIngressRule(
		sessionManagerSG,
		awsec2.Port_Tcp(jsii.Number(5432)),
		jsii.String("Allow Session Manager instance to connect to RDS"),
		jsii.Bool(false),
	)

	// User data script to install PostgreSQL client and other tools
	userData := awsec2.UserData_ForLinux(&awsec2.LinuxUserDataOptions{})

	// Add commands one by one with jsii.String()
	userData.AddCommands(jsii.String("yum update -y"))
	userData.AddCommands(jsii.String("amazon-linux-extras install postgresql14 -y"))
	userData.AddCommands(jsii.String("yum install -y jq git"))

	// Install Go
	userData.AddCommands(jsii.String("wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz"))
	userData.AddCommands(jsii.String("tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz"))
	userData.AddCommands(jsii.String("echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile"))
	userData.AddCommands(jsii.String("ln -s /usr/local/go/bin/go /usr/bin/go"))

	// Install AWS CLI v2
	userData.AddCommands(jsii.String("curl \"https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip\" -o \"awscliv2.zip\""))
	userData.AddCommands(jsii.String("unzip awscliv2.zip"))
	userData.AddCommands(jsii.String("./aws/install --update"))

	// Create helper scripts directory
	userData.AddCommands(jsii.String("mkdir -p /home/ssm-user/scripts"))

	// Create database connection script
	userData.AddCommands(jsii.String(`cat > /home/ssm-user/scripts/connect-db.sh << 'EOF'
#!/bin/bash
SECRET_JSON=$(aws secretsmanager get-secret-value --secret-id kivaplus/db-credentials --region us-east-1 --query SecretString --output text)
DB_USER=$(echo "$SECRET_JSON" | jq -r '.username')
DB_PASSWORD=$(echo "$SECRET_JSON" | jq -r '.password')
DB_HOST=$(aws rds describe-db-instances --region us-east-1 --query "DBInstances[?DBInstanceStatus=='available'].Endpoint.Address | [0]" --output text)

echo "Connecting to database..."
echo "Host: $DB_HOST"
echo "User: $DB_USER"
echo "Database: kivaplusdb"
echo ""
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -U "$DB_USER" -d kivaplusdb
EOF`))

	// Create environment setup script
	userData.AddCommands(jsii.String(`cat > /home/ssm-user/scripts/get-db-env.sh << 'EOF'
#!/bin/bash
SECRET_JSON=$(aws secretsmanager get-secret-value --secret-id kivaplus/db-credentials --region us-east-1 --query SecretString --output text)
DB_USER=$(echo "$SECRET_JSON" | jq -r '.username')
DB_PASSWORD=$(echo "$SECRET_JSON" | jq -r '.password')
DB_HOST=$(aws rds describe-db-instances --region us-east-1 --query "DBInstances[?DBInstanceStatus=='available'].Endpoint.Address | [0]" --output text)

export DATABASE_URL="postgresql://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:5432/kivaplusdb?sslmode=disable"
echo "Database environment variables exported"
echo "DATABASE_URL is ready for use"
EOF`))

	// Create migration helper script
	userData.AddCommands(jsii.String(`cat > /home/ssm-user/scripts/run-migrations.sh << 'EOF'
#!/bin/bash
cd /tmp
rm -rf kivaplus-backend
echo "Note: You need to upload your code or clone from a repository"
echo "Example: git clone https://github.com/your-org/kivaplus.git"
echo "Then: cd kivaplus/kivaplus-backend && source /home/ssm-user/scripts/get-db-env.sh && go run ./cmd/migrate -action=up"
EOF`))

	// Make scripts executable
	userData.AddCommands(jsii.String("chmod +x /home/ssm-user/scripts/*.sh"))
	userData.AddCommands(jsii.String("chown -R ssm-user:ssm-user /home/ssm-user/scripts"))

	// Create welcome message
	userData.AddCommands(jsii.String(`cat > /etc/motd << 'EOF'

🚀 KivaPlus Database Access Instance

Available tools:
  - PostgreSQL client (psql)
  - AWS CLI v2
  - Go 1.21.5
  - jq, git

Helper scripts in /home/ssm-user/scripts/:
  - connect-db.sh       - Connect to PostgreSQL database
  - get-db-env.sh       - Export DATABASE_URL environment variable
  - run-migrations.sh   - Instructions for running migrations

Quick start:
  1. Connect to database: ~/scripts/connect-db.sh
  2. Set up environment: source ~/scripts/get-db-env.sh
  3. Clone your code and run migrations

EOF`))

	// Create the EC2 instance
	instance := awsec2.NewInstance(scope, jsii.String("SessionManagerInstance"), &awsec2.InstanceProps{
		InstanceType: awsec2.InstanceType_Of(awsec2.InstanceClass_BURSTABLE3, awsec2.InstanceSize_MICRO),
		MachineImage: awsec2.MachineImage_LatestAmazonLinux2(&awsec2.AmazonLinux2ImageSsmParameterProps{}),
		Vpc:          props.Vpc,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_WITH_EGRESS,
		},
		SecurityGroup: sessionManagerSG,
		Role:          sessionManagerRole,
		UserData:      userData,

		// Enable detailed monitoring
		DetailedMonitoring: jsii.Bool(false),

		// Instance metadata options for security
		RequireImdsv2: jsii.Bool(true),
	})

	// Add tags
	awscdk.Tags_Of(instance).Add(jsii.String("Name"), jsii.String("KivaPlus Session Manager Instance"), nil)
	awscdk.Tags_Of(instance).Add(jsii.String("Purpose"), jsii.String("Database Access"), nil)
	awscdk.Tags_Of(instance).Add(jsii.String("Environment"), jsii.String("development"), nil)

	return instance
}
