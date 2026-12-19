# OswStpRpvstInstanceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | Pointer to **int32** | Enable, should be a value as follows: 0: disable; 1: enable. | [optional] 
**Priority** | Pointer to **int32** | Priority | [optional] 
**Vlan** | Pointer to **string** | Vlan | [optional] 

## Methods

### NewOswStpRpvstInstanceVO

`func NewOswStpRpvstInstanceVO() *OswStpRpvstInstanceVO`

NewOswStpRpvstInstanceVO instantiates a new OswStpRpvstInstanceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswStpRpvstInstanceVOWithDefaults

`func NewOswStpRpvstInstanceVOWithDefaults() *OswStpRpvstInstanceVO`

NewOswStpRpvstInstanceVOWithDefaults instantiates a new OswStpRpvstInstanceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *OswStpRpvstInstanceVO) GetEnable() int32`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *OswStpRpvstInstanceVO) GetEnableOk() (*int32, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *OswStpRpvstInstanceVO) SetEnable(v int32)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *OswStpRpvstInstanceVO) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetPriority

`func (o *OswStpRpvstInstanceVO) GetPriority() int32`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *OswStpRpvstInstanceVO) GetPriorityOk() (*int32, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *OswStpRpvstInstanceVO) SetPriority(v int32)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *OswStpRpvstInstanceVO) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetVlan

`func (o *OswStpRpvstInstanceVO) GetVlan() string`

GetVlan returns the Vlan field if non-nil, zero value otherwise.

### GetVlanOk

`func (o *OswStpRpvstInstanceVO) GetVlanOk() (*string, bool)`

GetVlanOk returns a tuple with the Vlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlan

`func (o *OswStpRpvstInstanceVO) SetVlan(v string)`

SetVlan sets Vlan field to given value.

### HasVlan

`func (o *OswStpRpvstInstanceVO) HasVlan() bool`

HasVlan returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


