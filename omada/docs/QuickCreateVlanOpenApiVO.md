# QuickCreateVlanOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMac** | Pointer to **string** | DHCP Server Device mac. Only valid when deviceType is 1 or 2. When deviceType is 1, deviceMac can be empty when there is no gateway in the site. | [optional] 
**DeviceType** | **int32** | DHCP Server Device type. It should be a value as follows: 0:External Device 1:gateway 2:switch 3:none | 
**DhcpServer** | Pointer to [**QuickCreateVlanOswDhcpServerOpenApiVO**](QuickCreateVlanOswDhcpServerOpenApiVO.md) | DHCP server settings. Only valid when deviceType is 2 and mode is 1. | [optional] 
**DhcpSettings** | Pointer to [**QuickCreateVlanDhcpSettingsOpenApiVO**](QuickCreateVlanDhcpSettingsOpenApiVO.md) | DHCP settings. Only valid when deviceType is 1. | [optional] 
**GatewaySubnet** | Pointer to **string** | When deviceType is 1, gateway subnet is needed. Format: IP/Mask | [optional] 
**Ip** | Pointer to [**QuickCreateVlanOswIpSettingOpenApiVO**](QuickCreateVlanOswIpSettingOpenApiVO.md) | Network IP settings. Only valid when deviceType is 2. | [optional] 
**Mode** | Pointer to **int32** | DHCP mode. 0: None; 1: DHCP Server. Only valid when deviceType is 2. | [optional] 
**Name** | **string** | LAN network name should contain 1 to 128 characters. | 
**StackId** | Pointer to **string** | DHCP Server Device stackId. Only valid when deviceType is 2 and the selected device is stack | [optional] 
**Vlan** | **int32** | Vlan should be within the range of 1-4094. | 

## Methods

### NewQuickCreateVlanOpenApiVO

`func NewQuickCreateVlanOpenApiVO(deviceType int32, name string, vlan int32, ) *QuickCreateVlanOpenApiVO`

NewQuickCreateVlanOpenApiVO instantiates a new QuickCreateVlanOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuickCreateVlanOpenApiVOWithDefaults

`func NewQuickCreateVlanOpenApiVOWithDefaults() *QuickCreateVlanOpenApiVO`

NewQuickCreateVlanOpenApiVOWithDefaults instantiates a new QuickCreateVlanOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMac

`func (o *QuickCreateVlanOpenApiVO) GetDeviceMac() string`

GetDeviceMac returns the DeviceMac field if non-nil, zero value otherwise.

### GetDeviceMacOk

`func (o *QuickCreateVlanOpenApiVO) GetDeviceMacOk() (*string, bool)`

GetDeviceMacOk returns a tuple with the DeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMac

`func (o *QuickCreateVlanOpenApiVO) SetDeviceMac(v string)`

SetDeviceMac sets DeviceMac field to given value.

### HasDeviceMac

`func (o *QuickCreateVlanOpenApiVO) HasDeviceMac() bool`

HasDeviceMac returns a boolean if a field has been set.

### GetDeviceType

`func (o *QuickCreateVlanOpenApiVO) GetDeviceType() int32`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *QuickCreateVlanOpenApiVO) GetDeviceTypeOk() (*int32, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *QuickCreateVlanOpenApiVO) SetDeviceType(v int32)`

SetDeviceType sets DeviceType field to given value.


### GetDhcpServer

`func (o *QuickCreateVlanOpenApiVO) GetDhcpServer() QuickCreateVlanOswDhcpServerOpenApiVO`

GetDhcpServer returns the DhcpServer field if non-nil, zero value otherwise.

### GetDhcpServerOk

`func (o *QuickCreateVlanOpenApiVO) GetDhcpServerOk() (*QuickCreateVlanOswDhcpServerOpenApiVO, bool)`

GetDhcpServerOk returns a tuple with the DhcpServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpServer

`func (o *QuickCreateVlanOpenApiVO) SetDhcpServer(v QuickCreateVlanOswDhcpServerOpenApiVO)`

SetDhcpServer sets DhcpServer field to given value.

### HasDhcpServer

`func (o *QuickCreateVlanOpenApiVO) HasDhcpServer() bool`

HasDhcpServer returns a boolean if a field has been set.

### GetDhcpSettings

`func (o *QuickCreateVlanOpenApiVO) GetDhcpSettings() QuickCreateVlanDhcpSettingsOpenApiVO`

GetDhcpSettings returns the DhcpSettings field if non-nil, zero value otherwise.

### GetDhcpSettingsOk

`func (o *QuickCreateVlanOpenApiVO) GetDhcpSettingsOk() (*QuickCreateVlanDhcpSettingsOpenApiVO, bool)`

GetDhcpSettingsOk returns a tuple with the DhcpSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpSettings

`func (o *QuickCreateVlanOpenApiVO) SetDhcpSettings(v QuickCreateVlanDhcpSettingsOpenApiVO)`

SetDhcpSettings sets DhcpSettings field to given value.

### HasDhcpSettings

`func (o *QuickCreateVlanOpenApiVO) HasDhcpSettings() bool`

HasDhcpSettings returns a boolean if a field has been set.

### GetGatewaySubnet

`func (o *QuickCreateVlanOpenApiVO) GetGatewaySubnet() string`

GetGatewaySubnet returns the GatewaySubnet field if non-nil, zero value otherwise.

### GetGatewaySubnetOk

`func (o *QuickCreateVlanOpenApiVO) GetGatewaySubnetOk() (*string, bool)`

GetGatewaySubnetOk returns a tuple with the GatewaySubnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewaySubnet

`func (o *QuickCreateVlanOpenApiVO) SetGatewaySubnet(v string)`

SetGatewaySubnet sets GatewaySubnet field to given value.

### HasGatewaySubnet

`func (o *QuickCreateVlanOpenApiVO) HasGatewaySubnet() bool`

HasGatewaySubnet returns a boolean if a field has been set.

### GetIp

`func (o *QuickCreateVlanOpenApiVO) GetIp() QuickCreateVlanOswIpSettingOpenApiVO`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *QuickCreateVlanOpenApiVO) GetIpOk() (*QuickCreateVlanOswIpSettingOpenApiVO, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *QuickCreateVlanOpenApiVO) SetIp(v QuickCreateVlanOswIpSettingOpenApiVO)`

SetIp sets Ip field to given value.

### HasIp

`func (o *QuickCreateVlanOpenApiVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetMode

`func (o *QuickCreateVlanOpenApiVO) GetMode() int32`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *QuickCreateVlanOpenApiVO) GetModeOk() (*int32, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *QuickCreateVlanOpenApiVO) SetMode(v int32)`

SetMode sets Mode field to given value.

### HasMode

`func (o *QuickCreateVlanOpenApiVO) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetName

`func (o *QuickCreateVlanOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *QuickCreateVlanOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *QuickCreateVlanOpenApiVO) SetName(v string)`

SetName sets Name field to given value.


### GetStackId

`func (o *QuickCreateVlanOpenApiVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *QuickCreateVlanOpenApiVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *QuickCreateVlanOpenApiVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *QuickCreateVlanOpenApiVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetVlan

`func (o *QuickCreateVlanOpenApiVO) GetVlan() int32`

GetVlan returns the Vlan field if non-nil, zero value otherwise.

### GetVlanOk

`func (o *QuickCreateVlanOpenApiVO) GetVlanOk() (*int32, bool)`

GetVlanOk returns a tuple with the Vlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlan

`func (o *QuickCreateVlanOpenApiVO) SetVlan(v int32)`

SetVlan sets Vlan field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


