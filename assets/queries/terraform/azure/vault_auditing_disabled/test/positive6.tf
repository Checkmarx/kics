variable "key_vaults" {
  type = map(object({}))
  default = {
    app = {}
  }
}

data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "main" {
  for_each            = var.key_vaults
  name                = "kv-${each.key}"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_key_vault" "main_other" {
  for_each            = var.key_vaults
  name                = "kv-other-${each.key}"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "other_diagnostics" {
  for_each                   = azurerm_key_vault.main_other
  name                       = "kv-other-diagnostics-${each.key}"
  target_resource_id         = each.value.name
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
