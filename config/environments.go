package config

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/jsii-runtime-go"
)

// Environment represents different deployment environments
type Environment string

const (
	Development Environment = "dev"
	Staging     Environment = "staging"
	Production  Environment = "prod"
)

// Config holds environment-specific configuration
type Config struct {
	Environment Environment

	// Database configuration
	Database DatabaseConfig

	// Network configuration
	Network NetworkConfig

	// Security configuration
	Security SecurityConfig

	// Monitoring configuration
	Monitoring MonitoringConfig
}

type DatabaseConfig struct {
	InstanceClass             awsec2.InstanceClass
	InstanceSize              awsec2.InstanceSize
	AllocatedStorage          int
	MaxAllocatedStorage       int
	BackupRetention           int
	MultiAZ                   bool
	DeletionProtection        bool
	EnableSSL                 bool
	EnablePerformanceInsights bool
	RemovalPolicy             awscdk.RemovalPolicy
}

type NetworkConfig struct {
	EnableBastion       bool
	EnableVPCEndpoints  bool
	EnableFlowLogs      bool
	BastionInstanceType awsec2.InstanceType
}

type SecurityConfig struct {
	EnableGuardDuty       bool
	EnableConfig          bool
	EnableCloudTrail      bool
	RestrictBastionAccess bool
	AllowedCIDRs          []string
}

type MonitoringConfig struct {
	EnableDetailedMonitoring bool
	EnableCloudWatch         bool
	EnableXRay               bool
	LogRetentionDays         awslogs.RetentionDays
}

// GetConfig returns configuration for the specified environment
func GetConfig(env Environment) *Config {
	switch env {
	case Development:
		return getDevelopmentConfig()
	case Staging:
		return getStagingConfig()
	case Production:
		return getProductionConfig()
	default:
		return getDevelopmentConfig()
	}
}

func getDevelopmentConfig() *Config {
	return &Config{
		Environment: Development,
		Database: DatabaseConfig{
			InstanceClass:             awsec2.InstanceClass_BURSTABLE3,
			InstanceSize:              awsec2.InstanceSize_SMALL,
			AllocatedStorage:          20,
			MaxAllocatedStorage:       100,
			BackupRetention:           7,
			MultiAZ:                   false,
			DeletionProtection:        false,
			EnableSSL:                 false, // Disabled for easier development
			EnablePerformanceInsights: true,
			RemovalPolicy:             awscdk.RemovalPolicy_DESTROY,
		},
		Network: NetworkConfig{
			EnableBastion:       true, // Enable Bastion for database access
			EnableVPCEndpoints:  true, // Keep Session Manager as alternative
			EnableFlowLogs:      false,
			BastionInstanceType: awsec2.InstanceType_Of(awsec2.InstanceClass_BURSTABLE3, awsec2.InstanceSize_NANO),
		},
		Security: SecurityConfig{
			EnableGuardDuty:       false,
			EnableConfig:          false,
			EnableCloudTrail:      false,
			RestrictBastionAccess: false,                 // Allow access from anywhere in dev
			AllowedCIDRs:          []string{"0.0.0.0/0"}, // Open access for development
		},
		Monitoring: MonitoringConfig{
			EnableDetailedMonitoring: false,
			EnableCloudWatch:         true,
			EnableXRay:               false,
			LogRetentionDays:         awslogs.RetentionDays_ONE_WEEK,
		},
	}
}

func getStagingConfig() *Config {
	return &Config{
		Environment: Staging,
		Database: DatabaseConfig{
			InstanceClass:             awsec2.InstanceClass_BURSTABLE3,
			InstanceSize:              awsec2.InstanceSize_MEDIUM,
			AllocatedStorage:          50,
			MaxAllocatedStorage:       200,
			BackupRetention:           14,
			MultiAZ:                   true,
			DeletionProtection:        true,
			EnableSSL:                 true,
			EnablePerformanceInsights: true,
			RemovalPolicy:             awscdk.RemovalPolicy_SNAPSHOT,
		},
		Network: NetworkConfig{
			EnableBastion:       true, // Keep for staging testing
			EnableVPCEndpoints:  true,
			EnableFlowLogs:      true,
			BastionInstanceType: awsec2.InstanceType_Of(awsec2.InstanceClass_BURSTABLE3, awsec2.InstanceSize_MICRO),
		},
		Security: SecurityConfig{
			EnableGuardDuty:       true,
			EnableConfig:          true,
			EnableCloudTrail:      true,
			RestrictBastionAccess: true,
			AllowedCIDRs:          []string{}, // Will be populated with office IPs
		},
		Monitoring: MonitoringConfig{
			EnableDetailedMonitoring: true,
			EnableCloudWatch:         true,
			EnableXRay:               true,
			LogRetentionDays:         awslogs.RetentionDays_ONE_MONTH,
		},
	}
}

func getProductionConfig() *Config {
	return &Config{
		Environment: Production,
		Database: DatabaseConfig{
			InstanceClass:             awsec2.InstanceClass_MEMORY5,
			InstanceSize:              awsec2.InstanceSize_LARGE,
			AllocatedStorage:          100,
			MaxAllocatedStorage:       1000,
			BackupRetention:           30,
			MultiAZ:                   true,
			DeletionProtection:        true,
			EnableSSL:                 true,
			EnablePerformanceInsights: true,
			RemovalPolicy:             awscdk.RemovalPolicy_RETAIN,
		},
		Network: NetworkConfig{
			EnableBastion:       false, // NO BASTION IN PRODUCTION
			EnableVPCEndpoints:  true,
			EnableFlowLogs:      true,
			BastionInstanceType: awsec2.InstanceType_Of(awsec2.InstanceClass_BURSTABLE3, awsec2.InstanceSize_MICRO), // Not used
		},
		Security: SecurityConfig{
			EnableGuardDuty:       true,
			EnableConfig:          true,
			EnableCloudTrail:      true,
			RestrictBastionAccess: true,
			AllowedCIDRs:          []string{}, // No bastion, so empty
		},
		Monitoring: MonitoringConfig{
			EnableDetailedMonitoring: true,
			EnableCloudWatch:         true,
			EnableXRay:               true,
			LogRetentionDays:         awslogs.RetentionDays_THREE_MONTHS,
		},
	}
}

// GetEnvironmentFromContext extracts environment from CDK context
func GetEnvironmentFromContext(app awscdk.App) Environment {
	envStr := app.Node().TryGetContext(jsii.String("environment"))
	if envStr == nil {
		return Development // Default to development
	}

	switch *envStr.(*string) {
	case "staging":
		return Staging
	case "production", "prod":
		return Production
	default:
		return Development
	}
}
