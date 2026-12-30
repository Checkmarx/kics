# Compliant: count creates one access key for each of the users
resource "aws_iam_user" "example" {
  count = 2
  name  = "ci-user-${count.index}"
}

resource "aws_iam_access_key" "keys" {
  count = 2
  user  = aws_iam_user.example[count.index].name
}
