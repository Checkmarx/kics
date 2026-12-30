# Violation: count = 2 creates two Active access keys for the same IAM user
resource "aws_iam_user" "example" {
  name = "ci-user"
}

resource "aws_iam_access_key" "keys" {
  count  = 2
  user   = aws_iam_user.example.name
  status = "Active"
}
