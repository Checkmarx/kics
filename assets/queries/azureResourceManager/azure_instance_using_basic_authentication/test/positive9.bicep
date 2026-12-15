param adminUsername string

@secure()
param adminPassword string

param location string = resourceGroup().location

param vmSize string = 'Standard_D2s_v3'

param osType string = 'Linux'

resource linuxOsTypeFromParameter 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'linuxOsTypeFromParameter'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'linuxOsTypeFromParameter'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        id: '/subscriptions/x/resourceGroups/rg/providers/Microsoft.Compute/galleries/g/images/img/versions/1.0.0'
      }
      osDisk: {
        createOption: 'fromImage'
        osType: osType
      }
    }
  }
}

resource sqlOnUbuntu 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'sqlOnUbuntu'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'sqlOnUbuntu'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'MicrosoftSQLServer'
        offer: 'sql2019-ubuntu2004'
        sku: 'sqldev'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}

resource linuxConfigWithWindowsOffer 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'linuxConfigWithWindowsOffer'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'linuxConfigWithWindowsOffer'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'contoso'
        offer: 'windows-migration-tools'
        sku: '1'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
        osType: 'Linux'
      }
    }
  }
}
