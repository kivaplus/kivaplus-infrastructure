package stacks

import (
	"stacks/config"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsrds"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type DatabaseProps struct {
	Vpc             awsec2.Vpc
	DbCredentials   awssecretsmanager.Secret
	DbSecurityGroup awsec2.SecurityGroup
	Config          *config.Config
}

func CreateDatabase(scope constructs.Construct, props *DatabaseProps) awsrds.DatabaseInstance {
	var parameterGroup awsrds.IParameterGroup

	// Create parameter group based on environment
	if props.Config.Database.EnableSSL {
		// Production: Force SSL connections
		parameterGroup = awsrds.NewParameterGroup(scope, jsii.String("KivaplusDBParameterGroup"), &awsrds.ParameterGroupProps{
			Engine: awsrds.DatabaseInstanceEngine_Postgres(&awsrds.PostgresInstanceEngineProps{
				Version: awsrds.PostgresEngineVersion_VER_17(),
			}),
			Parameters: &map[string]*string{
				"rds.force_ssl":              jsii.String("1"),    // Force SSL in production
				"log_statement":              jsii.String("all"),  // Log all statements for security
				"log_min_duration_statement": jsii.String("1000"), // Log slow queries
				"shared_preload_libraries":   jsii.String("pg_stat_statements"),
				"track_activity_query_size":  jsii.String("2048"),
				"pg_stat_statements.track":   jsii.String("all"),
			},
		})
	} else {
		// Development: Allow non-SSL connections
		parameterGroup = awsrds.NewParameterGroup(scope, jsii.String("KivaplusDBParameterGroup"), &awsrds.ParameterGroupProps{
			Engine: awsrds.DatabaseInstanceEngine_Postgres(&awsrds.PostgresInstanceEngineProps{
				Version: awsrds.PostgresEngineVersion_VER_17(),
			}),
			Parameters: &map[string]*string{
				"rds.force_ssl": jsii.String("0"), // Allow non-SSL for development
			},
		})
	}

	// Create the database instance
	database := awsrds.NewDatabaseInstance(scope, jsii.String("KivaplusDatabase"), &awsrds.DatabaseInstanceProps{
		Engine: awsrds.DatabaseInstanceEngine_Postgres(&awsrds.PostgresInstanceEngineProps{
			Version: awsrds.PostgresEngineVersion_VER_17(),
		}),
		InstanceType: awsec2.InstanceType_Of(
			props.Config.Database.InstanceClass,
			props.Config.Database.InstanceSize,
		),
		Vpc: props.Vpc,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PRIVATE_ISOLATED,
		},
		SecurityGroups: &[]awsec2.ISecurityGroup{props.DbSecurityGroup},
		DatabaseName:   jsii.String("kivaplusdb"),
		Credentials:    awsrds.Credentials_FromSecret(props.DbCredentials, jsii.String("kivaplusadmin")),
		ParameterGroup: parameterGroup,

		// Storage configuration
		AllocatedStorage:    jsii.Number(props.Config.Database.AllocatedStorage),
		MaxAllocatedStorage: jsii.Number(props.Config.Database.MaxAllocatedStorage),
		StorageEncrypted:    jsii.Bool(true), // Always encrypt storage

		// Backup configuration
		BackupRetention:        awscdk.Duration_Days(jsii.Number(props.Config.Database.BackupRetention)),
		DeleteAutomatedBackups: jsii.Bool(!props.Config.Database.DeletionProtection),
		DeletionProtection:     jsii.Bool(props.Config.Database.DeletionProtection),

		// Availability configuration
		MultiAz:            jsii.Bool(props.Config.Database.MultiAZ),
		PubliclyAccessible: jsii.Bool(false), // Never publicly accessible

		// Monitoring
		MonitoringInterval:          awscdk.Duration_Seconds(jsii.Number(60)),
		EnablePerformanceInsights:   jsii.Bool(props.Config.Database.EnablePerformanceInsights),
		PerformanceInsightRetention: awsrds.PerformanceInsightRetention_DEFAULT,

		// Lifecycle
		RemovalPolicy: props.Config.Database.RemovalPolicy,

		// Maintenance
		AutoMinorVersionUpgrade:    jsii.Bool(true),
		PreferredMaintenanceWindow: jsii.String("sun:03:00-sun:04:00"), // Sunday 3-4 AM UTC
		PreferredBackupWindow:      jsii.String("02:00-03:00"),         // 2-3 AM UTC
	})

	// Add tags based on environment
	awscdk.Tags_Of(database).Add(jsii.String("Name"), jsii.String("KivaPlus Database"), nil)
	awscdk.Tags_Of(database).Add(jsii.String("Environment"), jsii.String(string(props.Config.Environment)), nil)
	awscdk.Tags_Of(database).Add(jsii.String("Backup"), jsii.String("Required"), nil)

	if props.Config.Environment == config.Production {
		awscdk.Tags_Of(database).Add(jsii.String("CriticalData"), jsii.String("true"), nil)
		awscdk.Tags_Of(database).Add(jsii.String("ComplianceRequired"), jsii.String("true"), nil)
	}

	return database
}
