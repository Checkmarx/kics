# Compliant: for_each over users creates exactly one access key per user
variable "users" {
  type    = set(string)
  default = ["svc-a", "svc-b"]
}

resource "aws_iam_user" "svc" {
  for_each = var.users
  name     = each.value
}

resource "aws_iam_access_key" "svc" {
  for_each = aws_iam_user.svc
  user     = each.value.name
}
