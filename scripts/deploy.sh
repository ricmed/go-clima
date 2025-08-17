#!/bin/bash

# Script de deploy para Google Cloud Run
# Uso: ./scripts/deploy.sh [ambiente]

set -e

# Cores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Função para log colorido
log() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Verificar se gcloud está instalado
if ! command -v gcloud &> /dev/null; then
    error "Google Cloud SDK não está instalado. Instale em: https://cloud.google.com/sdk/docs/install"
    exit 1
fi

# Verificar se está autenticado
if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
    error "Você não está autenticado no Google Cloud. Execute: gcloud auth login"
    exit 1
fi

# Configurações padrão
ENVIRONMENT=${1:-dev}
PROJECT_ID=$(gcloud config get-value project)
REGION="us-central1"
SERVICE_NAME="clima"

if [ "$ENVIRONMENT" = "prod" ]; then
    SERVICE_NAME="clima-prod"
    log "Deployando em PRODUÇÃO"
else
    log "Deployando em DESENVOLVIMENTO"
fi

# Verificar se o projeto está configurado
if [ -z "$PROJECT_ID" ]; then
    error "Projeto não configurado. Execute: gcloud config set project SEU_PROJETO_ID"
    exit 1
fi

log "Projeto: $PROJECT_ID"
log "Região: $REGION"
log "Serviço: $SERVICE_NAME"

# Ativar APIs necessárias
log "Ativando APIs necessárias..."
gcloud services enable cloudbuild.googleapis.com --quiet
gcloud services enable run.googleapis.com --quiet

# Build e deploy
log "Iniciando build e deploy..."
gcloud run deploy $SERVICE_NAME \
    --source . \
    --platform managed \
    --region $REGION \
    --allow-unauthenticated \
    --port 8080 \
    --memory 512Mi \
    --cpu 1 \
    --max-instances 10 \
    --set-env-vars "WEATHER_API_KEY=$(gcloud secrets versions access latest --secret=weather-api-key 2>/dev/null || echo 'sua_chave_aqui')" \
    --quiet

# Obter URL do serviço
SERVICE_URL=$(gcloud run services describe $SERVICE_NAME --region=$REGION --format="value(status.url)")

log "✅ Deploy concluído com sucesso!"
log "🌐 URL do serviço: $SERVICE_URL"
log "🔍 Health check: $SERVICE_URL/health"
log "🌤️  Endpoint clima: $SERVICE_URL/clima/CEP_EXEMPLO"

# Teste de health check
log "Testando health check..."
if curl -f "$SERVICE_URL/health" > /dev/null 2>&1; then
    log "✅ Health check passou!"
else
    warn "⚠️  Health check falhou. Verifique os logs: gcloud logging read 'resource.type=cloud_run_revision AND resource.labels.service_name=$SERVICE_NAME' --limit=10"
fi

# Mostrar logs recentes
log "📋 Logs recentes:"
gcloud logging read "resource.type=cloud_run_revision AND resource.labels.service_name=$SERVICE_NAME" --limit=5 --format="table(timestamp,severity,textPayload)"
