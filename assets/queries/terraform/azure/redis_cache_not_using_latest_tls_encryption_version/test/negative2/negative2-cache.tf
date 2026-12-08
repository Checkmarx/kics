resource "azurerm_redis_cache" "modern_default" {
  name                 = "fixture-cache"
  location             = "West Europe"
  resource_group_name  = "fixtures-rg"
  capacity             = 2
  family               = "C"
  sku_name             = "Standard"
  non_ssl_port_enabled = false
}
