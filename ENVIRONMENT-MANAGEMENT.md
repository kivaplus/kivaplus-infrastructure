# 🌍 Environment Management Guide

This guide explains how to manage multiple environments (dev, staging, production) for the KivaPlus project.

## 🎯 Architecture Overview

### **Separate Stacks Approach**
We use **separate CloudFormation stacks** for each environment:
- `KivaPlus-Backend-dev` - Development environment
- `KivaPlus-Backend-staging` - Staging environment
- `KivaPlus-Backend-prod` - Production environment

### **Benefits**
- ✅ **Complete isolation** between environments
- ✅ **Independent deployments** and rollbacks
- ✅ **Environment-specific configurations**
- ✅ **Separate cost tracking**
- ✅ **Different security policies**
- ✅ **Safe testing** without affecting other environments

## 🏗️ Environment Configurations

### **Development**
- **Purpose**: Local development and testing
- **Database**: Single AZ, small instance, no SSL
- **Security**: Minimal (no GuardDuty, CloudTrail)
- **Access**: Session Manager instance for database access
- **Cost**: ~$50-100/month

### **Staging**
- **Purpose**: Pre-production testing
- **Database**: Multi-AZ, medium instance, SSL enforced
- **Security**: Full security suite enabled
- **Access**: Session Manager + VPC endpoints
- **Cost**: ~$200-400/month

### **Production**
- **Purpose**: Live application
- **Database**: Multi-AZ, large instance, SSL enforced, deletion protection
- **Security**: Full security suite + enhanced monitoring
- **Access**: Lambda-only (no direct access instances)
- **Cost**: ~$500-1000/month

## 🚀 Deployment Workflow

### **1. Set Up AWS Profiles**
```bash
# Configure separate AWS profiles (recommended)
aws configure --profile dev
aws configure --profile staging
aws configure --profile prod

# Or use separate AWS accounts (best practice)
aws configure --profile kivaplus-dev
aws configure --profile kivaplus-staging
aws configure --profile kivaplus-prod
```

### **2. Deploy Environments**
```bash
# Development
./scripts/switch-environment.sh dev
./scripts/deploy-dev.sh

# Staging
./scripts/switch-environment.sh staging
./scripts/deploy-staging.sh

# Production
./scripts/switch-environment.sh prod
./scripts/deploy-production.sh
```

### **3. Manage Environments**
```bash
# List all environments
./scripts/list-environments.sh

# Switch between environments
./scripts/switch-environment.sh dev

# Destroy an environment (careful!)
./scripts/destroy-environment.sh dev
```

## 📊 Environment Lifecycle

### **Development Environment**
```bash
# Daily workflow
./scripts/switch-environment.sh dev
./scripts/deploy-dev.sh

# Connect to database
cd ../kivaplus-backend
make connect-ssm

# Run migrations
source ~/scripts/get-db-env.sh
go run ./cmd/migrate -action=up
```

### **Staging Environment**
```bash
# Deploy for testing
./scripts/switch-environment.sh staging
./scripts/deploy-staging.sh

# Test migrations
cd ../kivaplus-backend
./scripts/run-production-migrations.sh  # Uses Lambda
```

### **Production Environment**
```bash
# Production deployment (with confirmations)
./scripts/switch-environment.sh prod
./scripts/deploy-production.sh

# Run migrations via Lambda
cd ../kivaplus-backend
./scripts/run-production-migrations.sh
```

## 🔒 Security Best Practices

### **AWS Account Separation**
```bash
# Recommended account structure
kivaplus-dev@company.com      # Development account
kivaplus-staging@company.com  # Staging account
kivaplus-prod@company.com     # Production account
```

### **IAM Policies**
- **Developers**: Access to dev + staging
- **DevOps**: Access to all environments
- **Production**: Restricted access, approval required

### **Resource Naming**
```bash
# Automatic environment-specific naming
KivaPlus-Backend-dev-KivaplusDatabase
KivaPlus-Backend-staging-KivaplusDatabase
KivaPlus-Backend-prod-KivaplusDatabase
```

## 💰 Cost Management

### **Cost Tracking by Environment**
```bash
# Each environment has separate billing
aws ce get-cost-and-usage \
  --time-period Start=2024-01-01,End=2024-01-31 \
  --granularity MONTHLY \
  --metrics BlendedCost \
  --group-by Type=DIMENSION,Key=SERVICE \
  --filter file://cost-filter-dev.json
```

### **Cost Optimization**
- **Development**: Destroy when not needed
- **Staging**: Scale down during off-hours
- **Production**: Right-size based on usage

## 🔄 CI/CD Integration

### **GitHub Actions Workflow**
```yaml
# .github/workflows/deploy.yml
name: Deploy to Environment

on:
  push:
    branches:
      - main        # → staging
      - develop     # → dev
  release:
    types: [created] # → production

jobs:
  deploy-dev:
    if: github.ref == 'refs/heads/develop'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Deploy to Development
        run: |
          cd infra
          ./scripts/deploy-dev.sh
        env:
          AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID_DEV }}
          AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY_DEV }}

  deploy-staging:
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Deploy to Staging
        run: |
          cd infra
          ./scripts/deploy-staging.sh
        env:
          AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID_STAGING }}
          AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY_STAGING }}

  deploy-production:
    if: github.event_name == 'release'
    runs-on: ubuntu-latest
    environment: production  # Requires approval
    steps:
      - uses: actions/checkout@v3
      - name: Deploy to Production
        run: |
          cd infra
          ./scripts/deploy-production.sh
        env:
          AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID_PROD }}
          AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY_PROD }}
```

## 🛠️ Troubleshooting

### **Common Issues**

**Stack Already Exists**
```bash
# If you get "stack already exists" error
aws cloudformation describe-stacks --stack-name KivaPlus-Backend-dev
# Check if it's in a failed state, then delete and redeploy
```

**Wrong Environment**
```bash
# Always verify which environment you're in
./scripts/switch-environment.sh
aws sts get-caller-identity
```

**Resource Conflicts**
```bash
# Each environment should be completely isolated
# If you see conflicts, check resource naming
```

## 📚 Additional Resources

- [AWS CDK Best Practices](https://docs.aws.amazon.com/cdk/v2/guide/best-practices.html)
- [AWS Multi-Account Strategy](https://aws.amazon.com/organizations/getting-started/best-practices/)
- [Infrastructure as Code Best Practices](https://docs.aws.amazon.com/whitepapers/latest/introduction-devops-aws/infrastructure-as-code.html)

---

**Remember**: Always test in development first, then staging, then production! 🚀
