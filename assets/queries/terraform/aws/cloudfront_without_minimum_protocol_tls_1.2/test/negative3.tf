resource "aws_cloudfront_distribution" "disabled_with_default_certificate" {
  enabled = false

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}
