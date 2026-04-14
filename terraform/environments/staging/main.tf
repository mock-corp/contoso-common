# Main resource definitions for contoso-common Application (Staging Environment)

# Artifact Registry repository for storing Docker images
resource "google_artifact_registry_repository" "app" {
  project       = var.project_id
  location      = var.region
  repository_id = var.app_name
  format        = "DOCKER"
}

# GKE Cluster Module
module "gke_cluster" {
  count  = var.enable_k8s ? 1 : 0
  source = "../../modules/gke-cluster"

  project_id   = var.project_id
  cluster_name = local.cluster_name
  zone         = var.zone

  gke_config = var.gke_config

  # Security settings for staging environment
  enable_binary_authorization = false
  maintenance_start_time      = "03:00"

  labels = local.common_labels
}

# Cloud SQL Module
module "cloud_sql" {
  source = "../../modules/cloud-sql"

  project_id    = var.project_id
  instance_name = local.database_instance_name
  name_prefix   = local.name_prefix
  region        = var.region

  db_config = var.db_config

  database_name     = local.database_name
  database_user     = local.database_user
  database_password = var.database_password

  # Enable private IP for enhanced security
  private_network_id = var.private_network_id

  # Staging environment allows non-SSL connections
  require_ssl = false

  labels = local.common_labels
}

# IAM Module
module "iam" {
  count  = var.enable_k8s ? 1 : 0
  source = "../../modules/iam"

  project_id                      = var.project_id
  app_name                        = var.app_name
  service_account_name            = local.service_account_name
  kubernetes_service_account_name = local.service_account_name
  namespace                       = var.app_name
  enable_k8s                      = var.enable_k8s

  labels = local.common_labels

  depends_on = [
    module.gke_cluster,
    module.cloud_sql
  ]
}

# Storage Module
module "storage" {
  count  = var.enable_storage ? 1 : 0
  source = "../../modules/storage"

  bucket_name           = local.bucket_name
  location              = var.region
  project_id            = var.project_id
  app_name              = var.app_name
  environment           = var.environment
  service_account_email = module.iam[0].service_account_email

  storage_config = var.storage_config
  labels         = local.common_labels

  depends_on = [
    module.iam
  ]
}

# KMS Module
module "kms" {
  count  = var.enable_k8s ? 1 : 0
  source = "../../modules/kms"

  project_id   = var.project_id
  keyring_name = "${local.name_prefix}-keyring"
  key_name     = "app-encryption-key"
  location     = var.region

  # Use computed SA email (known at plan time) instead of module output to avoid for_each issue
  service_accounts = [
    "${local.service_account_name}@${var.project_id}.iam.gserviceaccount.com"
  ]

  labels = local.common_labels

  depends_on = [
    module.iam
  ]
}

# Application Module
module "application" {
  count  = var.enable_k8s ? 1 : 0
  source = "../../modules/application"

  app_name             = "${local.name_prefix}-app"
  namespace            = var.app_name
  app_image            = var.app_image
  service_name         = "${local.name_prefix}-app"
  service_account_name = module.iam[0].kubernetes_service_account_name
  replicas             = 3
  enable_k8s           = var.enable_k8s
  enable_internal_lb   = true

  # Database environment - using generated values from Cloud SQL module
  db_env = {
    host            = "127.0.0.1"
    port            = "5432"
    user            = module.cloud_sql.database_user
    password        = module.cloud_sql.database_password
    database        = module.cloud_sql.database_name
    sslmode         = "disable"
    connection_name = module.cloud_sql.connection_name
    pool_size       = 5
  }

  # GCS environment - using actual bucket name from storage module
  gcs_env = {
    bucket_name     = var.enable_storage ? module.storage[0].bucket_name : ""
    bucket_location = var.region
    project_id      = var.project_id
  }

  # KMS environment - using values from kms module
  kms_env = {
    project_id      = var.project_id
    location        = var.region
    keyring_name    = module.kms[0].keyring_name
    crypto_key_name = module.kms[0].crypto_key_name
  }

  service_account_key = module.iam[0].service_account_key

  labels = local.common_labels

  depends_on = [
    module.gke_cluster,
    module.cloud_sql,
    module.iam,
    module.storage,
    module.kms
  ]
}

# Worker Application Module
module "worker_application" {
  count  = var.enable_k8s ? 1 : 0
  source = "../../modules/application"

  app_name             = "${local.name_prefix}-worker"
  namespace            = var.app_name
  app_image            = var.app_image
  service_name         = "${local.name_prefix}-worker"
  service_account_name = module.iam[0].kubernetes_service_account_name
  replicas             = 2
  enable_k8s           = var.enable_k8s

  # Same database config as the main app
  db_env = {
    host            = "127.0.0.1"
    port            = "5432"
    user            = module.cloud_sql.database_user
    password        = module.cloud_sql.database_password
    database        = module.cloud_sql.database_name
    sslmode         = "disable"
    connection_name = module.cloud_sql.connection_name
    pool_size       = 5
  }

  gcs_env = {
    bucket_name     = var.enable_storage ? module.storage[0].bucket_name : ""
    bucket_location = var.region
    project_id      = var.project_id
  }

  kms_env = {
    project_id      = var.project_id
    location        = var.region
    keyring_name    = module.kms[0].keyring_name
    crypto_key_name = module.kms[0].crypto_key_name
  }

  service_account_key = module.iam[0].service_account_key

  labels = local.common_labels

  depends_on = [
    module.gke_cluster,
    module.cloud_sql,
    module.iam,
    module.storage,
    module.kms
  ]
}
