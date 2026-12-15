param adminUsername string

@secure()
param adminPassword string

param location string = resourceGroup().location

param vmSize string = 'Standard_D2s_v3'

param imagePublisher string = 'MicrosoftWindowsServer'

param imageOffer string = 'WindowsServer'

resource winServerPublisher 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'winServerPublisher'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'winServerPublisher'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'MicrosoftWindowsServer'
        offer: 'WindowsServer'
        sku: '2022-datacenter-azure-edition'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}

resource winDesktopPublisher 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'winDesktopPublisher'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'winDesktopPublisher'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'MicrosoftWindowsDesktop'
        offer: 'windows-11'
        sku: 'win11-23h2-pro'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}

resource winThirdPartyPublisher 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'winThirdPartyPublisher'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'winThirdPartyPublisher'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'microsoft-ads'
        offer: 'windows-data-science-vm'
        sku: 'windows2016'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}

resource sqlOnWindows 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'sqlOnWindows'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'sqlOnWindows'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: 'MicrosoftSQLServer'
        offer: 'sql2022-ws2022'
        sku: 'standard-gen2'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}

resource winPublisherFromParameter 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'winPublisherFromParameter'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'winPublisherFromParameter'
      adminUsername: adminUsername
      adminPassword: adminPassword
    }
    storageProfile: {
      imageReference: {
        publisher: imagePublisher
        offer: imageOffer
        sku: '2019-Datacenter'
        version: 'latest'
      }
      osDisk: {
        createOption: 'fromImage'
      }
    }
  }
}
