# Helm Chart para Clima App

Este é o Helm Chart para o sistema de consulta de clima por CEP.

## Instalação

### Pré-requisitos

- Kubernetes 1.19+
- Helm 3.0+
- kubectl configurado

### Instalação básica

```bash
# Adicionar o repositório (se aplicável)
helm repo add clima https://seu-repositorio.com

# Instalar o chart
helm install clima ./helm/clima

# Ou com valores customizados
helm install clima ./helm/clima -f values-custom.yaml
```

### Instalação por ambiente

```bash
# Desenvolvimento
helm install clima-dev ./helm/clima -f values-dev.yaml

# Staging
helm install clima-staging ./helm/clima -f values-staging.yaml

# Produção
helm install clima-prod ./helm/clima -f values-prod.yaml
```

## Configuração

### Valores principais

| Parâmetro | Descrição | Padrão |
|-----------|-----------|---------|
| `replicaCount` | Número de réplicas | `3` |
| `image.repository` | Repositório da imagem | `clima-app` |
| `image.tag` | Tag da imagem | `latest` |
| `service.type` | Tipo do serviço | `ClusterIP` |
| `ingress.enabled` | Habilitar ingress | `false` |
| `resources.limits.cpu` | Limite de CPU | `500m` |
| `resources.limits.memory` | Limite de memória | `512Mi` |

### Variáveis de ambiente

```yaml
env:
  PORT: "8080"
  WEATHER_API_KEY: "sua_chave_aqui"
```

### Recursos

```yaml
resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 250m
    memory: 256Mi
```

### Health Checks

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

## Uso

### Verificar status

```bash
helm status clima
kubectl get pods -l app.kubernetes.io/name=clima
```

### Atualizar deployment

```bash
helm upgrade clima ./helm/clima
```

### Desinstalar

```bash
helm uninstall clima
```

### Rollback

```bash
helm rollback clima 1
```

## Monitoramento

### Logs

```bash
kubectl logs -l app.kubernetes.io/name=clima
```

### Métricas

```bash
kubectl top pods -l app.kubernetes.io/name=clima
```

## Troubleshooting

### Verificar configuração

```bash
helm get values clima
helm get manifest clima
```

### Verificar eventos

```bash
kubectl get events --sort-by='.lastTimestamp'
```

### Verificar ingress

```bash
kubectl describe ingress clima
```

## Desenvolvimento

### Testar template

```bash
helm template clima ./helm/clima
```

### Validar chart

```bash
helm lint ./helm/clima
```

### Testar instalação

```bash
helm test clima
```

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature
3. Commit suas mudanças
4. Push para a branch
5. Abra um Pull Request
