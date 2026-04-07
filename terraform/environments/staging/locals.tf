# Local values and computed configurations

module "labels" {
  source = "../../shared_modules/labels"

  app_name    = var.app_name
  environment = var.environment
  team        = var.team
  cost_center = var.cost_center
}

locals {
  # Naming convention and labels from shared module
  name_prefix   = module.labels.name_prefix
  common_labels = module.labels.common_labels

  # Resource names
  cluster_name           = "${local.name_prefix}-cluster"
  database_instance_name = "${local.name_prefix}-db"
  bucket_name            = "${local.name_prefix}-bucket"
  service_account_name   = "${local.name_prefix}-sa"

  # Configuration
  database_name = "appdb"
  database_user = "appuser"
}
