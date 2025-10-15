#!/bin/bash

# Script para buscar credenciais do AWS Secrets Manager localmente
# Uso: source ./scripts/get-db-credentials.sh

set -e

# Configurações
AWS_REGION="${AWS_REGION:-us-east-1}"
SECRET_NAME="${AWS_SECRET_NAME:-kivaplus/db-credentials}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-kivaplus_db}"
DB_SSLMODE="${DB_SSLMODE:-disable}"

echo "🔐 Buscando credenciais do AWS Secrets Manager..."
echo "Secret: $SECRET_NAME"
echo "Region: $AWS_REGION"

# Verificar se AWS CLI está instalado
if ! command -v aws &> /dev/null; then
    echo "❌ AWS CLI não está instalado!"
    echo "Instale com: https://aws.amazon.com/cli/"
    return 1
fi

# Verificar se está autenticado
if ! aws sts get-caller-identity &> /dev/null; then
    echo "❌ Não autenticado na AWS!"
    echo "Execute: aws configure"
    return 1
fi

# Buscar o secret
SECRET_JSON=$(aws secretsmanager get-secret-value \
    --secret-id "$SECRET_NAME" \
    --region "$AWS_REGION" \
    --query SecretString \
    --output text 2>/dev/null)

if [ -z "$SECRET_JSON" ]; then
    echo "❌ Erro ao buscar o secret!"
    return 1
fi

# Extrair credenciais
export DB_USER=$(echo "$SECRET_JSON" | jq -r '.username')
export DB_PASSWORD=$(echo "$SECRET_JSON" | jq -r '.password')

if [ -z "$DB_USER" ] || [ -z "$DB_PASSWORD" ]; then
    echo "❌ Credenciais inválidas no secret!"
    return 1
fi

# Construir DATABASE_URL
export DATABASE_URL="postgresql://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

echo "✅ Credenciais carregadas com sucesso!"
echo ""
echo "Variáveis disponíveis:"
echo "  DB_USER: $DB_USER"
echo "  DB_PASSWORD: ****"
echo "  DATABASE_URL: postgresql://${DB_USER}:****@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"
echo ""
echo "Use os comandos do Makefile normalmente:"
echo "  make migrate-version"
echo "  make migrate-up"
