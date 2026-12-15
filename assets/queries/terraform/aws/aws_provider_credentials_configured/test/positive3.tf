provider "aws" {
  region = "us-east-1"
}

provider "aws" {
  alias      = "backup"
  region     = "us-west-2"
  secret_key = "qa-backup"
  access_key = "qa-backup-id"
}

provider "aws" {
  alias      = "archive"
  region     = "us-west-2"
  access_key = "qa-archive"
}
