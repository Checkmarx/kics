resource "aws_kms_key" "positive4" {
  description             = "KMS key 1"
  deletion_window_in_days = 10

  policy = <<POLICY
  {
    "Version": "2012-10-17",
    "Statement": [
      {
        "Sid": "RootAndFederated",
        "Effect": "Allow",
        "Principal": {
          "AWS": "arn:aws:iam::123456789012:root",
          "Federated": "cognito-identity.amazonaws.com"
        },
        "Action": "kms:*",
        "Resource": "*"
      }
    ]
  }
  POLICY
}
