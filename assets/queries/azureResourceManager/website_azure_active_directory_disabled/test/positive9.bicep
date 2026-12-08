resource plan 'Microsoft.Web/serverfarms@2020-06-01' = {
  name: 'app-service-plan'
  location: 'westus'
  sku: {
    name: 'S1'
  }
}

resource app 'Microsoft.Web/sites@2020-06-01' = {
  name: 'app-missing-managed-identity'
  location: 'westus'
  properties: {
    serverFarmId: plan.id
  }
}

resource appWithIdentity 'Microsoft.Web/sites@2020-06-01' = {
  name: 'app-with-managed-identity'
  location: 'westus'
  identity: {
    type: 'SystemAssigned'
  }
  properties: {
    serverFarmId: plan.id
  }
}
