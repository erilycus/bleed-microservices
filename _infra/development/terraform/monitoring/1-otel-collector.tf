# Install manually
# helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
# helm repo update
# helm install otel-collector \
#   --namespace development-monitoring \
#   --create-namespace \
#   --version 0.120.2 \
#   -f values/otel-collector.yaml \
#   open-telemetry/opentelemetry-collector
resource "helm_release" "otel_collector" {
  name       = "otel-collector"
  repository = "https://open-telemetry.github.io/opentelemetry-helm-charts"
  chart      = "opentelemetry-collector"
  namespace  = local.namespace
  version    = "0.120.2"
  create_namespace = true

  values = [
    file("values/otel-collector.yaml")
  ]
}