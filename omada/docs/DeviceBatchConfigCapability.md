# DeviceBatchConfigCapability

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Common** | Pointer to [**DeviceInfo**](DeviceInfo.md) | Capability fields shared by all devices. Their values are identical across all devices. | [optional] 
**Devices** | Pointer to [**[]DeviceInfo**](DeviceInfo.md) | Per-device capability fields. Each element carries the device MAC and only the fields that may differ across devices. | [optional] 

## Methods

### NewDeviceBatchConfigCapability

`func NewDeviceBatchConfigCapability() *DeviceBatchConfigCapability`

NewDeviceBatchConfigCapability instantiates a new DeviceBatchConfigCapability object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceBatchConfigCapabilityWithDefaults

`func NewDeviceBatchConfigCapabilityWithDefaults() *DeviceBatchConfigCapability`

NewDeviceBatchConfigCapabilityWithDefaults instantiates a new DeviceBatchConfigCapability object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommon

`func (o *DeviceBatchConfigCapability) GetCommon() DeviceInfo`

GetCommon returns the Common field if non-nil, zero value otherwise.

### GetCommonOk

`func (o *DeviceBatchConfigCapability) GetCommonOk() (*DeviceInfo, bool)`

GetCommonOk returns a tuple with the Common field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommon

`func (o *DeviceBatchConfigCapability) SetCommon(v DeviceInfo)`

SetCommon sets Common field to given value.

### HasCommon

`func (o *DeviceBatchConfigCapability) HasCommon() bool`

HasCommon returns a boolean if a field has been set.

### GetDevices

`func (o *DeviceBatchConfigCapability) GetDevices() []DeviceInfo`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *DeviceBatchConfigCapability) GetDevicesOk() (*[]DeviceInfo, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *DeviceBatchConfigCapability) SetDevices(v []DeviceInfo)`

SetDevices sets Devices field to given value.

### HasDevices

`func (o *DeviceBatchConfigCapability) HasDevices() bool`

HasDevices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


