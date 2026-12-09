variable "literal_default" {
  default = {
    required = "fixture"
    bypass   = ["AzureServices"]
  }
}

variable "optional_default" {
  type = object({
    required = string
    bypass   = optional(list(string), ["AzureServices"])
  })
  default = { required = "fixture" }
}

variable "provided_object" {
  type = object({
    required = string
    bypass   = optional(list(string), ["AzureServices"])
  })
}

variable "caller_override" {
  type = object({
    required = string
    bypass   = optional(list(string), ["AzureServices"])
  })
  default = { required = "fixture" }
}

variable "unavailable_object" {
  type = object({
    required = string
    bypass   = optional(list(string), ["AzureServices"])
  })
}

resource "azurerm_storage_account" "literal_default" {
  name = "literaldefault"
  network_rules {
    bypass = var.literal_default.bypass
  }
}

resource "azurerm_storage_account" "optional_default" {
  name = "optionaldefault"
  network_rules {
    bypass = var.optional_default.bypass
  }
}

resource "azurerm_storage_account" "provided_object" {
  name = "providedobject"
  network_rules {
    bypass = var.provided_object.bypass
  }
}

resource "azurerm_storage_account" "caller_override" {
  name = "calleroverride"
  network_rules {
    bypass = var.caller_override.bypass
  }
}

resource "azurerm_storage_account" "unavailable_object" {
  name = "unavailableobject"
  network_rules {
    bypass = var.unavailable_object.bypass
  }
}
