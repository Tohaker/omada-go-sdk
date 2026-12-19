# OsgDownLinkVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataFromDb** | Pointer to **bool** | Whether VIGI device data is sourced from the database. | [optional] 
**DeviceId** | Pointer to **int64** | VIGI device identifier. | [optional] 
**DeviceName** | Pointer to **string** | Downlink device display name. | [optional] 
**DeviceRole** | Pointer to **int32** | Downlink device role. 0: topology, 1: client. | [optional] 
**DownBytes** | Pointer to **int64** | Real-time total downstream traffic. | [optional] 
**Duplex** | Pointer to **int32** | Downlink port duplex mode. | [optional] 
**Ip** | Pointer to **string** | Downlink device IP address. | [optional] 
**Ipv6List** | Pointer to **[]string** | Downlink device IPv6 addresses. | [optional] 
**Mac** | Pointer to **string** | Downlink device MAC address. | [optional] 
**Model** | Pointer to **string** | Downlink device model. | [optional] 
**ModelVersion** | Pointer to **string** | Downlink device model version. | [optional] 
**Name** | Pointer to **string** | Downlink device name. | [optional] 
**Port** | Pointer to **int32** | Port Id. | [optional] 
**Rssi** | Pointer to **int32** | Rssi. | [optional] 
**Speed** | Pointer to **int32** | Downlink port speed. | [optional] 
**StackId** | Pointer to **string** | Stack identifier. | [optional] 
**StackName** | Pointer to **string** | Stack name. | [optional] 
**Type** | Pointer to **string** | Downlink device type. | [optional] 
**UpBytes** | Pointer to **int64** | Real-time total upstream traffic. | [optional] 
**Wireless** | Pointer to **bool** | Whether the downlink AP is wireless. | [optional] 

## Methods

### NewOsgDownLinkVO

`func NewOsgDownLinkVO() *OsgDownLinkVO`

NewOsgDownLinkVO instantiates a new OsgDownLinkVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgDownLinkVOWithDefaults

`func NewOsgDownLinkVOWithDefaults() *OsgDownLinkVO`

NewOsgDownLinkVOWithDefaults instantiates a new OsgDownLinkVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataFromDb

`func (o *OsgDownLinkVO) GetDataFromDb() bool`

GetDataFromDb returns the DataFromDb field if non-nil, zero value otherwise.

### GetDataFromDbOk

`func (o *OsgDownLinkVO) GetDataFromDbOk() (*bool, bool)`

GetDataFromDbOk returns a tuple with the DataFromDb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataFromDb

`func (o *OsgDownLinkVO) SetDataFromDb(v bool)`

SetDataFromDb sets DataFromDb field to given value.

### HasDataFromDb

`func (o *OsgDownLinkVO) HasDataFromDb() bool`

HasDataFromDb returns a boolean if a field has been set.

### GetDeviceId

`func (o *OsgDownLinkVO) GetDeviceId() int64`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *OsgDownLinkVO) GetDeviceIdOk() (*int64, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *OsgDownLinkVO) SetDeviceId(v int64)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *OsgDownLinkVO) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetDeviceName

`func (o *OsgDownLinkVO) GetDeviceName() string`

GetDeviceName returns the DeviceName field if non-nil, zero value otherwise.

### GetDeviceNameOk

`func (o *OsgDownLinkVO) GetDeviceNameOk() (*string, bool)`

GetDeviceNameOk returns a tuple with the DeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceName

`func (o *OsgDownLinkVO) SetDeviceName(v string)`

SetDeviceName sets DeviceName field to given value.

### HasDeviceName

`func (o *OsgDownLinkVO) HasDeviceName() bool`

HasDeviceName returns a boolean if a field has been set.

### GetDeviceRole

`func (o *OsgDownLinkVO) GetDeviceRole() int32`

GetDeviceRole returns the DeviceRole field if non-nil, zero value otherwise.

### GetDeviceRoleOk

`func (o *OsgDownLinkVO) GetDeviceRoleOk() (*int32, bool)`

GetDeviceRoleOk returns a tuple with the DeviceRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceRole

`func (o *OsgDownLinkVO) SetDeviceRole(v int32)`

SetDeviceRole sets DeviceRole field to given value.

### HasDeviceRole

`func (o *OsgDownLinkVO) HasDeviceRole() bool`

HasDeviceRole returns a boolean if a field has been set.

### GetDownBytes

`func (o *OsgDownLinkVO) GetDownBytes() int64`

GetDownBytes returns the DownBytes field if non-nil, zero value otherwise.

### GetDownBytesOk

`func (o *OsgDownLinkVO) GetDownBytesOk() (*int64, bool)`

GetDownBytesOk returns a tuple with the DownBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownBytes

`func (o *OsgDownLinkVO) SetDownBytes(v int64)`

SetDownBytes sets DownBytes field to given value.

### HasDownBytes

`func (o *OsgDownLinkVO) HasDownBytes() bool`

HasDownBytes returns a boolean if a field has been set.

### GetDuplex

`func (o *OsgDownLinkVO) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *OsgDownLinkVO) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *OsgDownLinkVO) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *OsgDownLinkVO) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetIp

`func (o *OsgDownLinkVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *OsgDownLinkVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *OsgDownLinkVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *OsgDownLinkVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetIpv6List

`func (o *OsgDownLinkVO) GetIpv6List() []string`

GetIpv6List returns the Ipv6List field if non-nil, zero value otherwise.

### GetIpv6ListOk

`func (o *OsgDownLinkVO) GetIpv6ListOk() (*[]string, bool)`

GetIpv6ListOk returns a tuple with the Ipv6List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6List

`func (o *OsgDownLinkVO) SetIpv6List(v []string)`

SetIpv6List sets Ipv6List field to given value.

### HasIpv6List

`func (o *OsgDownLinkVO) HasIpv6List() bool`

HasIpv6List returns a boolean if a field has been set.

### GetMac

`func (o *OsgDownLinkVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *OsgDownLinkVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *OsgDownLinkVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *OsgDownLinkVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *OsgDownLinkVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OsgDownLinkVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OsgDownLinkVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *OsgDownLinkVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *OsgDownLinkVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *OsgDownLinkVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *OsgDownLinkVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *OsgDownLinkVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *OsgDownLinkVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OsgDownLinkVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OsgDownLinkVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OsgDownLinkVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPort

`func (o *OsgDownLinkVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OsgDownLinkVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OsgDownLinkVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OsgDownLinkVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetRssi

`func (o *OsgDownLinkVO) GetRssi() int32`

GetRssi returns the Rssi field if non-nil, zero value otherwise.

### GetRssiOk

`func (o *OsgDownLinkVO) GetRssiOk() (*int32, bool)`

GetRssiOk returns a tuple with the Rssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssi

`func (o *OsgDownLinkVO) SetRssi(v int32)`

SetRssi sets Rssi field to given value.

### HasRssi

`func (o *OsgDownLinkVO) HasRssi() bool`

HasRssi returns a boolean if a field has been set.

### GetSpeed

`func (o *OsgDownLinkVO) GetSpeed() int32`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *OsgDownLinkVO) GetSpeedOk() (*int32, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *OsgDownLinkVO) SetSpeed(v int32)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *OsgDownLinkVO) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetStackId

`func (o *OsgDownLinkVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *OsgDownLinkVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *OsgDownLinkVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *OsgDownLinkVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetStackName

`func (o *OsgDownLinkVO) GetStackName() string`

GetStackName returns the StackName field if non-nil, zero value otherwise.

### GetStackNameOk

`func (o *OsgDownLinkVO) GetStackNameOk() (*string, bool)`

GetStackNameOk returns a tuple with the StackName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackName

`func (o *OsgDownLinkVO) SetStackName(v string)`

SetStackName sets StackName field to given value.

### HasStackName

`func (o *OsgDownLinkVO) HasStackName() bool`

HasStackName returns a boolean if a field has been set.

### GetType

`func (o *OsgDownLinkVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OsgDownLinkVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OsgDownLinkVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *OsgDownLinkVO) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpBytes

`func (o *OsgDownLinkVO) GetUpBytes() int64`

GetUpBytes returns the UpBytes field if non-nil, zero value otherwise.

### GetUpBytesOk

`func (o *OsgDownLinkVO) GetUpBytesOk() (*int64, bool)`

GetUpBytesOk returns a tuple with the UpBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpBytes

`func (o *OsgDownLinkVO) SetUpBytes(v int64)`

SetUpBytes sets UpBytes field to given value.

### HasUpBytes

`func (o *OsgDownLinkVO) HasUpBytes() bool`

HasUpBytes returns a boolean if a field has been set.

### GetWireless

`func (o *OsgDownLinkVO) GetWireless() bool`

GetWireless returns the Wireless field if non-nil, zero value otherwise.

### GetWirelessOk

`func (o *OsgDownLinkVO) GetWirelessOk() (*bool, bool)`

GetWirelessOk returns a tuple with the Wireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireless

`func (o *OsgDownLinkVO) SetWireless(v bool)`

SetWireless sets Wireless field to given value.

### HasWireless

`func (o *OsgDownLinkVO) HasWireless() bool`

HasWireless returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


