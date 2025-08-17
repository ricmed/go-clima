variable "project_id" {
  description = "ID do projeto no Google Cloud"
  type        = string
}

variable "region" {
  description = "Região para deploy dos recursos"
  type        = string
  default     = "us-central1"
}

variable "weather_api_key" {
  description = "Chave da API WeatherAPI"
  type        = string
  sensitive   = true
}

variable "environment" {
  description = "Ambiente de deploy"
  type        = string
  default     = "dev"
  
  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "Ambiente deve ser dev, staging ou prod."
  }
}
