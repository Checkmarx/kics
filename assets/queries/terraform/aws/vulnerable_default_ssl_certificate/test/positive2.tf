resource "aws_cloudfront_distribution" "missing_ssl_support_method" {
  viewer_certificate {
    acm_certificate_arn      = "arn:aws:acm:us-east-1:123456789012:certificate/00000000-0000-0000-0000-000000000001"
    minimum_protocol_version = "TLSv1.2_2021"
  }
}
