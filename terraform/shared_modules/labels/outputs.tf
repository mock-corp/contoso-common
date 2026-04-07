output "common_labels" {
  description = "Common labels to apply to all resources"
  value       = local.common_labels
}

output "name_prefix" {
  description = "Standard name prefix for resource naming"
  value       = local.name_prefix
}
