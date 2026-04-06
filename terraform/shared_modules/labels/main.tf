# To publish a version for the shared modules. Follow these steps:
# - create the PR for review
# - merge the PR to main 
# - After merging, pull the latest main and tag the tip commit:                                                                             
#   git checkout main                                                             
#   git pull origin main                                                          
#   git tag v1.0.0                                                                
#   git push origin v1.0.0

locals {
  common_labels = {
    project     = var.app_name
    environment = var.environment
    managed_by  = "terraform"
    team        = var.team
    cost_center = var.cost_center
  }

  name_prefix = "${var.app_name}-${var.environment}"
}
