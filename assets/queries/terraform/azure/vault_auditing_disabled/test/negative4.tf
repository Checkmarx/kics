variable "vault_names" {
  type    = map(string)
  default = { a = "a" }
}

data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "literal_key" {
  for_each            = toset(["a"])
  name                = "kv-literal-key"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "literal_key_diagnostics" {
  name                       = "diag-literal-key"
  target_resource_id         = azurerm_key_vault.literal_key["a"].id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}

resource "azurerm_key_vault" "nested_key" {
  for_each            = var.vault_names
  name                = "kv-nested-key"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "nested_key_diagnostics" {
  name                       = "diag-nested-key"
  target_resource_id         = azurerm_key_vault.nested_key[var.vault_names["a"]].id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}

resource "azurerm_key_vault" "full_splat" {
  count               = 1
  name                = "kv-full-splat"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "full_splat_diagnostics" {
  name                       = "diag-full-splat"
  target_resource_id         = one(azurerm_key_vault.full_splat[*].id)
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}

resource "azurerm_key_vault" "legacy_splat" {
  count               = 1
  name                = "kv-legacy-splat"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "legacy_splat_diagnostics" {
  name                       = "diag-legacy-splat"
  target_resource_id         = element(azurerm_key_vault.legacy_splat.*.id, 0)
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}

resource "azurerm_key_vault" "interpolated" {
  name                = "kv-interpolated"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "interpolated_diagnostics" {
  name                       = "diag-interpolated"
  target_resource_id         = "${azurerm_key_vault.interpolated.id}"
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}

resource "azurerm_key_vault" "with-dash" {
  name                = "kv-with-dash"
  location            = "West US"
  resource_group_name = "resourceGroup1"
  tenant_id           = data.azurerm_client_config.current.tenant_id
  sku_name            = "standard"
}

resource "azurerm_monitor_diagnostic_setting" "with-dash_diagnostics" {
  name                       = "diag-with-dash"
  target_resource_id         = azurerm_key_vault.with-dash.id
  log_analytics_workspace_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/ws"

  enabled_log {
    category_group = "audit"
  }
}
