variable "example_key" {
  description = "A test input"
  type        = string
  sensitive   = true
}

variable "example_secret" {
  description = "A test input"
  type        = string
  sensitive   = true
}

provider "aws" {
  region     = "us-east-1"
  access_key = var.example_key
  secret_key = var.example_secret
}
