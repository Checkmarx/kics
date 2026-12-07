data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "counted" {
  count               = 2
  name                = "kv-counted-${count.index}"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "counted_diagnostics" {
  count                      = 2
  name                       = "kv-diagnostics-${count.index}"
  target_resource_id         = azurerm_key_vault.counted[count.index].id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
