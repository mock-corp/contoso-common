variable "app_name" {
  type        = string
  description = "Application name"
}

variable "environment" {
  type        = string
  description = "Environment name (e.g. staging, prod)"
}

variable "team" {
  type        = string
  description = "Team responsible for the resources (required)"
}

variable "cost_center" {
  type        = string
  description = "Cost center for billing"
  default     = "engineering"
}
