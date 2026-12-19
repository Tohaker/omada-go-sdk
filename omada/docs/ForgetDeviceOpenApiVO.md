# ForgetDeviceOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reset** | Pointer to **bool** | Forget device. if true: forget and reset device, false: only forget device, omitted: default is true | [optional] 

## Methods

### NewForgetDeviceOpenApiVO

`func NewForgetDeviceOpenApiVO() *ForgetDeviceOpenApiVO`

NewForgetDeviceOpenApiVO instantiates a new ForgetDeviceOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewForgetDeviceOpenApiVOWithDefaults

`func NewForgetDeviceOpenApiVOWithDefaults() *ForgetDeviceOpenApiVO`

NewForgetDeviceOpenApiVOWithDefaults instantiates a new ForgetDeviceOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReset

`func (o *ForgetDeviceOpenApiVO) GetReset() bool`

GetReset returns the Reset field if non-nil, zero value otherwise.

### GetResetOk

`func (o *ForgetDeviceOpenApiVO) GetResetOk() (*bool, bool)`

GetResetOk returns a tuple with the Reset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReset

`func (o *ForgetDeviceOpenApiVO) SetReset(v bool)`

SetReset sets Reset field to given value.

### HasReset

`func (o *ForgetDeviceOpenApiVO) HasReset() bool`

HasReset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


