# ModifyDeviceControlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Macs** | Pointer to **[]string** | Mac list of client to be operated or excluded. | [optional] 
**SelectType** | Pointer to **string** | Batch modify Type. Options: all | include | exclude. | [optional] 

## Methods

### NewModifyDeviceControlVO

`func NewModifyDeviceControlVO() *ModifyDeviceControlVO`

NewModifyDeviceControlVO instantiates a new ModifyDeviceControlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModifyDeviceControlVOWithDefaults

`func NewModifyDeviceControlVOWithDefaults() *ModifyDeviceControlVO`

NewModifyDeviceControlVOWithDefaults instantiates a new ModifyDeviceControlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMacs

`func (o *ModifyDeviceControlVO) GetMacs() []string`

GetMacs returns the Macs field if non-nil, zero value otherwise.

### GetMacsOk

`func (o *ModifyDeviceControlVO) GetMacsOk() (*[]string, bool)`

GetMacsOk returns a tuple with the Macs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacs

`func (o *ModifyDeviceControlVO) SetMacs(v []string)`

SetMacs sets Macs field to given value.

### HasMacs

`func (o *ModifyDeviceControlVO) HasMacs() bool`

HasMacs returns a boolean if a field has been set.

### GetSelectType

`func (o *ModifyDeviceControlVO) GetSelectType() string`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *ModifyDeviceControlVO) GetSelectTypeOk() (*string, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *ModifyDeviceControlVO) SetSelectType(v string)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *ModifyDeviceControlVO) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


