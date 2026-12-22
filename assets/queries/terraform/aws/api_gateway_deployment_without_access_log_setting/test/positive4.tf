resource "aws_api_gateway_deployment" "example_v6_without_logs" {
  rest_api_id = aws_api_gateway_rest_api.example.id

  triggers = {
    redeployment = sha1(jsonencode(aws_api_gateway_rest_api.example.body))
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_api_gateway_stage" "example_v6_without_logs" {
  deployment_id = aws_api_gateway_deployment.example_v6_without_logs.id
  rest_api_id   = aws_api_gateway_rest_api.example.id
  stage_name    = "v1"
}
