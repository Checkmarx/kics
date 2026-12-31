# Compliant: each IAM user has exactly one access key
resource "aws_iam_user" "user_a" {
  name = "user-a"
}

resource "aws_iam_user" "user_b" {
  name = "user-b"
}

resource "aws_iam_access_key" "a" {
  user = aws_iam_user.user_a.name
}

resource "aws_iam_access_key" "b" {
  user = aws_iam_user.user_b.name
}
