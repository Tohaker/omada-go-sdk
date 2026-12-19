# BatchForgetDeviceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMacs** | Pointer to **map[string][]string** | Device MAC addresses to be forgotten, grouped by device type. The map key is the device type: ap, olt, switch, or gateway. The map value is the list of device MAC addresses of that type, for example AA-BB-CC-DD-EE-FF. Example: {\&quot;switch\&quot;: [\&quot;AA-BB-CC-DD-EE-FF\&quot;]}. | [optional] 
**Reset** | Pointer to **bool** | Forget device. if true: forget and reset device, false: only forget device, omitted: default is true | [optional] 

## Methods

### NewBatchForgetDeviceRequest

`func NewBatchForgetDeviceRequest() *BatchForgetDeviceRequest`

NewBatchForgetDeviceRequest instantiates a new BatchForgetDeviceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchForgetDeviceRequestWithDefaults

`func NewBatchForgetDeviceRequestWithDefaults() *BatchForgetDeviceRequest`

NewBatchForgetDeviceRequestWithDefaults instantiates a new BatchForgetDeviceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMacs

`func (o *BatchForgetDeviceRequest) GetDeviceMacs() map[string][]string`

GetDeviceMacs returns the DeviceMacs field if non-nil, zero value otherwise.

### GetDeviceMacsOk

`func (o *BatchForgetDeviceRequest) GetDeviceMacsOk() (*map[string][]string, bool)`

GetDeviceMacsOk returns a tuple with the DeviceMacs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMacs

`func (o *BatchForgetDeviceRequest) SetDeviceMacs(v map[string][]string)`

SetDeviceMacs sets DeviceMacs field to given value.

### HasDeviceMacs

`func (o *BatchForgetDeviceRequest) HasDeviceMacs() bool`

HasDeviceMacs returns a boolean if a field has been set.

### GetReset

`func (o *BatchForgetDeviceRequest) GetReset() bool`

GetReset returns the Reset field if non-nil, zero value otherwise.

### GetResetOk

`func (o *BatchForgetDeviceRequest) GetResetOk() (*bool, bool)`

GetResetOk returns a tuple with the Reset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReset

`func (o *BatchForgetDeviceRequest) SetReset(v bool)`

SetReset sets Reset field to given value.

### HasReset

`func (o *BatchForgetDeviceRequest) HasReset() bool`

HasReset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


