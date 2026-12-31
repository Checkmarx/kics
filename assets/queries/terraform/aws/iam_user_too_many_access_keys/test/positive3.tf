# Violation: user_a has two Active keys, user_b has one (mixed compliant/non-compliant users)
resource "aws_iam_user" "user_a" {
  name = "user-a"
}

resource "aws_iam_user" "user_b" {
  name = "user-b"
}

resource "aws_iam_access_key" "a_first" {
  user   = aws_iam_user.user_a.name
  status = "Active"
}

resource "aws_iam_access_key" "a_second" {
  user   = aws_iam_user.user_a.name
  status = "Active"
}

resource "aws_iam_access_key" "b_only" {
  user = aws_iam_user.user_b.name
}
