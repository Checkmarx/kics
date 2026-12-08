resource "aws_cloudfront_distribution" "disabled_with_null_waf_id" {
  enabled    = false
  web_acl_id = null
}
