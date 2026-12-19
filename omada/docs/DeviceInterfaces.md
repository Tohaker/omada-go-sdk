# DeviceInterfaces

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interfaces** | Pointer to [**[]InterfaceInfo**](InterfaceInfo.md) | Interface list of the device. | [optional] 
**SupportLayout** | Pointer to **bool** | true: The device supports reporting port layout information; false: The device does not support reporting port layout information; null: Not applicable (the device is not a switch). | [optional] 

## Methods

### NewDeviceInterfaces

`func NewDeviceInterfaces() *DeviceInterfaces`

NewDeviceInterfaces instantiates a new DeviceInterfaces object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceInterfacesWithDefaults

`func NewDeviceInterfacesWithDefaults() *DeviceInterfaces`

NewDeviceInterfacesWithDefaults instantiates a new DeviceInterfaces object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterfaces

`func (o *DeviceInterfaces) GetInterfaces() []InterfaceInfo`

GetInterfaces returns the Interfaces field if non-nil, zero value otherwise.

### GetInterfacesOk

`func (o *DeviceInterfaces) GetInterfacesOk() (*[]InterfaceInfo, bool)`

GetInterfacesOk returns a tuple with the Interfaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaces

`func (o *DeviceInterfaces) SetInterfaces(v []InterfaceInfo)`

SetInterfaces sets Interfaces field to given value.

### HasInterfaces

`func (o *DeviceInterfaces) HasInterfaces() bool`

HasInterfaces returns a boolean if a field has been set.

### GetSupportLayout

`func (o *DeviceInterfaces) GetSupportLayout() bool`

GetSupportLayout returns the SupportLayout field if non-nil, zero value otherwise.

### GetSupportLayoutOk

`func (o *DeviceInterfaces) GetSupportLayoutOk() (*bool, bool)`

GetSupportLayoutOk returns a tuple with the SupportLayout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLayout

`func (o *DeviceInterfaces) SetSupportLayout(v bool)`

SetSupportLayout sets SupportLayout field to given value.

### HasSupportLayout

`func (o *DeviceInterfaces) HasSupportLayout() bool`

HasSupportLayout returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


