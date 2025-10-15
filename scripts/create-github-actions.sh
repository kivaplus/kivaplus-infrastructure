#!/bin/bash

# Script para criar access keys para o usuário GitHub Actions de forma segura
# Uso: ./scripts/create-github-access-keys.sh

set -e

echo "🔐 Criando Access Keys para GitHub Actions"
echo "=========================================="
echo ""

# Configurações
IAM_USER_NAME="github-actions-migrations"
AWS_PROFILE="${AWS_PROFILE:-default}"

# Verificar se AWS CLI está instalado
if ! command -v aws &> /dev/null; then
    echo "❌ AWS CLI não está instalado!"
    echo "Instale com: https://aws.amazon.com/cli/"
    exit 1
fi

# Verificar autenticação
echo "🔍 Verificando autenticação AWS..."
if ! aws sts get-caller-identity --profile "$AWS_PROFILE" &> /dev/null; then
    echo "❌ Não autenticado na AWS!"
    echo "Execute: aws configure --profile $AWS_PROFILE"
    exit 1
fi

ACCOUNT_ID=$(aws sts get-caller-identity --profile "$AWS_PROFILE" --query Account --output text)
echo "✅ Autenticado na conta: $ACCOUNT_ID"
echo ""

# Verificar se o usuário existe
echo "🔍 Verificando se o usuário existe..."
if ! aws iam get-user --user-name "$IAM_USER_NAME" --profile "$AWS_PROFILE" &> /dev/null; then
    echo "❌ Usuário $IAM_USER_NAME não encontrado!"
    echo ""
    echo "Certifique-se de que:"
    echo "  1. Você fez o deploy da stack CDK"
    echo "  2. O usuário foi criado corretamente"
    echo ""
    echo "Para verificar usuários existentes:"
    echo "  aws iam list-users --profile $AWS_PROFILE"
    exit 1
fi

echo "✅ Usuário encontrado!"
echo ""

# Verificar se já existem access keys
echo "🔍 Verificando access keys existentes..."
EXISTING_KEYS=$(aws iam list-access-keys \
    --user-name "$IAM_USER_NAME" \
    --profile "$AWS_PROFILE" \
    --query 'AccessKeyMetadata[*].AccessKeyId' \
    --output text)

if [ -n "$EXISTING_KEYS" ]; then
    echo "⚠️  O usuário já possui access keys:"
    echo "$EXISTING_KEYS"
    echo ""
    read -p "Deseja criar uma nova access key? (s/N): " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Ss]$ ]]; then
        echo "Operação cancelada."
        exit 0
    fi

    # Verificar limite de keys (máximo 2 por usuário)
    KEY_COUNT=$(echo "$EXISTING_KEYS" | wc -w)
    if [ "$KEY_COUNT" -ge 2 ]; then
        echo "❌ O usuário já possui o número máximo de access keys (2)!"
        echo ""
        echo "Para criar uma nova, você precisa deletar uma existente:"
        echo "  aws iam delete-access-key --user-name $IAM_USER_NAME --access-key-id <KEY_ID> --profile $AWS_PROFILE"
        exit 1
    fi
fi

# Criar access key
echo ""
echo "🔑 Criando nova access key..."
ACCESS_KEY_JSON=$(aws iam create-access-key \
    --user-name "$IAM_USER_NAME" \
    --profile "$AWS_PROFILE" \
    --output json)

if [ $? -ne 0 ]; then
    echo "❌ Erro ao criar access key!"
    exit 1
fi

# Extrair credenciais
ACCESS_KEY_ID=$(echo "$ACCESS_KEY_JSON" | jq -r '.AccessKey.AccessKeyId')
SECRET_ACCESS_KEY=$(echo "$ACCESS_KEY_JSON" | jq -r '.AccessKey.SecretAccessKey')

echo "✅ Access key criada com sucesso!"
echo ""
echo "=========================================="
echo "🔐 CREDENCIAIS DO GITHUB ACTIONS"
echo "=========================================="
echo ""
echo "⚠️  ATENÇÃO: Estas credenciais só serão mostradas uma vez!"
echo "⚠️  Salve-as imediatamente nos secrets do GitHub!"
echo ""
echo "AWS_ACCESS_KEY_ID:"
echo "$ACCESS_KEY_ID"
echo ""
echo "AWS_SECRET_ACCESS_KEY:"
echo "$SECRET_ACCESS_KEY"
echo ""
echo "=========================================="
echo ""
echo "📋 Próximos passos:"
echo ""
echo "1. Vá para o repositório no GitHub"
echo "2. Settings → Secrets and variables → Actions"
echo "3. Adicione os seguintes secrets:"
echo ""
echo "   Nome: AWS_ACCESS_KEY_ID"
echo "   Valor: $ACCESS_KEY_ID"
echo ""
echo "   Nome: AWS_SECRET_ACCESS_KEY"
echo "   Valor: $SECRET_ACCESS_KEY"
echo ""
echo "4. Adicione também:"
echo "   Nome: AWS_REGION"
echo "   Valor: $(aws configure get region --profile $AWS_PROFILE)"
echo ""
echo "   Nome: AWS_SECRET_NAME"
echo "   Valor: kivaplus/db-credentials"
echo ""
echo "=========================================="
echo ""

# Perguntar se deseja salvar em arquivo temporário
read -p "Deseja salvar essas credenciais em um arquivo temporário? (s/N): " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Ss]$ ]]; then
    TEMP_FILE="/tmp/github-actions-credentials-$(date +%s).txt"
    cat > "$TEMP_FILE" << EOF
GitHub Actions Credentials - $(date)
========================================

AWS_ACCESS_KEY_ID=$ACCESS_KEY_ID
AWS_SECRET_ACCESS_KEY=$SECRET_ACCESS_KEY
AWS_REGION=$(aws configure get region --profile $AWS_PROFILE)
AWS_SECRET_NAME=kivaplus/db-credentials

========================================
⚠️  DELETE ESTE ARQUIVO APÓS COPIAR AS CREDENCIAIS!
EOF

    echo "💾 Credenciais salvas em: $TEMP_FILE"
    echo "⚠️  LEMBRE-SE DE DELETAR ESTE ARQUIVO APÓS USO!"
    echo ""
    echo "Para deletar: rm $TEMP_FILE"
fi

echo ""
echo "✅ Processo concluído!"
