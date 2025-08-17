terraform {
  required_version = ">= 1.0"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 4.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

# Ativar APIs necessárias
resource "google_project_service" "required_apis" {
  for_each = toset([
    "cloudbuild.googleapis.com",
    "run.googleapis.com",
    "containerregistry.googleapis.com"
  ])
  
  service = each.value
  disable_dependent_services = false
}

# Cloud Run service
resource "google_cloud_run_service" "clima" {
  name     = "clima"
  location = var.region

  template {
    spec {
      containers {
        image = "gcr.io/${var.project_id}/clima:latest"
        
        ports {
          container_port = 8080
        }
        
        resources {
          limits = {
            cpu    = "1000m"
            memory = "512Mi"
          }
        }
        
        env {
          name  = "PORT"
          value = "8080"
        }
        
        env {
          name  = "WEATHER_API_KEY"
          value = var.weather_api_key
        }
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }

  depends_on = [google_project_service.required_apis]
}

# IAM policy para permitir acesso público
resource "google_cloud_run_service_iam_member" "public_access" {
  location = google_cloud_run_service.clima.location
  service  = google_cloud_run_service.clima.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# Outputs
output "service_url" {
  value = google_cloud_run_service.clima.status[0].url
}

output "service_name" {
  value = google_cloud_run_service.clima.name
}
