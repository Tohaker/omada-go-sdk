# ModifyLanControlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ids** | Pointer to **[]string** | Id list of LanNetwork to be operated or excluded. | [optional] 
**SelectType** | Pointer to **string** | Batch modify Type. Options: all | include | exclude. | [optional] 

## Methods

### NewModifyLanControlVO

`func NewModifyLanControlVO() *ModifyLanControlVO`

NewModifyLanControlVO instantiates a new ModifyLanControlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModifyLanControlVOWithDefaults

`func NewModifyLanControlVOWithDefaults() *ModifyLanControlVO`

NewModifyLanControlVOWithDefaults instantiates a new ModifyLanControlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIds

`func (o *ModifyLanControlVO) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *ModifyLanControlVO) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *ModifyLanControlVO) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *ModifyLanControlVO) HasIds() bool`

HasIds returns a boolean if a field has been set.

### GetSelectType

`func (o *ModifyLanControlVO) GetSelectType() string`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *ModifyLanControlVO) GetSelectTypeOk() (*string, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *ModifyLanControlVO) SetSelectType(v string)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *ModifyLanControlVO) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


