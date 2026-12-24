data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "example" {
  name                = "testvault"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_key_vault" "example_other" {
  name                = "testvault-other"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "not_the_vault_id" {
  name                       = "diag-identity"
  target_resource_id         = azurerm_key_vault.example.identity[0].principal_id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
