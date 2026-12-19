# NetworkWizardVlanOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMac** | Pointer to **string** | DHCP Server Device mac. Only valid when deviceType is 1 or 2. When deviceType is 1, deviceMac can be empty when there is no gateway in the site. | [optional] 
**DeviceType** | **int32** | DHCP Server Device type. It should be a value as follows: 0:External Device 1:gateway 2:switch 3:none | 
**DhcpServer** | Pointer to [**NetworkWizardOswDhcpServerOpenApiVO**](NetworkWizardOswDhcpServerOpenApiVO.md) | Network DHCP server settings. Only valid when dhcpServerEnable is true. | [optional] 
**DhcpServerEnable** | Pointer to **bool** | Allow toggle DHCP. | [optional] 
**DhcpSettings** | Pointer to [**NetworkWizardDhcpSettingConfig**](NetworkWizardDhcpSettingConfig.md) | Configure DHCP settings | [optional] 
**GatewaySubnet** | Pointer to **string** | When deviceType is 1, gateway subnet is needed. Format: IP/Mask | [optional] 
**Ip** | Pointer to [**NetworkWizardOswIpSettingBriefOpenApiVO**](NetworkWizardOswIpSettingBriefOpenApiVO.md) | Network IP setting. Only valid when deviceType is 2. | [optional] 
**Isolation** | Pointer to **bool** | Whether network isolated. | [optional] 
**Name** | **string** | LAN network name should contain 1 to 128 characters. | 
**StackId** | Pointer to **string** | DHCP Server Device stackId. Only valid when deviceType is 2 and the selected device is stack | [optional] 
**Vlan** | Pointer to **int32** | Only Valid when vlanType is 0. Vlan should be within the range of 1-4094. | [optional] 

## Methods

### NewNetworkWizardVlanOpenApiVO

`func NewNetworkWizardVlanOpenApiVO(deviceType int32, name string, ) *NetworkWizardVlanOpenApiVO`

NewNetworkWizardVlanOpenApiVO instantiates a new NetworkWizardVlanOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkWizardVlanOpenApiVOWithDefaults

`func NewNetworkWizardVlanOpenApiVOWithDefaults() *NetworkWizardVlanOpenApiVO`

NewNetworkWizardVlanOpenApiVOWithDefaults instantiates a new NetworkWizardVlanOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMac

`func (o *NetworkWizardVlanOpenApiVO) GetDeviceMac() string`

GetDeviceMac returns the DeviceMac field if non-nil, zero value otherwise.

### GetDeviceMacOk

`func (o *NetworkWizardVlanOpenApiVO) GetDeviceMacOk() (*string, bool)`

GetDeviceMacOk returns a tuple with the DeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMac

`func (o *NetworkWizardVlanOpenApiVO) SetDeviceMac(v string)`

SetDeviceMac sets DeviceMac field to given value.

### HasDeviceMac

`func (o *NetworkWizardVlanOpenApiVO) HasDeviceMac() bool`

HasDeviceMac returns a boolean if a field has been set.

### GetDeviceType

`func (o *NetworkWizardVlanOpenApiVO) GetDeviceType() int32`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *NetworkWizardVlanOpenApiVO) GetDeviceTypeOk() (*int32, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *NetworkWizardVlanOpenApiVO) SetDeviceType(v int32)`

SetDeviceType sets DeviceType field to given value.


### GetDhcpServer

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpServer() NetworkWizardOswDhcpServerOpenApiVO`

GetDhcpServer returns the DhcpServer field if non-nil, zero value otherwise.

### GetDhcpServerOk

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpServerOk() (*NetworkWizardOswDhcpServerOpenApiVO, bool)`

GetDhcpServerOk returns a tuple with the DhcpServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpServer

`func (o *NetworkWizardVlanOpenApiVO) SetDhcpServer(v NetworkWizardOswDhcpServerOpenApiVO)`

SetDhcpServer sets DhcpServer field to given value.

### HasDhcpServer

`func (o *NetworkWizardVlanOpenApiVO) HasDhcpServer() bool`

HasDhcpServer returns a boolean if a field has been set.

### GetDhcpServerEnable

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpServerEnable() bool`

GetDhcpServerEnable returns the DhcpServerEnable field if non-nil, zero value otherwise.

### GetDhcpServerEnableOk

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpServerEnableOk() (*bool, bool)`

GetDhcpServerEnableOk returns a tuple with the DhcpServerEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpServerEnable

`func (o *NetworkWizardVlanOpenApiVO) SetDhcpServerEnable(v bool)`

SetDhcpServerEnable sets DhcpServerEnable field to given value.

### HasDhcpServerEnable

`func (o *NetworkWizardVlanOpenApiVO) HasDhcpServerEnable() bool`

HasDhcpServerEnable returns a boolean if a field has been set.

### GetDhcpSettings

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpSettings() NetworkWizardDhcpSettingConfig`

GetDhcpSettings returns the DhcpSettings field if non-nil, zero value otherwise.

### GetDhcpSettingsOk

`func (o *NetworkWizardVlanOpenApiVO) GetDhcpSettingsOk() (*NetworkWizardDhcpSettingConfig, bool)`

GetDhcpSettingsOk returns a tuple with the DhcpSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpSettings

`func (o *NetworkWizardVlanOpenApiVO) SetDhcpSettings(v NetworkWizardDhcpSettingConfig)`

SetDhcpSettings sets DhcpSettings field to given value.

### HasDhcpSettings

`func (o *NetworkWizardVlanOpenApiVO) HasDhcpSettings() bool`

HasDhcpSettings returns a boolean if a field has been set.

### GetGatewaySubnet

`func (o *NetworkWizardVlanOpenApiVO) GetGatewaySubnet() string`

GetGatewaySubnet returns the GatewaySubnet field if non-nil, zero value otherwise.

### GetGatewaySubnetOk

`func (o *NetworkWizardVlanOpenApiVO) GetGatewaySubnetOk() (*string, bool)`

GetGatewaySubnetOk returns a tuple with the GatewaySubnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewaySubnet

`func (o *NetworkWizardVlanOpenApiVO) SetGatewaySubnet(v string)`

SetGatewaySubnet sets GatewaySubnet field to given value.

### HasGatewaySubnet

`func (o *NetworkWizardVlanOpenApiVO) HasGatewaySubnet() bool`

HasGatewaySubnet returns a boolean if a field has been set.

### GetIp

`func (o *NetworkWizardVlanOpenApiVO) GetIp() NetworkWizardOswIpSettingBriefOpenApiVO`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *NetworkWizardVlanOpenApiVO) GetIpOk() (*NetworkWizardOswIpSettingBriefOpenApiVO, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *NetworkWizardVlanOpenApiVO) SetIp(v NetworkWizardOswIpSettingBriefOpenApiVO)`

SetIp sets Ip field to given value.

### HasIp

`func (o *NetworkWizardVlanOpenApiVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetIsolation

`func (o *NetworkWizardVlanOpenApiVO) GetIsolation() bool`

GetIsolation returns the Isolation field if non-nil, zero value otherwise.

### GetIsolationOk

`func (o *NetworkWizardVlanOpenApiVO) GetIsolationOk() (*bool, bool)`

GetIsolationOk returns a tuple with the Isolation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsolation

`func (o *NetworkWizardVlanOpenApiVO) SetIsolation(v bool)`

SetIsolation sets Isolation field to given value.

### HasIsolation

`func (o *NetworkWizardVlanOpenApiVO) HasIsolation() bool`

HasIsolation returns a boolean if a field has been set.

### GetName

`func (o *NetworkWizardVlanOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NetworkWizardVlanOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NetworkWizardVlanOpenApiVO) SetName(v string)`

SetName sets Name field to given value.


### GetStackId

`func (o *NetworkWizardVlanOpenApiVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *NetworkWizardVlanOpenApiVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *NetworkWizardVlanOpenApiVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *NetworkWizardVlanOpenApiVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetVlan

`func (o *NetworkWizardVlanOpenApiVO) GetVlan() int32`

GetVlan returns the Vlan field if non-nil, zero value otherwise.

### GetVlanOk

`func (o *NetworkWizardVlanOpenApiVO) GetVlanOk() (*int32, bool)`

GetVlanOk returns a tuple with the Vlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlan

`func (o *NetworkWizardVlanOpenApiVO) SetVlan(v int32)`

SetVlan sets Vlan field to given value.

### HasVlan

`func (o *NetworkWizardVlanOpenApiVO) HasVlan() bool`

HasVlan returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


