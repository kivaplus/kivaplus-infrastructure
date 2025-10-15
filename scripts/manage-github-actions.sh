#!/bin/bash

# Script para gerenciar access keys do usuário GitHub Actions
# Uso: ./scripts/manage-github-access-keys.sh [list|rotate|delete]

set -e

IAM_USER_NAME="github-actions-migrations"
AWS_PROFILE="${AWS_PROFILE:-default}"

# Verificar AWS CLI
if ! command -v aws &> /dev/null; then
    echo "❌ AWS CLI não está instalado!"
    exit 1
fi

# Função para listar access keys
list_keys() {
    echo "🔑 Access Keys do usuário: $IAM_USER_NAME"
    echo "=========================================="

    aws iam list-access-keys \
        --user-name "$IAM_USER_NAME" \
        --profile "$AWS_PROFILE" \
        --output table

    echo ""
    echo "Para ver mais detalhes:"
    echo "  aws iam get-access-key-last-used --access-key-id <KEY_ID> --profile $AWS_PROFILE"
}

# Função para rotacionar access keys
rotate_keys() {
    echo "🔄 Rotação de Access Keys"
    echo "=========================================="
    echo ""

    # Listar keys existentes
    KEYS=$(aws iam list-access-keys \
        --user-name "$IAM_USER_NAME" \
        --profile "$AWS_PROFILE" \
        --query 'AccessKeyMetadata[*].[AccessKeyId,Status,CreateDate]' \
        --output text)

    if [ -z "$KEYS" ]; then
        echo "❌ Nenhuma access key encontrada!"
        exit 1
    fi

    echo "Access keys existentes:"
    echo "$KEYS"
    echo ""

    # Contar keys
    KEY_COUNT=$(echo "$KEYS" | wc -l)

    if [ "$KEY_COUNT" -ge 2 ]; then
        echo "⚠️  Usuário já possui 2 access keys (limite máximo)"
        echo "Para rotacionar, você precisa deletar uma key antiga primeiro."
        echo ""
        read -p "Digite o Access Key ID para deletar: " OLD_KEY_ID

        if [ -z "$OLD_KEY_ID" ]; then
            echo "❌ Key ID não fornecido!"
            exit 1
        fi

        echo "🗑️  Deletando key: $OLD_KEY_ID"
        aws iam delete-access-key \
            --user-name "$IAM_USER_NAME" \
            --access-key-id "$OLD_KEY_ID" \
            --profile "$AWS_PROFILE"

        echo "✅ Key deletada!"
        echo ""
    fi

    # Criar nova key
    echo "🔑 Criando nova access key..."
    ACCESS_KEY_JSON=$(aws iam create-access-key \
        --user-name "$IAM_USER_NAME" \
        --profile "$AWS_PROFILE" \
        --output json)

    ACCESS_KEY_ID=$(echo "$ACCESS_KEY_JSON" | jq -r '.AccessKey.AccessKeyId')
    SECRET_ACCESS_KEY=$(echo "$ACCESS_KEY_JSON" | jq -r '.AccessKey.SecretAccessKey')

    echo "✅ Nova access key criada!"
    echo ""
    echo "=========================================="
    echo "🔐 NOVAS CREDENCIAIS"
    echo "=========================================="
    echo ""
    echo "AWS_ACCESS_KEY_ID:"
    echo "$ACCESS_KEY_ID"
    echo ""
    echo "AWS_SECRET_ACCESS_KEY:"
    echo "$SECRET_ACCESS_KEY"
    echo ""
    echo "=========================================="
    echo ""
    echo "⚠️  ATUALIZE OS SECRETS NO GITHUB IMEDIATAMENTE!"
    echo ""
}

# Função para deletar access key
delete_key() {
    echo "🗑️  Deletar Access Key"
    echo "=========================================="
    echo ""

    # Listar keys
    list_keys
    echo ""

    read -p "Digite o Access Key ID para deletar: " KEY_ID

    if [ -z "$KEY_ID" ]; then
        echo "❌ Key ID não fornecido!"
        exit 1
    fi

    read -p "Tem certeza que deseja deletar $KEY_ID? (s/N): " -n 1 -r
    echo ""

    if [[ ! $REPLY =~ ^[Ss]$ ]]; then
        echo "Operação cancelada."
        exit 0
    fi

    aws iam delete-access-key \
        --user-name "$IAM_USER_NAME" \
        --access-key-id "$KEY_ID" \
        --profile "$AWS_PROFILE"

    echo "✅ Access key deletada!"
    echo ""
    echo "⚠️  Se esta key estava em uso no GitHub, atualize os secrets!"
}

# Função para verificar último uso
check_last_used() {
    echo "📊 Último uso das Access Keys"
    echo "=========================================="
    echo ""

    KEYS=$(aws iam list-access-keys \
        --user-name "$IAM_USER_NAME" \
        --profile "$AWS_PROFILE" \
        --query 'AccessKeyMetadata[*].AccessKeyId' \
        --output text)

    for KEY_ID in $KEYS; do
        echo "Key: $KEY_ID"
        aws iam get-access-key-last-used \
            --access-key-id "$KEY_ID" \
            --profile "$AWS_PROFILE" \
            --query 'AccessKeyLastUsed.[LastUsedDate,ServiceName,Region]' \
            --output table
        echo ""
    done
}

# Menu principal
show_menu() {
    echo "🔧 Gerenciamento de Access Keys - GitHub Actions"
    echo "=========================================="
    echo ""
    echo "Usuário: $IAM_USER_NAME"
    echo "Perfil AWS: $AWS_PROFILE"
    echo ""
    echo "1) Listar access keys"
    echo "2) Rotacionar access keys"
    echo "3) Deletar access key"
    echo "4) Verificar último uso"
    echo "5) Sair"
    echo ""
    read -p "Escolha uma opção: " choice

    case $choice in
        1) list_keys ;;
        2) rotate_keys ;;
        3) delete_key ;;
        4) check_last_used ;;
        5) exit 0 ;;
        *) echo "Opção inválida!" ;;
    esac
}

# Verificar argumentos da linha de comando
if [ $# -eq 0 ]; then
    show_menu
else
    case $1 in
        list) list_keys ;;
        rotate) rotate_keys ;;
        delete) delete_key ;;
        check) check_last_used ;;
        *)
            echo "Uso: $0 [list|rotate|delete|check]"
            exit 1
            ;;
    esac
fi
