# Application Module Variables

variable "app_name" {
  type        = string
  description = "Name of the application"
}

variable "namespace" {
  type        = string
  description = "Kubernetes namespace"
}

variable "app_image" {
  type        = string
  description = "Container image for the application"
}

variable "service_name" {
  type        = string
  description = "Service name for the application"
}

variable "service_account_name" {
  type        = string
  description = "Kubernetes service account name"
}

variable "replicas" {
  type        = number
  description = "Number of replicas"
  default     = 1
}

variable "enable_k8s" {
  type        = bool
  description = "Enable Kubernetes resources"
  default     = true
}

variable "db_env" {
  type = object({
    host            = string
    port            = string
    user            = string
    password        = string
    database        = string
    sslmode         = string
    connection_name = string
    pool_size       = number
  })
  description = "Database environment variables"
}

variable "gcs_env" {
  type = object({
    bucket_name     = string
    bucket_location = string
    project_id      = string
  })
  description = "GCS environment variables"
}

variable "kms_env" {
  type = object({
    project_id      = string
    location        = string
    keyring_name    = string
    crypto_key_name = string
  })
  description = "KMS environment variables"
  default = {
    project_id      = ""
    location        = "us-central1"
    keyring_name    = ""
    crypto_key_name = ""
  }
}

variable "service_account_key" {
  type        = string
  description = "Service account key JSON for Google Cloud authentication"
  sensitive   = true
}

variable "enable_internal_lb" {
  type        = bool
  description = "Expose the service via a GCP internal LoadBalancer (required for cross-cluster access)"
  default     = false
}

variable "labels" {
  type        = map(string)
  description = "Labels to apply to all resources"
  default     = {}
}
