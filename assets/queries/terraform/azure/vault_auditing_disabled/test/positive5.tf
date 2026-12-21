data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "primary" {
  name                = "testvault"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_key_vault" "primary_backup" {
  name                = "testvault-other"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "primary_backup" {
  name                       = "diag-other"
  target_resource_id         = azurerm_key_vault.primary_backup.id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
