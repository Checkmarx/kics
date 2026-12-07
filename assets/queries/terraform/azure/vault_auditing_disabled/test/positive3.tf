data "azurerm_client_config" "current" {}

data "azurerm_key_vault" "example" {
  name                = "existing-vault"
  resource_group_name = "resourceGroup1"
}

resource "azurerm_key_vault" "example" {
  name                = "testvault"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "example" {
  name                       = "diag-existing-vault"
  target_resource_id         = data.azurerm_key_vault.example.id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
