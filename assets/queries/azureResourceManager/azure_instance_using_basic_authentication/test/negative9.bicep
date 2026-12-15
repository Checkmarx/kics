param adminUsername string

@secure()
param adminPassword string

param location string = resourceGroup().location

param vmSize string = 'Standard_D2s_v3'

param osType string = 'Windows'

resource winOsTypeFromParameter 'Microsoft.Compute/virtualMachines@2021-03-01' = {
  name: 'winOsTypeFromParameter'
  location: location
  properties: {
    hardwareProfile: {
      vmSize: vmSize
    }
    osProfile: {
      computerName: 'winOsTypeFromParameter'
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
