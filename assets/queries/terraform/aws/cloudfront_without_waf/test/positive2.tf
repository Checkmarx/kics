resource "aws_cloudfront_distribution" "enabled_with_null_waf_id" {
  enabled    = true
  web_acl_id = null
}
