# Compliant (edge case): two keys for the same user, but only one is Active (rotation in progress)
resource "aws_iam_user" "example" {
  name = "deploy-user"
}

resource "aws_iam_access_key" "current" {
  user   = aws_iam_user.example.name
  status = "Active"
}

resource "aws_iam_access_key" "previous" {
  user   = aws_iam_user.example.name
  status = "Inactive"
}
