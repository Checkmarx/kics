resource "azurerm_linux_web_app" "reference_first" {
  app_settings = {
    "PRIMARY_PASSWORD" = "@Microsoft.KeyVault(VaultName=demo-vault;SecretName=primary-secret)"
    "BACKUP_PASSWORD" = "unit-test-fixture-only-first"
    "UNRECOGNIZED_PASSWORD" = "@@Microsoft.KeyVault(VaultName=demo-vault;SecretName=not-a-reference)"
  }
}

resource "azurerm_linux_web_app" "password_first" {
  app_settings = {
    "BACKUP_PASSWORD" = "unit-test-fixture-only-second"
    PRIMARY_PASSWORD = "@Microsoft.KeyVault(VaultName=demo-vault;SecretName=secondary-secret)"
  }
}
