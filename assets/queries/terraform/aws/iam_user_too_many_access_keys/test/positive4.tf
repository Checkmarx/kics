# Violation: both access keys iterate over the same users, creating two Active keys for each one
resource "aws_iam_user" "svc" {
  for_each = toset(["svc-a", "svc-b"])
  name     = each.value
}

resource "aws_iam_access_key" "first" {
  for_each = aws_iam_user.svc
  user     = each.value.name
}

resource "aws_iam_access_key" "second" {
  for_each = aws_iam_user.svc
  user     = each.value.name
}
