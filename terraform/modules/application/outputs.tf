# Application Module Outputs

output "namespace" {
  description = "Application namespace"
  value       = var.enable_k8s ? var.namespace : null
}

output "service_name" {
  description = "Application service name"
  value       = var.enable_k8s ? kubernetes_service.app[0].metadata[0].name : null
}

output "deployment_name" {
  description = "Application deployment name"
  value       = var.enable_k8s ? kubernetes_deployment.app[0].metadata[0].name : null
}

output "configmap_name" {
  description = "ConfigMap name"
  value       = var.enable_k8s ? kubernetes_config_map.app_env[0].metadata[0].name : null
}

output "service_endpoint" {
  description = "REST endpoint URL for the service (internal LB IP when enable_internal_lb=true, cluster-internal DNS otherwise)"
  value = var.enable_k8s ? (
    var.enable_internal_lb
    ? "http://${try(kubernetes_service.app[0].status[0].load_balancer[0].ingress[0].ip, "")}"
    : "http://${var.app_name}.${var.namespace}.svc.cluster.local"
  ) : null
}
