resource "aws_cloudfront_distribution" "modern_tls" {
  enabled = true

  viewer_certificate {
    cloudfront_default_certificate = false
    minimum_protocol_version       = "TLSv1.2_2021"
  }
}
