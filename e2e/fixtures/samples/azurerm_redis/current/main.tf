resource "azurerm_redis_cache" "example" {
  name = "current-redis"
}

resource "azurerm_redis_cache" "weak" {
  name                = "current-weak"
  minimum_tls_version = "1.0"
}
