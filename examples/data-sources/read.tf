variable "endpoint" {
  type        = string
  description = "An existing endpoint in the configured microCMS service."
}

data "microcms_apis" "all" {}

data "microcms_api" "selected" {
  endpoint = var.endpoint
}

output "api_types" {
  value = { for api in data.microcms_apis.all.apis : api.endpoint => api.type }
}

output "field_ids" {
  value = [for field in data.microcms_api.selected.fields : field.id]
}

output "custom_layouts" {
  value = { for field in data.microcms_api.selected.custom_fields : field.id => field.columns }
}
