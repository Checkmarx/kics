# Compliant: each for_each iterates over a different set of users
resource "aws_iam_user" "developers" {
  for_each = toset(["dev-a", "dev-b"])
  name     = each.value
}

resource "aws_iam_user" "services" {
  for_each = toset(["svc-a", "svc-b"])
  name     = each.value
}

resource "aws_iam_access_key" "developers" {
  for_each = aws_iam_user.developers
  user     = each.value.name
}

resource "aws_iam_access_key" "services" {
  for_each = aws_iam_user.services
  user     = each.value.name
}
