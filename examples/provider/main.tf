terraform {
  required_providers {
    microcms = {
      source = "wato787/microcms"
    }
  }
}

# Set MICROCMS_SERVICE_ID and MICROCMS_API_KEY in your environment.
provider "microcms" {}
