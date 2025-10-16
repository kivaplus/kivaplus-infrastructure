# 🚀 Production Deployment Guide

This guide covers deploying KivaPlus to production with enterprise-grade security and reliability.

## 🎯 Production Architecture Overview

### What Changes in Production:
- ❌ **No Bastion Host** - Eliminated for security
- ✅ **RDS Proxy** - Connection pooling and IAM auth
- ✅ **SSL/TLS Enforced** - All database connections encrypted
- ✅ **Multi-AZ RDS** - High availability
- ✅ **VPC Endpoints** - Private AWS service access
- ✅ **Security Services** - GuardDuty, Config, CloudTrail
- ✅ **Enhanced Monitoring** - Detailed metrics and logging
- ✅ **Deletion Protection** - Prevents accidental data loss

## 🚀 Deployment Steps

### 1. Pre-Deployment Checklist

```bash
# Verify AWS credentials
aws sts get-caller-identity

# Ensure you're in the right account/region
echo "Account: $(aws sts get-caller-identity --query Account --output text)"
echo "Region: $AWS_DEFAULT_REGION"

# Test in staging first
cd infra && ./scripts/deploy-staging.sh
```

### 2. Deploy to Production

```bash
cd infra
./scripts/deploy-production.sh
```

**This will:**
- Deploy production-grade infrastructure
- Enable all security services
- Configure high-availability database
- Set up monitoring and logging

### 3. Post-Deployment Verification

```bash
# Check stack status
aws cloudformation describe-stacks --stack-name KivaPlus-Backend-prod

# Verify RDS instance
aws rds describe-db-instances --query "DBInstances[?contains(DBInstanceIdentifier, 'prod')]"

# Check Lambda functions
aws lambda list-functions --query "Functions[?contains(FunctionName, 'prod')]"
```

## 🔒 Database Access in Production

### Option 1: Lambda Functions (Recommended)
```bash
# Run migrations via Lambda
./scripts/run-production-migrations.sh

# Database operations via Lambda functions
aws lambda invoke --function-name KivaPlus-Backend-prod-MigrationFunction
```

### Option 2: Systems Manager Session Manager
```bash
# Connect via Session Manager (requires temporary instance)
./scripts/connect-production.sh
```

### Option 3: RDS Proxy Direct Connection
```bash
# Get RDS Proxy endpoint
aws rds describe-db-proxies --query "DBProxies[?contains(DBProxyName, 'prod')]"

# Connect using proxy endpoint (from Lambda or authorized instance)
```

## 🔧 Environment Configuration

### Development vs Production

| Feature | Development | Production |
|---------|-------------|------------|
| Bastion Host | ✅ Enabled | ❌ Disabled |
| SSL Enforcement | ❌ Disabled | ✅ Enabled |
| Multi-AZ | ❌ Single AZ | ✅ Multi-AZ |
| Backup Retention | 7 days | 30 days |
| Deletion Protection | ❌ Disabled | ✅ Enabled |
| GuardDuty | ❌ Disabled | ✅ Enabled |
| CloudTrail | ❌ Disabled | ✅ Enabled |
| VPC Endpoints | ❌ Disabled | ✅ Enabled |
| RDS Proxy | ❌ Disabled | ✅ Enabled |

## 📊 Monitoring and Alerting

### CloudWatch Dashboards
- Database performance metrics
- Lambda function metrics
- API Gateway metrics
- Security events

### Recommended Alarms
```bash
# Database CPU utilization
aws cloudwatch put-metric-alarm --alarm-name "RDS-CPU-High" \
  --alarm-description "RDS CPU > 80%" \
  --metric-name CPUUtilization \
  --namespace AWS/RDS \
  --statistic Average \
  --period 300 \
  --threshold 80 \
  --comparison-operator GreaterThanThreshold

# Lambda error rate
aws cloudwatch put-metric-alarm --alarm-name "Lambda-Errors" \
  --alarm-description "Lambda error rate > 5%" \
  --metric-name ErrorRate \
  --namespace AWS/Lambda \
  --statistic Average \
  --period 300 \
  --threshold 5 \
  --comparison-operator GreaterThanThreshold
```

## 🔐 Security Best Practices

### 1. Network Security
- All resources in private subnets
- VPC endpoints for AWS service access
- Security groups with minimal required access
- VPC Flow Logs enabled

### 2. Data Security
- Encryption at rest (RDS, S3)
- Encryption in transit (SSL/TLS)
- Secrets Manager for credentials
- IAM roles with least privilege

### 3. Monitoring Security
- GuardDuty for threat detection
- AWS Config for compliance
- CloudTrail for audit logging
- Security Hub for centralized security

## 🚨 Incident Response

### Database Issues
```bash
# Check RDS status
aws rds describe-db-instances --db-instance-identifier prod-database

# Check RDS Proxy status
aws rds describe-db-proxies --db-proxy-name prod-proxy

# View recent logs
aws logs tail /aws/rds/instance/prod-database/postgresql --follow
```

### Lambda Issues
```bash
# Check function status
aws lambda get-function --function-name KivaPlus-Backend-prod-AuthFunction

# View recent logs
aws logs tail /aws/lambda/KivaPlus-Backend-prod-AuthFunction --follow

# Check metrics
aws cloudwatch get-metric-statistics --namespace AWS/Lambda \
  --metric-name Duration --dimensions Name=FunctionName,Value=KivaPlus-Backend-prod-AuthFunction
```

## 🔄 Rollback Procedures

### Application Rollback
```bash
# Rollback Lambda function
aws lambda update-function-code --function-name KivaPlus-Backend-prod-AuthFunction \
  --s3-bucket previous-version-bucket --s3-key previous-version.zip
```

### Infrastructure Rollback
```bash
# Rollback to previous stack version
aws cloudformation cancel-update-stack --stack-name KivaPlus-Backend-prod

# Or deploy previous version
git checkout previous-version
cd infra && ./scripts/deploy-production.sh
```

### Database Rollback
```bash
# Restore from automated backup
aws rds restore-db-instance-from-db-snapshot \
  --db-instance-identifier prod-database-restored \
  --db-snapshot-identifier prod-database-snapshot-date
```

## 💰 Cost Optimization

### Production Costs
- **RDS Multi-AZ**: ~$200-500/month (depending on instance size)
- **RDS Proxy**: ~$15/month
- **VPC Endpoints**: ~$20-50/month
- **GuardDuty**: ~$3-10/month
- **CloudTrail**: ~$2-5/month

### Cost Monitoring
```bash
# Set up billing alerts
aws budgets create-budget --account-id $(aws sts get-caller-identity --query Account --output text) \
  --budget file://production-budget.json
```

## 📚 Additional Resources

- [AWS RDS Best Practices](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/CHAP_BestPractices.html)
- [AWS Lambda Security Best Practices](https://docs.aws.amazon.com/lambda/latest/dg/lambda-security.html)
- [AWS VPC Security Best Practices](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-best-practices.html)
- [AWS Well-Architected Framework](https://aws.amazon.com/architecture/well-architected/)

## 🆘 Support Contacts

For production issues:
1. **Check CloudWatch logs first**
2. **Review AWS Health Dashboard**
3. **Contact AWS Support** (if you have a support plan)
4. **Escalate to development team**

---

**Remember**: Production deployments should always be tested in staging first! 🚀
