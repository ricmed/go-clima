# 🌤️ Sistema de Consulta de Clima por CEP

Sistema desenvolvido em Go que recebe um CEP, identifica a cidade e retorna o clima atual em múltiplas escalas de temperatura.

## 🚀 Funcionalidades

- ✅ Validação de CEP (8 dígitos)
- ✅ Consulta de localização via API ViaCEP
- ✅ Consulta de temperatura via WeatherAPI
- ✅ Conversão automática para Celsius, Fahrenheit e Kelvin
- ✅ Tratamento de erros adequado
- ✅ Deploy no Google Cloud Run
- ✅ Testes automatizados
- ✅ Containerização com Docker

## 📋 Requisitos

- Go 1.21+
- Docker e Docker Compose
- Conta no Google Cloud Platform
- Chave da API WeatherAPI

## 🛠️ Instalação e Configuração

### 1. Clone o repositório
```bash
git clone <url-do-repositorio>
cd clima
```

### 2. Instale as dependências
```bash
make install-deps
# ou
go mod download
go mod tidy
```

### 3. Configure as variáveis de ambiente
```bash
cp env.example .env
# Edite o arquivo .env com suas configurações
```

### 4. Obtenha uma chave da WeatherAPI
1. Acesse [WeatherAPI](https://www.weatherapi.com/)
2. Crie uma conta gratuita
3. Copie sua chave de API
4. Configure no arquivo `.env`

## 🧪 Executando os Testes

```bash
make test
# ou
go test -v ./...
```

## 🏃 Executando Localmente

### Opção 1: Go diretamente
```bash
make run
# ou
go run .
```

### Opção 2: Docker Compose (recomendado)
```bash
make docker-compose-up
# ou
docker-compose up -d
```

### Opção 3: Docker manual
```bash
make docker-build
make docker-run
```

## 📡 Endpoints da API

### Health Check
```
GET /health
```
**Response:** `{"status": "ok"}`

### Consulta de Clima
```
GET /clima/{cep}
```

**Parâmetros:**
- `cep`: CEP válido (8 dígitos, pode conter hífen ou espaços)

**Exemplos de CEP válidos:**
- `12345678`
- `12345-678`
- `12345 678`

## 📊 Respostas da API

### ✅ Sucesso (HTTP 200)
```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

### ❌ CEP Inválido (HTTP 422)
```json
{
  "message": "invalid zipcode"
}
```

### ❌ CEP Não Encontrado (HTTP 404)
```json
{
  "message": "can not find zipcode"
}
```

## 🐳 Docker

### Build da imagem
```bash
make docker-build
```

### Executar container
```bash
make docker-run
```

### Parar container
```bash
make docker-stop
```

### Docker Compose
```bash
# Iniciar
make docker-compose-up

# Parar
make docker-compose-down

# Ver logs
make docker-compose-logs
```

## ☁️ Deploy no Google Cloud Run

### Pré-requisitos
1. Instale o [Google Cloud SDK](https://cloud.google.com/sdk/docs/install)
2. Configure o projeto: `gcloud config set project SEU_PROJETO_ID`
3. Ative as APIs necessárias:
   ```bash
   gcloud services enable cloudbuild.googleapis.com
   gcloud services enable run.googleapis.com
   ```

### Deploy Automatizado (recomendado)
```bash
# Configure o trigger no Cloud Build
# Ou execute manualmente:
gcloud builds submit --config cloudbuild.yaml
```

### Deploy Manual
```bash
make deploy
# ou
gcloud run deploy clima \
  --source . \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --port 8080
```

### Deploy em Produção
```bash
make deploy-prod
```

## 🔧 Comandos Úteis

```bash
make help          # Mostra todos os comandos disponíveis
make build         # Compila a aplicação
make test          # Executa os testes
make run           # Executa localmente
make clean         # Remove arquivos de build
make fmt           # Formata o código
make vet           # Verifica o código
make all           # Executa todas as verificações
```

## 📁 Estrutura do Projeto

```
clima/
├── main.go              # Aplicação principal
├── main_test.go         # Testes automatizados
├── go.mod               # Dependências Go
├── Dockerfile           # Containerização
├── docker-compose.yml   # Orquestração local
├── cloudbuild.yaml      # Deploy no Google Cloud
├── Makefile             # Comandos úteis
├── env.example          # Exemplo de variáveis
├── .gitignore           # Arquivos ignorados
└── README.md            # Esta documentação
```

## 🔍 APIs Utilizadas

### ViaCEP
- **URL:** https://viacep.com.br/
- **Uso:** Consulta de localização por CEP
- **Gratuito:** Sim

### WeatherAPI
- **URL:** https://www.weatherapi.com/
- **Uso:** Consulta de temperatura por localidade
- **Gratuito:** Sim (até 1 milhão de chamadas/mês)

## 🌡️ Fórmulas de Conversão

- **Celsius para Fahrenheit:** `F = C × 1.8 + 32`
- **Celsius para Kelvin:** `K = C + 273.15`

## 🚨 Tratamento de Erros

| Cenário | HTTP Status | Mensagem |
|---------|-------------|----------|
| CEP inválido | 422 | `invalid zipcode` |
| CEP não encontrado | 404 | `can not find zipcode` |
| Erro na API de clima | 500 | `error fetching weather data` |

## 📈 Monitoramento

### Logs do Cloud Run
```bash
make logs
# ou
gcloud logging read "resource.type=cloud_run_revision AND resource.labels.service_name=clima" --limit=50
```

### Health Check
```bash
curl https://sua-app.run.app/health
```

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🆘 Suporte

Se você encontrar algum problema ou tiver dúvidas:

1. Verifique se todas as dependências estão instaladas
2. Confirme se as variáveis de ambiente estão configuradas
3. Verifique os logs da aplicação
4. Abra uma issue no repositório

## 🔗 Links Úteis

- [Documentação do Go](https://golang.org/doc/)
- [Documentação do Gin](https://gin-gonic.com/docs/)
- [Google Cloud Run](https://cloud.google.com/run/docs)
- [WeatherAPI Documentation](https://www.weatherapi.com/docs/)
- [ViaCEP API](https://viacep.com.br/)
